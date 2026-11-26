package apis

import (
	"github.com/gin-gonic/gin"
	"soybean-backend/app/admin/service"
	"soybean-backend/app/admin/service/vo"
	commonapis "soybean-backend/common/apis"
	"soybean-backend/common/response"
)

type ButtonAPI struct {
	commonapis.Api
	ButtonService service.MenuService
}

func (api *ButtonAPI) GetAllButtons(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	s := api.ButtonService
	e.MakeService(&s.Service)
	buttons, err := s.GetAllButtons()
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	result := make([]*vo.BtnItemVO, 0, len(buttons))
	for _, button := range buttons {
		result = append(result, &vo.BtnItemVO{Id: button.ID, Code: button.Code, Label: button.Label})
	}
	e.OK(result, "获取所有按钮成功")
}

func (api *ButtonAPI) GetButtonIdsByRole(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	roleID, ok := requireRoleID(e)
	if !ok {
		return
	}
	s := api.ButtonService
	e.MakeService(&s.Service)
	ids, err := s.GetButtonIdsByRole(roleID)
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(ids, "获取角色按钮成功")
}

func (api *ButtonAPI) UpdateButtonIdsByRole(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	roleID, ok := requireRoleID(e)
	if !ok {
		return
	}
	var buttonIDs []int
	if !bindJSON(e, &buttonIDs) {
		return
	}
	s := api.ButtonService
	e.MakeService(&s.Service)
	if err := s.AssignRoleButtons(roleID, buttonIDs); err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(nil, "更新角色按钮权限成功")
}
