package router

import (
	"soybean-backend/common/cache"
	"soybean-backend/common/middleware"
	commonrouter "soybean-backend/common/router"
	"soybean-backend/config"
)

var (
	routerNoCheckRole = make([]func(*commonrouter.RouterGroup, *middleware.Auth, config.JWTConfig, *cache.RBACCache), 0)
	routerCheckRole   = make([]func(*commonrouter.RouterGroup, *middleware.Auth, *cache.RBACCache), 0)
)

func InitRouter(engine *commonrouter.Engine, auth *middleware.Auth, jwtConfig config.JWTConfig, rbacCache *cache.RBACCache) {
	apiV1 := engine.Group("/api/v1")
	for _, register := range routerNoCheckRole {
		register(apiV1, auth, jwtConfig, rbacCache)
	}
	for _, register := range routerCheckRole {
		register(apiV1, auth, rbacCache)
	}
}
