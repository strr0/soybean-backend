package service

import (
	"context"
	"errors"
	"strconv"

	"github.com/samber/lo"
	"gorm.io/gorm"
	"soybean-backend/app/admin/models"
	"soybean-backend/app/admin/service/dto"
	"soybean-backend/app/admin/service/vo"
	"soybean-backend/common/cache"
	commonservice "soybean-backend/common/service"
)

type RoleService struct {
	commonservice.Service
	Cache *cache.RBACCache
}

func (s *RoleService) CreateRole(req *dto.CreateRoleDTO, operatorID int) (int, error) {
	var count int64
	if err := s.Orm.Model(&models.RoleModel{}).Where("code = ?", req.RoleCode).Count(&count).Error; err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, errors.New("角色编码已存在")
	}
	role := &models.RoleModel{
		Name:   req.RoleName,
		Code:   req.RoleCode,
		Desc:   req.RoleDesc,
		Status: req.Status,
		RbacOperatorModel: models.RbacOperatorModel{
			CreateByUserId: operatorID,
			UpdateByUserId: operatorID,
		},
	}
	if err := s.Orm.Create(role).Error; err != nil {
		return 0, err
	}
	return role.ID, nil
}

func (s *RoleService) UpdateRole(req *dto.UpdateRoleDTO, operatorID int) error {
	var oldCode string
	if err := s.Orm.Transaction(func(tx *gorm.DB) error {
		var role models.RoleModel
		if err := tx.Where("id = ?", req.Id).First(&role).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("角色不存在")
			}
			return err
		}
		if models.IsSuper(&role) {
			return errors.New("不允许修改超级管理员角色")
		}
		if req.RoleCode != role.Code {
			var count int64
			if err := tx.Model(&models.RoleModel{}).
				Where("code = ? AND id <> ?", req.RoleCode, req.Id).Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				return errors.New("角色编码已被其他角色使用")
			}
		}
		oldCode = role.Code
		updates := map[string]any{
			"name":              req.RoleName,
			"code":              req.RoleCode,
			"desc":              req.RoleDesc,
			"status":            req.Status,
			"update_by_user_id": operatorID,
		}
		if req.HomeMenuId != nil {
			updates["home_menu_id"] = *req.HomeMenuId
		}
		return tx.Model(&models.RoleModel{}).Where("id = ?", req.Id).Updates(updates).Error
	}); err != nil {
		return err
	}

	ctx := context.Background()
	if oldCode != req.RoleCode {
		if err := s.Cache.ClearRoleApiCache(ctx, oldCode); err != nil && s.Log != nil {
			s.Log.Error("清除旧角色缓存失败", "roleCode", oldCode, "error", err)
		}
	}
	if err := s.reloadRoleApis(req.RoleCode); err != nil && s.Log != nil {
		s.Log.Error("更新角色API缓存失败", "roleCode", req.RoleCode, "error", err)
	}
	return nil
}

func (s *RoleService) DeleteRole(roleID int) error {
	var roleCode string
	if err := s.Orm.Transaction(func(tx *gorm.DB) error {
		var role models.RoleModel
		if err := tx.Preload("Users").Where("id = ?", roleID).First(&role).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("角色不存在")
			}
			return err
		}
		if models.IsSuper(&role) {
			return errors.New("不允许删除超级管理员角色")
		}
		if len(role.Users) > 0 {
			return errors.New("有用户绑定该角色,无法删除")
		}
		if err := tx.Model(&role).Association("Apis").Clear(); err != nil {
			return err
		}
		if err := tx.Model(&role).Association("Menus").Clear(); err != nil {
			return err
		}
		if err := tx.Model(&role).Association("Buttons").Clear(); err != nil {
			return err
		}
		roleCode = role.Code
		return tx.Delete(&role).Error
	}); err != nil {
		return err
	}
	if err := s.Cache.ClearRoleApiCache(context.Background(), roleCode); err != nil && s.Log != nil {
		s.Log.Error("清除角色缓存失败", "roleCode", roleCode, "error", err)
	}
	return nil
}

