package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"

	commonmodels "soybean-backend/common/models"
)

type MenuModel struct {
	commonmodels.Model
	RbacOperatorModel
	ParentId        int             `json:"parentId" gorm:"not null;comment:父菜单ID,如果为0则为一级菜单"`
	MenuType        string          `json:"menuType" gorm:"size:1;not null;comment:菜单类型1目录2菜单"`
	MenuName        string          `json:"menuName" gorm:"size:100;not null;comment:菜单名称"`
	RouteName       string          `json:"routeName" gorm:"size:100;not null;uniqueIndex;comment:路由名称"`
	RoutePath       string          `json:"routePath" gorm:"size:200;not null;comment:路由路径"`
	Component       string          `json:"component" gorm:"size:200;not null;comment:组件名称"`
	I18NKey         string          `json:"i18NKey" gorm:"size:100;not null;comment:国际化key"`
	IconType        string          `json:"iconType" gorm:"size:1;not null;comment:图标类型1iconify图标你2本地图标"`
	Icon            string          `json:"icon" gorm:"size:50;not null;comment:图标"`
	Status          string          `json:"status" gorm:"size:1;not null;default:1;comment:菜单状态1启用2禁用"`
	KeepAlive       bool            `json:"keepAlive" gorm:"not null;comment:是否缓存路由"`
	Constant        bool            `json:"constant" gorm:"not null;comment:是否常量路由"`
	OrderBy         int             `json:"order" gorm:"not null;comment:排序,在同级路由中，越小越靠前"`
	Href            string          `json:"href" gorm:"size:100;not null;comment:外链地址"`
	FixedIndexInTab int             `json:"fixedIndexInTab" gorm:"not null;comment:固定在标签页中的序号"`
	HideInMenu      bool            `json:"hideInMenu" gorm:"not null;comment:是否隐藏菜单"`
	ActiveMenu      string          `json:"activeMenu" gorm:"size:100;not null;comment:高亮的菜单"`
	MultiTab        bool            `json:"multiTab" gorm:"not null;comment:是否支持多页签"`
	Query           RouteParamJsonB `json:"query" gorm:"type:json;comment:路由参数"`
	Buttons         []*ButtonModel  `json:"buttons" gorm:"foreignKey:MenuId"`
	Apis            []*ApiModel     `json:"apis" gorm:"foreignKey:MenuId"`
	Children        []*MenuModel    `json:"children" gorm:"foreignKey:ParentId"`
}

func (MenuModel) TableName() string {
	return "sys_menu"
}

const MenuStatusEnable = "1"

type RouteParam struct {
	Key string `json:"key"`
	Val string `json:"value"`
}

type RouteParamJsonB []*RouteParam

func (r RouteParamJsonB) Value() (driver.Value, error) {
	if r == nil || len(r) == 0 {
		return nil, nil
	}
	jsonBytes, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}
	return string(jsonBytes), nil
}

func (r *RouteParamJsonB) Scan(src any) error {
	if src == nil {
		*r = make([]*RouteParam, 0)
		return nil
	}

	var data []byte
	switch v := src.(type) {
	case string:
		data = []byte(v)
	case []byte:
		data = v
	default:
		return fmt.Errorf("不支持的类型: %T", src)
	}

	if len(data) == 0 || string(data) == "[]" {
		*r = make([]*RouteParam, 0)
		return nil
	}

	return json.Unmarshal(data, r)
}
