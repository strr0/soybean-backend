package models

import commonmodels "soybean-backend/common/models"

type ButtonModel struct {
	commonmodels.Model
	MenuId int    `json:"menuId" gorm:"comment:菜单id"`
	Label  string `json:"label" gorm:"size:50;not null;comment:按钮名"`
	Code   string `json:"code"  gorm:"size:50;not null;uniqueIndex;comment:按钮代码"`
}

func (ButtonModel) TableName() string { return "sys_button" }
