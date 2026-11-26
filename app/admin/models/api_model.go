package models

import commonmodels "soybean-backend/common/models"

type ApiModel struct {
	commonmodels.Model
	MenuId int    `json:"menuId"  gorm:"comment:菜单id"`
	Name   string `json:"name"    gorm:"size:50;not null;comment:权限名称"`
	Desc   string `json:"desc"    gorm:"size:100;comment:权限描述"`
	Method string `json:"method"  gorm:"uniqueIndex:key_method_path;size:50;not null;comment:HTTP方法(GET,POST,PUT,DELETE)"`
	Path   string `json:"path"    gorm:"uniqueIndex:key_method_path;size:100;not null;comment:路由路径(比如/api/users)"`
	Auth   string `json:"auth"    gorm:"size:1;default:2;comment:是否需要权限1需要2不需要"`
}

func (ApiModel) TableName() string { return "sys_api" }

const (
	ApiRequireAuth    = "1"
	ApiNotRequireAuth = "2"
)
