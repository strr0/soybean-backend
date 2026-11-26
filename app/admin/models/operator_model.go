package models

import "github.com/samber/lo"

type OperatorModel struct {
	CreateById int        `json:"createById" gorm:"comment:创建人id"`
	CreatedBy  *UserModel `json:"createdBy" gorm:"foreignKey:CreateById;references:ID"`
	UpdateById int        `json:"updateById" gorm:"comment:更新人id"`
	UpdatedBy  *UserModel `json:"updatedBy" gorm:"foreignKey:UpdateById;references:ID"`
}

func (r *OperatorModel) SafeCreateByNickName() string {
	return lo.IfF(r.CreatedBy != nil, func() string { return r.CreatedBy.NickName }).Else("")
}

func (r *OperatorModel) SafeUpdateByNickName() string {
	return lo.IfF(r.UpdatedBy != nil, func() string { return r.UpdatedBy.NickName }).Else("")
}

type RbacOperatorModel struct {
	CreateByUserId int        `json:"createByUserId" gorm:"comment:创建人id"`
	CreatedBy      *UserModel `json:"createdBy" gorm:"foreignKey:CreateByUserId;references:ID"`
	UpdateByUserId int        `json:"updateByUserId" gorm:"comment:更新人id"`
	UpdatedBy      *UserModel `json:"updatedBy" gorm:"foreignKey:UpdateByUserId;references:ID"`
}

func (r *RbacOperatorModel) SafeCreateByNickName() string {
	return lo.IfF(r.CreatedBy != nil, func() string { return r.CreatedBy.NickName }).Else("")
}

func (r *RbacOperatorModel) SafeUpdateByNickName() string {
	return lo.IfF(r.UpdatedBy != nil, func() string { return r.UpdatedBy.NickName }).Else("")
}
