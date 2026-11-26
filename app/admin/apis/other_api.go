package apis

import (
	"github.com/gin-gonic/gin"
	"soybean-backend/app/admin/service/dto"
	commonapis "soybean-backend/common/apis"
)

type OtherAPI struct {
	commonapis.Api
}

func (api *OtherAPI) CustomError(c *gin.Context) {
	e := api.Api.MakeContext(c)
	var req dto.CustomErrorDTO
	if !bindQuery(e, &req) {
		return
	}
	e.Error(req.Code, req.Msg)
}
