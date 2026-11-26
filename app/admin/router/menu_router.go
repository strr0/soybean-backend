package router

import (
	"soybean-backend/app/admin/apis"
	"soybean-backend/common/cache"
	"soybean-backend/common/middleware"
	commonrouter "soybean-backend/common/router"
	"soybean-backend/config"
)

func init() {
	routerNoCheckRole = append(routerNoCheckRole, registerMenuNoCheckRoleRouter)
	routerCheckRole = append(routerCheckRole, registerMenuCheckRoleRouter)
}

func registerMenuNoCheckRoleRouter(apiV1 *commonrouter.RouterGroup, auth *middleware.Auth, _ config.JWTConfig, _ *cache.RBACCache) {
	menuAPI := apis.MenuAPI{}
	r := apiV1.Group("/systemManage").Use(auth.JWTAuth()).RequireAuth()
	r.GET("/getAllPages", "获取所有页面", "获取系统所有页面组件信息", menuAPI.GetAllPages)
	r.GET("/getMenuTree", "获取菜单树", "获取系统菜单树形结构", menuAPI.GetMenuTree)
}

func registerMenuCheckRoleRouter(apiV1 *commonrouter.RouterGroup, auth *middleware.Auth, _ *cache.RBACCache) {
	menuAPI := apis.MenuAPI{}
	r := apiV1.Group("/systemManage").Use(auth.JWTAuth(), auth.AuthCheck()).RequireAuth()
	r.GET("/getMenuList/v2", "获取菜单列表", "获取系统菜单列表，支持分页", menuAPI.GetMenuList)
	r.POST("/addMenu", "添加菜单", "添加新的系统菜单", menuAPI.AddMenu)
	r.PUT("/updateMenu", "更新菜单", "更新已有的系统菜单", menuAPI.UpdateMenu)
	r.DELETE("/deleteMenu", "删除菜单", "删除单个系统菜单", menuAPI.DeleteMenu)
	r.DELETE("/deleteMenus", "批量删除菜单", "批量删除多个系统菜单", menuAPI.DeleteMenus)
	r.GET("/menuInfo/:id", "菜单详情", "获取指定ID的菜单详细信息", menuAPI.GetMenuInfo)
	r.GET("/role/:roleId/menus", "获取角色的菜单ID列表", "获取指定角色的菜单ID列表", menuAPI.GetMenuIdsByRole)
	r.PUT("/role/:roleId/menus", "给角色分配菜单权限", "给角色重新分配菜单权限", menuAPI.UpdateMenuIdByRole)
}
