package logger

import (
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/natefinch/lumberjack.v2"
	"soybean-backend/config"
)

func Init(cfg config.LogConfig) error {
	if err := os.MkdirAll(filepath.Dir(cfg.Filename), 0o755); err != nil {
		return fmt.Errorf("create log directory: %w", err)
	}

	writer := io.MultiWriter(&lumberjack.Logger{
		Filename:   dailyFileName(cfg.Filename),
		MaxSize:    cfg.MaxSize,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAge,
		Compress:   cfg.Compress,
		LocalTime:  true,
	}, os.Stdout)

	handler := slog.NewJSONHandler(writer, &slog.HandlerOptions{
		Level:     parseLevel(cfg.Level),
		AddSource: true,
	})
	slog.SetDefault(slog.New(handler))
	log.SetOutput(writer)
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	return nil
}

func dailyFileName(path string) string {
	ext := filepath.Ext(path)
	return fmt.Sprintf("%s.%s%s", path[:len(path)-len(ext)], time.Now().Format("2006-01-02"), ext)
}

func parseLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
