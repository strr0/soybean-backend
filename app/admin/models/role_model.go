package models

import commonmodels "soybean-backend/common/models"

type RoleModel struct {
	commonmodels.Model
	RbacOperatorModel
	Name       string         `json:"name"       gorm:"size:50;not null;uniqueIndex;comment:角色名称"`
	Code       string         `json:"code"       gorm:"size:50;not null;uniqueIndex;comment:角色编码"`
	Desc       string         `json:"desc"       gorm:"size:100;comment:角色描述"`
	Status     string         `json:"status"     gorm:"default:1;comment:是否启用0禁用1启用"`
	Menus      []*MenuModel   `json:"menus"      gorm:"many2many:sys_role_menus"`
	Apis       []*ApiModel    `json:"apis"       gorm:"many2many:sys_role_apis"`
	Buttons    []*ButtonModel `json:"buttons"    gorm:"many2many:sys_role_buttons"`
	HomeMenuId int            `json:"homeMenuId" gorm:"default:1;comment:首页菜单id"`
	HomeMenu   *MenuModel     `json:"homeMenu" gorm:"foreignKey:HomeMenuId;references:ID"`
	Users      []*UserModel   `json:"-" gorm:"many2many:sys_user_roles;"`
}

func (RoleModel) TableName() string {
	return "sys_role"
}

const (
	SuperRoleCode    = "R_SUPER"
	RoleStatusEnable = "1"
)
