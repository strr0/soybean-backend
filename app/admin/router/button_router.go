package router

import (
	"soybean-backend/app/admin/apis"
	"soybean-backend/common/cache"
	"soybean-backend/common/middleware"
	commonrouter "soybean-backend/common/router"
	"soybean-backend/config"
)

func init() {
	routerNoCheckRole = append(routerNoCheckRole, registerButtonNoCheckRoleRouter)
	routerCheckRole = append(routerCheckRole, registerButtonCheckRoleRouter)
}

func registerButtonNoCheckRoleRouter(apiV1 *commonrouter.RouterGroup, auth *middleware.Auth, _ config.JWTConfig, _ *cache.RBACCache) {
	buttonAPI := apis.ButtonAPI{}
	r := apiV1.Group("/systemManage").Use(auth.JWTAuth()).RequireAuth()
	r.GET("/getAllButton", "获取所有按钮", "获取系统所有按钮信息", buttonAPI.GetAllButtons)
}

func registerButtonCheckRoleRouter(apiV1 *commonrouter.RouterGroup, auth *middleware.Auth, _ *cache.RBACCache) {
	buttonAPI := apis.ButtonAPI{}
	r := apiV1.Group("/systemManage").Use(auth.JWTAuth(), auth.AuthCheck()).RequireAuth()
	r.GET("/role/:roleId/buttons", "获取角色的按钮ID列表", "获取指定角色的按钮ID列表", buttonAPI.GetButtonIdsByRole)
	r.PUT("/role/:roleId/buttons", "给角色分配按钮权限", "给角色重新分配按钮权限", buttonAPI.UpdateButtonIdsByRole)
}
