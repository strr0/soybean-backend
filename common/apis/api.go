package apis

import (
	"fmt"
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"soybean-backend/common/database"
	"soybean-backend/common/response"
	"soybean-backend/common/service"

	"gorm.io/gorm"
)

type Api struct {
	Context *gin.Context
	Orm     *gorm.DB
	Log     *slog.Logger
	Errors  error
}

func (a *Api) AddError(err error) {
	if a.Errors == nil {
		a.Errors = err
	} else if err != nil {
		a.Errors = fmt.Errorf("%v; %w", a.Errors, err)
	}
}

func (a *Api) MakeContext(c *gin.Context) *Api {
	a.Context = c
	a.Log = slog.Default()
	return a
}

func (a *Api) MakeOrm() *Api {
	db, err := database.GetOrm(a.Context)
	if err != nil {
		a.AddError(err)
		return a
	}
	a.Orm = db
	return a
}

func (a *Api) Bind(data any, bindings ...binding.Binding) *Api {
	if len(bindings) == 0 {
		bindings = []binding.Binding{binding.JSON}
	}
	for _, bind := range bindings {
		var err error
		if bind == nil {
			err = a.Context.ShouldBindUri(data)
		} else {
			err = a.Context.ShouldBindWith(data, bind)
		}
		if err != nil {
			a.AddError(err)
		}
	}
	return a
}

func (a *Api) MakeService(s *service.Service) *Api {
	s.Orm = a.Orm
	s.Log = a.Log
	return a
}

func (a *Api) OK(data any, msg string) {
	response.OK(a.Context, data, msg)
}

func (a *Api) PageOK(current, size int, total int64, records any, msg string) {
	response.PageOK(a.Context, current, size, total, records, msg)
}

func (a *Api) Error(code int, msg string) {
	response.Error(a.Context, code, msg)
}
