package router

import (
	"soybean-backend/app/admin/apis"
	"soybean-backend/app/admin/service"
	"soybean-backend/common/cache"
	"soybean-backend/common/middleware"
	commonrouter "soybean-backend/common/router"
	"soybean-backend/config"
)

func init() {
	routerNoCheckRole = append(routerNoCheckRole, registerFrontRouter)
}

func registerFrontRouter(apiV1 *commonrouter.RouterGroup, auth *middleware.Auth, _ config.JWTConfig, rbacCache *cache.RBACCache) {
	frontAPI := apis.FrontAPI{
		MenuService: service.MenuService{},
		UserService: service.UserService{Cache: rbacCache},
	}
	frontRouter := apiV1.Group("/route")
	frontRouter.GET("/isRouteExist", "前端路由存在检查", "检查路由是否存在", frontAPI.Exist)
	frontRouter.GET("/getConstantRoutes", "获取固定前端路由", "获取系统固定的路由数据", frontAPI.GetFixedRoutes)
	frontRouter.Group("").Use(auth.JWTAuth()).RequireAuth().
		GET("/getUserRoutes", "获取用户前端路由", "获取当前用户可访问的路由数据", frontAPI.GetUserRoutes)
}
