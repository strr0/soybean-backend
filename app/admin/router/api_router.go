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
	routerNoCheckRole = append(routerNoCheckRole, registerAPINoCheckRoleRouter)
	routerCheckRole = append(routerCheckRole, registerAPICheckRoleRouter)
}

func registerAPINoCheckRoleRouter(apiV1 *commonrouter.RouterGroup, auth *middleware.Auth, _ config.JWTConfig, rbacCache *cache.RBACCache) {
	apiAPI := apis.ApiAPI{ApiService: service.APIService{Cache: rbacCache}}
	r := apiV1.Group("/systemManage").Use(auth.JWTAuth()).RequireAuth()
	r.GET("/getAllApi", "获取所有API", "获取系统所有API信息", apiAPI.GetAllApis)
}

func registerAPICheckRoleRouter(apiV1 *commonrouter.RouterGroup, auth *middleware.Auth, rbacCache *cache.RBACCache) {
	apiAPI := apis.ApiAPI{ApiService: service.APIService{Cache: rbacCache}}
	r := apiV1.Group("/systemManage").Use(auth.JWTAuth(), auth.AuthCheck()).RequireAuth()
	r.GET("/role/:roleId/apis", "获取角色的API ID列表", "获取指定角色的API ID列表", apiAPI.GetApiIdsByRole)
	r.PUT("/role/:roleId/apis", "给角色分配API权限", "给角色重新分配API权限", apiAPI.UpdateApiIdsByRole)
}
