package dto

import (
	"soybean-backend/app/admin/service/vo"
	"soybean-backend/common/dto"
)

type GetRoleListDTO struct {
	dto.Pagination
	RoleName string  `json:"roleName" form:"roleName"`
	RoleCode string  `json:"roleCode" form:"roleCode"`
	Status   *string `json:"status"  form:"status"`
}

type UpdateMenuIdByRoleDTO struct {
	vo.RoleMenuIdsVO
}
