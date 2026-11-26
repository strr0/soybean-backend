package router

import (
	"soybean-backend/app/admin/apis"
	"soybean-backend/common/cache"
	"soybean-backend/common/middleware"
	commonrouter "soybean-backend/common/router"
)

func init() {
	routerCheckRole = append(routerCheckRole, registerUserRouter)
}

func registerUserRouter(apiV1 *commonrouter.RouterGroup, auth *middleware.Auth, _ *cache.RBACCache) {
	userAPI := apis.UserAPI{}
	r := apiV1.Group("/systemManage").Use(auth.JWTAuth(), auth.AuthCheck()).RequireAuth()
	r.GET("/getUserList", "获取用户列表", "获取系统用户列表，支持分页", userAPI.GetUserList)
	r.POST("/addUser", "创建用户", "创建新的系统用户", userAPI.CreateUser)
	r.PUT("/updateUser", "更新用户", "更新已有的系统用户", userAPI.UpdateUser)
	r.DELETE("/deleteUser", "删除用户", "删除单个系统用户", userAPI.DeleteUser)
	r.DELETE("/deleteUsers", "批量删除用户", "批量删除多个系统用户", userAPI.DeleteUsers)
}
