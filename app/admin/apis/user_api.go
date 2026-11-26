package apis

import (
	"github.com/gin-gonic/gin"
	"soybean-backend/app/admin/service"
	"soybean-backend/app/admin/service/dto"
	commonapis "soybean-backend/common/apis"
	"soybean-backend/common/response"
)

type UserAPI struct {
	commonapis.Api
	UserService service.UserService
}

func (api *UserAPI) Login(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	var req dto.LoginDTO
	if !bindJSON(e, &req) {
		return
	}
	s := api.UserService
	e.MakeService(&s.Service)
	result, err := s.Login(&req)
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(result, "登录成功")
}

func (api *UserAPI) RefreshToken(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	var req dto.RefreshTokenReq
	if !bindJSON(e, &req) {
		return
	}
	s := api.UserService
	e.MakeService(&s.Service)
	result, err := s.RefreshToken(req.RefreshToken)
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(result, "刷新令牌成功")
}

func (api *UserAPI) GetUserInfo(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	userID, ok := requireUserID(e)
	if !ok {
		return
	}
	s := api.UserService
	e.MakeService(&s.Service)
	result, err := s.GetUserInfo(userID)
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(result, "获取用户信息成功")
}

func (api *UserAPI) UpdatePassword(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	userID, ok := requireUserID(e)
	if !ok {
		return
	}
	var req dto.UpdatePasswordDTO
	if !bindJSON(e, &req) {
		return
	}
	s := api.UserService
	e.MakeService(&s.Service)
	if err := s.UpdateUserPassword(userID, &req); err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(nil, "密码修改成功")
}

func (api *UserAPI) GetUserList(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	var req dto.GetUserListDTO
	if !bindQuery(e, &req) {
		return
	}
	s := api.UserService
	e.MakeService(&s.Service)
	users, total, err := s.GetUserList(&req)
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.PageOK(req.GetPageIndex(), req.GetPageSize(), total, s.ConvertUserVO(users), "获取用户列表成功")
}

func (api *UserAPI) CreateUser(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	operatorID, ok := requireUserID(e)
	if !ok {
		return
	}
	var req dto.CreateUserDTO
	if !bindJSON(e, &req) {
		return
	}
	s := api.UserService
	e.MakeService(&s.Service)
	userID, err := s.CreateUser(&req, operatorID)
	if err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(gin.H{"id": userID}, "用户创建成功")
}

func (api *UserAPI) UpdateUser(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	operatorID, ok := requireUserID(e)
	if !ok {
		return
	}
	var req dto.UpdateUserDTO
	if !bindJSON(e, &req) {
		return
	}
	s := api.UserService
	e.MakeService(&s.Service)
	if err := s.UpdateUser(&req, operatorID); err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(nil, "用户信息更新成功")
}

func (api *UserAPI) DeleteUser(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	userID, ok := queryID(e, "userId")
	if !ok {
		return
	}
	s := api.UserService
	e.MakeService(&s.Service)
	if err := s.DeleteUser(userID); err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(nil, "用户删除成功")
}

func (api *UserAPI) DeleteUsers(c *gin.Context) {
	e := api.Api.MakeContext(c).MakeOrm()
	userIDs, ok := queryIDs(e, "userIds")
	if !ok {
		return
	}
	s := api.UserService
	e.MakeService(&s.Service)
	if err := s.DeleteUsers(userIDs); err != nil {
		e.Error(response.NormalErrCode, err.Error())
		return
	}
	e.OK(nil, "批量删除用户成功")
}
