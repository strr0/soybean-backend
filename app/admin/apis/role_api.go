package apis

import (
	"github.com/gin-gonic/gin"
	"soybean-backend/app/admin/models"
	"soybean-backend/app/admin/service"
	"soybean-backend/app/admin/service/dto"
	commonapis "soybean-backend/common/apis"
	"soybean-backend/common/response"
)

type RoleAPI struct {
	commonapis.Api
	RoleService service.RoleService
}

func (api *RoleAPI) GetRoleList(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	var req dto.GetRoleListDTO
	if !bindQuery(e, &req) {
		return
	}
	s := api.RoleService
	e.MakeService(&s.Service)
	roles, total, err := s.GetRoleList(&req)
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.PageOK(req.GetPageIndex(), req.GetPageSize(), total, s.ConvertRoleVO(roles), "获取角色列表成功")
}

func (api *RoleAPI) GetAllRoles(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	s := api.RoleService
	e.MakeService(&s.Service)
	roles, err := s.GetAllRoles()
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(s.ConvertSimplifyRoleVO(roles), "获取所有角色成功")
}

func (api *RoleAPI) CreateRole(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	operatorID, ok := requireUserID(e)
	if !ok {
		return
	}
	var req dto.CreateRoleDTO
	if !bindJSON(e, &req) {
		return
	}
	s := api.RoleService
	e.MakeService(&s.Service)
	roleID, err := s.CreateRole(&req, operatorID)
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(gin.H{"roleId": roleID}, "创建角色成功")
}

func (api *RoleAPI) UpdateRole(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	operatorID, ok := requireUserID(e)
	if !ok {
		return
	}
	var req dto.UpdateRoleDTO
	if !bindJSON(e, &req) {
		return
	}
	if models.IsSuperByCode(req.RoleCode) {
		e.Error(response.NormalErrCode, "不允许将角色改为超管")
		return
	}
	s := api.RoleService
	e.MakeService(&s.Service)
	if err := s.UpdateRole(&req, operatorID); err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(nil, "更新角色成功")
}

func (api *RoleAPI) DeleteRole(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	roleID, ok := queryID(e, "roleId")
	if !ok {
		return
	}
	s := api.RoleService
	e.MakeService(&s.Service)
	if err := s.DeleteRole(roleID); err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(nil, "删除角色成功")
}

func (api *RoleAPI) DeleteRoles(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	roleIDs, ok := queryIDs(e, "roleIds")
	if !ok {
		return
	}
	s := api.RoleService
	e.MakeService(&s.Service)
	if err := s.DeleteRoles(roleIDs); err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(nil, "批量删除角色成功")
}
