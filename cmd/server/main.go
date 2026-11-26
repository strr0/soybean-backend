package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	adminrouter "soybean-backend/app/admin/router"
	adminservice "soybean-backend/app/admin/service"
	"soybean-backend/common/cache"
	"soybean-backend/common/database"
	"soybean-backend/common/logger"
	"soybean-backend/common/middleware"
	commonrouter "soybean-backend/common/router"
	commonservice "soybean-backend/common/service"
	"soybean-backend/config"
)

const shutdownTimeout = 10 * time.Second

type application struct {
	cfg         *config.Config
	db          *gorm.DB
	redisClient *redis.Client
}

func Run(configPath string) error {
	app, err := setup(configPath)
	if err != nil {
		return err
	}
	defer app.close()

	return app.run()
}

func setup(configPath string) (*application, error) {
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	if err := logger.Init(cfg.Settings.Logger); err != nil {
		return nil, fmt.Errorf("initialize logger: %w", err)
	}

	app := &application{cfg: cfg}
	app.db, err = database.Open(cfg.Settings.Database)
	if err != nil {
		return nil, err
	}
	app.redisClient, err = cache.NewRedis(cfg.Settings.Redis)
	if err != nil {
		app.close()
		return nil, err
	}

	slog.Info("starting api server...")
	return app, nil
}

func (a *application) run() error {
	gin.SetMode(a.cfg.Settings.Application.Mode)
	engine, err := a.buildRouter()
	if err != nil {
		return err
	}

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", a.cfg.Settings.Application.Port),
		Handler:      engine,
		ReadTimeout:  time.Duration(a.cfg.Settings.Application.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(a.cfg.Settings.Application.WriteTimeout) * time.Second,
	}
	return serve(server)
}

func (a *application) buildRouter() (*commonrouter.Engine, error) {
	rbacCache := cache.NewRBACCache(a.redisClient)
	auth := middleware.NewAuth(a.cfg.Settings.JWT, rbacCache)

	engine := commonrouter.Default()
	engine.Use(middleware.WithContextDB(a.db))
	adminrouter.InitRouter(engine, auth, a.cfg.Settings.JWT, rbacCache)

	apiService := &adminservice.APIService{
		Service: commonservice.Service{Orm: a.db},
		Cache:   rbacCache,
	}
	if err := apiService.SyncAPIToDatabase(engine, 1); err != nil {
		return nil, fmt.Errorf("sync api records: %w", err)
	}
	return engine, nil
}

func (a *application) close() {
	if a.db != nil {
		if sqlDB, err := a.db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	}
	if a.redisClient != nil {
		_ = a.redisClient.Close()
	}
}

func serve(server *http.Server) error {
	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.Serve(listener)
	}()

	slog.Info("HTTP 服务启动", "addr", server.Addr)
	select {
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve http server: %w", err)
		}
		return nil
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return fmt.Errorf("shutdown http server: %w", err)
		}

		err := <-serverErr
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve http server: %w", err)
		}
		return nil
	}
}

func main() {
	configPath, err := config.ParsePath(os.Args[1:])
	if err != nil {
		slog.Error("解析配置参数失败", "error", err)
		os.Exit(1)
	}
	if err := Run(configPath); err != nil {
		slog.Error("服务运行失败", "error", err)
		os.Exit(1)
	}
}
