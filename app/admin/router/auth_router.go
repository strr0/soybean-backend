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
	routerNoCheckRole = append(routerNoCheckRole, registerAuthRouter)
}

func registerAuthRouter(apiV1 *commonrouter.RouterGroup, auth *middleware.Auth, jwtConfig config.JWTConfig, rbacCache *cache.RBACCache) {
	userAPI := apis.UserAPI{UserService: service.UserService{JWTConfig: jwtConfig, Cache: rbacCache}}
	otherAPI := apis.OtherAPI{}
	userRouter := apiV1.Group("/auth")
	userRouter.POST("/login", "登录", "用户登录接口", userAPI.Login)
	userRouter.POST("/refreshToken", "刷新令牌", "刷新用户登录令牌", userAPI.RefreshToken)
	userRouter.GET("/error", "自定义错误", "前端传递自定义错误,后端整理好后返回", otherAPI.CustomError)

	userRouterAuth := userRouter.Group("").Use(auth.JWTAuth()).RequireAuth()
	userRouterAuth.GET("/getUserInfo", "获取用户信息", "获取当前登录用户的详细信息", userAPI.GetUserInfo)
	userRouterAuth.POST("/password", "修改密码", "修改当前用户的登录密码", userAPI.UpdatePassword)
}
