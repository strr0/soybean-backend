package apis

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin/binding"
	commonapis "soybean-backend/common/apis"
	"soybean-backend/common/jwt"
	"soybean-backend/common/response"
)

func requireUserID(e *commonapis.Api) (int, bool) {
	userID, ok := jwt.GetUserID(e.Context)
	if !ok {
		e.Error(response.AuthErrCode, "未获取到用户信息")
	}
	return userID, ok
}

func requireRoleID(e *commonapis.Api) (int, bool) {
	var uri struct {
		RoleID int `uri:"roleId" binding:"required"`
	}
	e.Bind(&uri, nil)
	if e.Errors != nil {
		e.Error(response.ParamsErrCode, e.Errors.Error())
		return 0, false
	}
	return uri.RoleID, true
}

func uriID(e *commonapis.Api) (int, bool) {
	var uri struct {
		ID int `uri:"id" binding:"required"`
	}
	e.Bind(&uri, nil)
	if e.Errors != nil {
		e.Error(response.ParamsErrCode, e.Errors.Error())
		return 0, false
	}
	return uri.ID, true
}

func queryID(e *commonapis.Api, name string) (int, bool) {
	value := e.Context.Query(name)
	if value == "" {
		e.Error(response.ParamsErrCode, name+"不能为空")
		return 0, false
	}
	id, err := strconv.Atoi(value)
	if err != nil {
		e.Error(response.ParamsErrCode, name+"应该是int类型")
		return 0, false
	}
	return id, true
}

func queryIDs(e *commonapis.Api, name string) ([]int, bool) {
	values := e.Context.QueryArray(name)
	prefix := name + "["
	for key, items := range e.Context.Request.URL.Query() {
		if strings.HasPrefix(key, prefix) && strings.HasSuffix(key, "]") {
			values = append(values, items...)
		}
	}
	if len(values) == 0 {
		value := e.Context.Query(name)
		if value != "" {
			values = []string{value}
		}
	}
	ids := make([]int, 0, len(values))
	for _, value := range values {
		for _, item := range strings.Split(value, ",") {
			if strings.TrimSpace(item) == "" {
				continue
			}
			id, err := strconv.Atoi(strings.TrimSpace(item))
			if err != nil {
				e.Error(response.ParamsErrCode, name+"应该是int数组")
				return nil, false
			}
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		e.Error(response.ParamsErrCode, name+"不能为空")
		return nil, false
	}
	return ids, true
}

func bindJSON(e *commonapis.Api, target any) bool {
	e.Bind(target)
	if e.Errors != nil {
		e.Error(response.ParamsErrCode, e.Errors.Error())
		return false
	}
	return true
}

func bindQuery(e *commonapis.Api, target any) bool {
	e.Bind(target, binding.Query)
	if e.Errors != nil {
		e.Error(response.ParamsErrCode, e.Errors.Error())
		return false
	}
	return true
}