func (s *RoleService) DeleteRoles(roleIDs []int) error {
	if len(roleIDs) == 0 {
		return errors.New("角色ID列表不能为空")
	}
	var roleCodes []string
	if err := s.Orm.Transaction(func(tx *gorm.DB) error {
		var roles []*models.RoleModel
		if err := tx.Preload("Users").Where("id IN ?", roleIDs).Find(&roles).Error; err != nil {
			return err
		}
		if len(roles) != len(roleIDs) {
			return errors.New("部分角色不存在")
		}
		for _, role := range roles {
			if models.IsSuper(role) {
				return errors.New("不允许删除超级管理员角色")
			}
			if len(role.Users) > 0 {
				return errors.New("有用户绑定该角色,无法删除")
			}
		}
		for _, role := range roles {
			if err := tx.Model(role).Association("Apis").Clear(); err != nil {
				return err
			}
			if err := tx.Model(role).Association("Menus").Clear(); err != nil {
				return err
			}
			if err := tx.Model(role).Association("Buttons").Clear(); err != nil {
				return err
			}
			roleCodes = append(roleCodes, role.Code)
		}
		return tx.Where("id IN ?", roleIDs).Delete(&models.RoleModel{}).Error
	}); err != nil {
		return err
	}
	for _, code := range roleCodes {
		if err := s.Cache.ClearRoleApiCache(context.Background(), code); err != nil && s.Log != nil {
			s.Log.Error("清除角色缓存失败", "roleCode", code, "error", err)
		}
	}
	return nil
}

func (s *RoleService) GetRoleList(req *dto.GetRoleListDTO) ([]*models.RoleModel, int64, error) {
	query := s.Orm.Model(&models.RoleModel{}).Preload("CreatedBy").Preload("UpdatedBy")
	if req.RoleName != "" {
		query = query.Where("name LIKE ?", "%"+req.RoleName+"%")
	}
	if req.RoleCode != "" {
		query = query.Where("code LIKE ?", "%"+req.RoleCode+"%")
	}
	if req.Status != nil && *req.Status != "" {
		query = query.Where("status = ?", *req.Status)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var roles []*models.RoleModel
	if err := query.Order("id DESC").Scopes(req.Paginate()).Find(&roles).Error; err != nil {
		return nil, 0, err
	}
	return roles, total, nil
}

func (s *RoleService) GetAllRoles() ([]*models.RoleModel, error) {
	var roles []*models.RoleModel
	err := s.Orm.Where("status = ?", models.RoleStatusEnable).Order("id ASC").Find(&roles).Error
	return roles, err
}

func (s *RoleService) ConvertRoleVO(roles []*models.RoleModel) []*vo.RoleItemVO {
	result := make([]*vo.RoleItemVO, 0, len(roles))
	for _, role := range roles {
		result = append(result, &vo.RoleItemVO{
			Id:         role.ID,
			CreateBy:   role.SafeCreateByNickName(),
			CreateTime: role.CreateTime(),
			UpdateBy:   role.SafeUpdateByNickName(),
			UpdateTime: role.UpdateTime(),
			Status:     role.Status,
			RoleName:   role.Name,
			RoleCode:   role.Code,
			RoleDesc:   role.Desc,
			HomeMenuId: role.HomeMenuId,
		})
	}
	return result
}

func (s *RoleService) ConvertSimplifyRoleVO(roles []*models.RoleModel) []*vo.RoleSimplifyItemVO {
	var result []*vo.RoleSimplifyItemVO
	for _, role := range roles {
		result = append(result, &vo.RoleSimplifyItemVO{
			Id:       strconv.Itoa(role.ID),
			RoleName: role.Name,
			RoleCode: role.Code,
		})
	}
	return result
}

func (s *RoleService) reloadRoleApis(roleCode string) error {
	var apis []*models.ApiModel
	if err := s.Orm.Table("sys_api").
		Joins("JOIN sys_role_apis ON sys_role_apis.api_model_id = sys_api.id").
		Joins("JOIN sys_role ON sys_role.id = sys_role_apis.role_model_id").
		Where("sys_role.code = ? AND sys_api.deleted_at = 0", roleCode).Find(&apis).Error; err != nil {
		return err
	}
	uniqueAPIs := lo.UniqBy(apis, func(api *models.ApiModel) int { return api.ID })
	roleAPIs := lo.Map(uniqueAPIs, func(api *models.ApiModel, _ int) cache.RoleAPI {
		return cache.RoleAPI{ID: api.ID, Method: api.Method, Path: api.Path, Auth: api.Auth}
	})
	return s.Cache.SetRoleApis(context.Background(), roleCode, roleAPIs)
}
