package middleware

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/gin-gonic/gin"
	"soybean-backend/common/cache"
	"soybean-backend/common/jwt"
	"soybean-backend/common/response"
	"soybean-backend/config"
)

type RBACCache interface {
	GetUserRoles(ctx context.Context, userID int) ([]string, error)
	VerifyApiAuth(ctx context.Context, method, path string, roleCodes []string) (bool, error)
}

type Auth struct {
	jwtConfig config.JWTConfig
	cache     RBACCache
}

func NewAuth(cfg config.JWTConfig, rbacCache RBACCache) *Auth {
	return &Auth{jwtConfig: cfg, cache: rbacCache}
}

func (a *Auth) JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		parts := strings.SplitN(c.GetHeader("Authorization"), " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Error(c, response.AuthErrCode, "请求未携带token，无权限访问")
			c.Abort()
			return
		}

		claims, err := jwt.ParseToken(a.jwtConfig, parts[1])
		if err != nil {
			message := "token解析错误"
			if errors.Is(err, jwt.TokenExpired) {
				message = "token已过期"
			}
			response.Error(c, response.AuthErrCode, message)
			c.Abort()
			return
		}
		if claims.Subject != string(jwt.AccessToken) {
			response.Error(c, response.AuthErrCode, "无效的token类型")
			c.Abort()
			return
		}

		jwt.SetUserID(c, int(claims.UserID))
		c.Next()
	}
}

func (a *Auth) AuthCheck() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := jwt.GetUserID(c)
		if !exists {
			response.Error(c, response.AuthErrCode, "获取不到操作者信息")
			c.Abort()
			return
		}

		roles, err := a.cache.GetUserRoles(c.Request.Context(), userID)
		if err != nil {
			message := "获取用户角色失败"
			if errors.Is(err, cache.ErrCacheMiss) {
				message = "用户角色信息未加载，请重新登录"
			} else {
				slog.Error("获取用户角色失败", "error", err)
			}
			response.Error(c, response.AuthErrCode, message)
			c.Abort()
			return
		}
		if len(roles) == 0 {
			response.Error(c, response.AuthErrCode, "用户没有任何角色权限")
			c.Abort()
			return
		}

		allowed, err := a.cache.VerifyApiAuth(c.Request.Context(), c.Request.Method, c.FullPath(), roles)
		if err != nil {
			slog.Error("验证API权限失败", "error", err)
			response.Error(c, response.AuthErrCode, "验证权限失败")
			c.Abort()
			return
		}
		if !allowed {
			response.Error(c, response.AuthErrCode, "没有权限访问此API")
			c.Abort()
			return
		}
		c.Next()
	}
}
