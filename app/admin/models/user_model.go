package models

import commonmodels "soybean-backend/common/models"

type UserModel struct {
	commonmodels.Model
	OperatorModel
	UserName      string       `json:"userName" gorm:"size:50;not null;uniqueIndex"`
	Password      string       `json:"-" gorm:"size:100;not null"`
	Status        string       `json:"status"    gorm:"size:1;default:1;comment:是否启用0禁用1启用"`
	UserGender    string       `json:"userGender" gorm:"size:1;default:1;comment:性别1男2女"`
	NickName      string       `json:"nickName" gorm:"size:50;comment:昵称"`
	UserPhone     string       `json:"userPhone" gorm:"size:11;comment:手机号"`
	UserEmail     string       `json:"userEmail" gorm:"size:50;comment:邮箱"`
	LastLoginTime int64        `json:"lastLoginTime"`
	Roles         []*RoleModel `json:"roles" gorm:"many2many:sys_user_roles;"`
}

func (UserModel) TableName() string {
	return "sys_users"
}
