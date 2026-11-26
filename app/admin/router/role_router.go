package router

import (
	"soybean-backend/app/admin/apis"
	"soybean-backend/app/admin/service"
	"soybean-backend/common/cache"
	"soybean-backend/common/middleware"
	commonrouter "soybean-backend/common/router"
)

func init() {
	routerCheckRole = append(routerCheckRole, registerRoleRouter)
}

func registerRoleRouter(apiV1 *commonrouter.RouterGroup, auth *middleware.Auth, rbacCache *cache.RBACCache) {
	roleAPI := apis.RoleAPI{RoleService: service.RoleService{Cache: rbacCache}}
	r := apiV1.Group("/systemManage").Use(auth.JWTAuth(), auth.AuthCheck()).RequireAuth()
	r.GET("/getRoleList", "获取角色列表", "获取系统角色列表，支持分页", roleAPI.GetRoleList)
	r.GET("/getAllRoles", "获取所有角色", "获取系统所有角色信息", roleAPI.GetAllRoles)
	r.POST("/addRole", "创建角色", "创建新的系统角色", roleAPI.CreateRole)
	r.PUT("/updateRole", "更新角色", "更新已有的系统角色", roleAPI.UpdateRole)
	r.DELETE("/deleteRole", "删除角色", "删除系统角色", roleAPI.DeleteRole)
	r.DELETE("/deleteRoles", "批量删除角色", "批量删除多个系统角色", roleAPI.DeleteRoles)
}
