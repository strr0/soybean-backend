package apis

import (
	"github.com/gin-gonic/gin"
	"soybean-backend/app/admin/service"
	commonapis "soybean-backend/common/apis"
	"soybean-backend/common/response"
)

type ApiAPI struct {
	commonapis.Api
	ApiService service.APIService
}

func (api *ApiAPI) GetAllApis(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	s := api.ApiService
	e.MakeService(&s.Service)
	apis, err := s.GetAllApis(c.Query("auth"))
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(apis, "获取所有API成功")
}

func (api *ApiAPI) GetApiIdsByRole(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	roleID, ok := requireRoleID(e)
	if !ok {
		return
	}
	s := api.ApiService
	e.MakeService(&s.Service)
	ids, err := s.GetRoleApis(roleID, c.Query("auth"))
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(ids, "获取角色API成功")
}

func (api *ApiAPI) UpdateApiIdsByRole(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	roleID, ok := requireRoleID(e)
	if !ok {
		return
	}
	var apiIDs []int
	if !bindJSON(e, &apiIDs) {
		return
	}
	s := api.ApiService
	e.MakeService(&s.Service)
	if err := s.AssignRoleApis(roleID, apiIDs); err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(nil, "更新角色API权限成功")
}
