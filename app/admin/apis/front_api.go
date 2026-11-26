package apis

import (
	"github.com/gin-gonic/gin"
	"github.com/samber/lo"
	"soybean-backend/app/admin/models"
	"soybean-backend/app/admin/service"
	"soybean-backend/app/admin/service/vo"
	commonapis "soybean-backend/common/apis"
	"soybean-backend/common/response"
)

type FrontAPI struct {
	commonapis.Api
	MenuService service.MenuService
	UserService service.UserService
}

func (api *FrontAPI) GetUserRoutes(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	userID, ok := requireUserID(e)
	if !ok {
		return
	}
	menuService := api.MenuService
	userService := api.UserService
	e.MakeService(&menuService.Service)
	e.MakeService(&userService.Service)

	roles, err := userService.GetUserRoles(userID)
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	result := vo.FrontRouteVO{Routes: []*vo.FrontRouteItemVO{}}
	if len(roles) == 0 {
		e.OK(result, "获取用户路由成功")
		return
	}
	roleIDs := lo.Map(roles, func(role *models.RoleModel, _ int) int { return role.ID })
	isSuper := models.IsSuper(roles...)
	menus, err := menuService.GetMenuListByRoleIds(isSuper, roleIDs...)
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	homeMenus, err := menuService.GetMenuHomeByRoleIds(isSuper, roleIDs...)
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	result.Routes = menuService.ConvertFrontMenu(menus)
	if len(homeMenus) > 0 {
		result.Home = homeMenus[0].RouteName
	} else {
		for _, route := range result.Routes {
			if len(route.Children) == 0 {
				result.Home = route.Name
				break
			}
		}
		if result.Home == "" && len(result.Routes) > 0 {
			result.Home = result.Routes[0].Name
		}
	}
	e.OK(result, "获取用户路由成功")
}

func (api *FrontAPI) Exist(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	s := api.MenuService
	e.MakeService(&s.Service)
	exists, err := s.RouteExists(c.Query("routeName"))
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(exists, "查询路由成功")
}

func (api *FrontAPI) GetFixedRoutes(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	s := api.MenuService
	e.MakeService(&s.Service)
	menus, err := s.GetMenuAll(true)
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(s.ConvertFrontMenu(menus), "获取常量路由成功")
}
