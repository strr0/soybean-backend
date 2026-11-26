package apis

import (
	"github.com/gin-gonic/gin"
	"soybean-backend/app/admin/models"
	"soybean-backend/app/admin/service"
	"soybean-backend/app/admin/service/dto"
	commonapis "soybean-backend/common/apis"
	"soybean-backend/common/response"
)

type MenuAPI struct {
	commonapis.Api
	MenuService service.MenuService
}

func (api *MenuAPI) AddMenu(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	operatorID, ok := requireUserID(e)
	if !ok {
		return
	}
	var req dto.AddMenuDTO
	if !bindJSON(e, &req) {
		return
	}
	s := api.MenuService
	e.MakeService(&s.Service)
	id, err := s.AddMenu(&req, operatorID)
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(gin.H{"id": id}, "菜单创建成功")
}

func (api *MenuAPI) UpdateMenu(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	operatorID, ok := requireUserID(e)
	if !ok {
		return
	}
	var req dto.EditMenuDTO
	if !bindJSON(e, &req) {
		return
	}
	s := api.MenuService
	e.MakeService(&s.Service)
	if err := s.UpdateMenu(&req, operatorID); err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(nil, "菜单更新成功")
}

func (api *MenuAPI) DeleteMenu(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	menuID, ok := queryID(e, "menuId")
	if !ok {
		return
	}
	s := api.MenuService
	e.MakeService(&s.Service)
	if err := s.DeleteMenu(menuID); err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(nil, "菜单删除成功")
}

func (api *MenuAPI) DeleteMenus(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	menuIDs, ok := queryIDs(e, "menuIds")
	if !ok {
		return
	}
	s := api.MenuService
	e.MakeService(&s.Service)
	if err := s.DeleteMenus(menuIDs); err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(nil, "批量删除菜单成功")
}

func (api *MenuAPI) GetMenuList(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	var req dto.GetMenuListDTO
	if !bindQuery(e, &req) {
		return
	}
	s := api.MenuService
	e.MakeService(&s.Service)
	menus, total, err := s.GetMenuList(&req)
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.PageOK(req.GetPageIndex(), req.GetPageSize(), total, s.ConvertMenuVO(menus), "获取菜单列表成功")
}

func (api *MenuAPI) GetMenuTree(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	s := api.MenuService
	e.MakeService(&s.Service)
	menus, err := s.GetMenuTree()
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(s.ConvertMenuTreeVO(menus), "获取菜单树成功")
}

func (api *MenuAPI) GetMenuInfo(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	var menuID int
	var ok bool
	if c.Query("id") != "" {
		menuID, ok = queryID(e, "id")
	} else {
		menuID, ok = uriID(e)
	}
	if !ok {
		return
	}
	s := api.MenuService
	e.MakeService(&s.Service)
	menu, err := s.GetMenuInfo(menuID)
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(s.ConvertMenuVO([]*models.MenuModel{menu})[0], "获取菜单详情成功")
}

func (api *MenuAPI) GetAllPages(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	s := api.MenuService
	e.MakeService(&s.Service)
	names, err := s.GetAllPageNames()
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(names, "获取所有页面成功")
}

func (api *MenuAPI) GetMenuIdsByRole(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	roleID, ok := requireRoleID(e)
	if !ok {
		return
	}
	s := api.MenuService
	e.MakeService(&s.Service)
	result, err := s.GetMenuIdsByRoleId(roleID)
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(result, "获取角色菜单成功")
}

func (api *MenuAPI) UpdateMenuIdByRole(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	roleID, ok := requireRoleID(e)
	if !ok {
		return
	}
	var req dto.UpdateMenuIdByRoleDTO
	if !bindJSON(e, &req) {
		return
	}
	s := api.MenuService
	e.MakeService(&s.Service)
	if err := s.UpdateMenuIdByRole(roleID, &req); err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(nil, "更新角色菜单和首页成功")
}
