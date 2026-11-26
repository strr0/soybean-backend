package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/samber/lo"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"soybean-backend/app/admin/models"
	"soybean-backend/common/cache"
	commonmodels "soybean-backend/common/models"
	"soybean-backend/common/router"
	commonservice "soybean-backend/common/service"
)

type APIService struct {
	commonservice.Service
	Cache *cache.RBACCache
}

func (s *APIService) SyncAPIToDatabase(engine *router.Engine, menuID int) error {
	infos := engine.GetAPIs()
	if len(infos) == 0 {
		return nil
	}
	now := time.Now().UnixMilli()
	records := make([]*models.ApiModel, 0, len(infos))
	for _, info := range infos {
		auth := models.ApiNotRequireAuth
		if info.RequireAuth {
			auth = models.ApiRequireAuth
		}
		records = append(records, &models.ApiModel{
			MenuId: menuID,
			Name:   info.Name,
			Desc:   info.Desc,
			Method: info.Method,
			Path:   info.Path,
			Auth:   auth,
			Model: commonmodels.Model{
				CreatedAt: now,
				UpdatedAt: now,
			},
		})
	}

	if err := s.Orm.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "method"}, {Name: "path"}},
			DoUpdates: clause.AssignmentColumns([]string{"name", "desc", "auth", "updated_at", "deleted_at"}),
		}).Create(&records).Error; err != nil {
			return fmt.Errorf("upsert api records: %w", err)
		}
		valid := make(map[string]struct{}, len(records))
		for _, record := range records {
			valid[record.Method+":"+record.Path] = struct{}{}
		}
		var existing []*models.ApiModel
		if err := tx.Find(&existing).Error; err != nil {
			return err
		}
		var obsoleteIDs []int
		for _, api := range existing {
			if _, ok := valid[api.Method+":"+api.Path]; !ok {
				obsoleteIDs = append(obsoleteIDs, api.ID)
			}
		}
		if len(obsoleteIDs) == 0 {
			return nil
		}
		if err := tx.Table("sys_role_apis").Where("api_model_id IN ?", obsoleteIDs).Delete("").Error; err != nil {
			return err
		}
		return tx.Where("id IN ?", obsoleteIDs).Delete(&models.ApiModel{}).Error
	}); err != nil {
		return err
	}
	return s.ReloadAPICaches()
}

func (s *APIService) ReloadAPICaches() error {
	ctx := context.Background()
	var apis []*models.ApiModel
	if err := s.Orm.Find(&apis).Error; err != nil {
		return err
	}
	for _, api := range apis {
		if err := s.Cache.PreCacheApiAuth(ctx, cache.RoleAPI{
			ID: api.ID, Method: api.Method, Path: api.Path, Auth: api.Auth,
		}); err != nil {
			return err
		}
	}

	var roles []*models.RoleModel
	if err := s.Orm.Preload("Apis").Find(&roles).Error; err != nil {
		return err
	}
	for _, role := range roles {
		roleAPIs := lo.Map(role.Apis, func(api *models.ApiModel, _ int) cache.RoleAPI {
			return cache.RoleAPI{ID: api.ID, Method: api.Method, Path: api.Path, Auth: api.Auth}
		})
		if err := s.Cache.SetRoleApis(ctx, role.Code, roleAPIs); err != nil {
			return err
		}
	}
	return nil
}

func (s *APIService) GetAllApis(auth string) ([]*models.ApiModel, error) {
	query := s.Orm.Model(&models.ApiModel{}).Order("id DESC")
	if auth != "" {
		query = query.Where("auth = ?", auth)
	}
	var apis []*models.ApiModel
	err := query.Find(&apis).Error
	return apis, err
}

func (s *APIService) GetRoleApis(roleID int, auth string) ([]int, error) {
	var role models.RoleModel
	query := s.Orm.Where("id = ?", roleID)
	if auth != "" {
		query = query.Preload("Apis", "auth = ?", auth)
	} else {
		query = query.Preload("Apis")
	}
	if err := query.First(&role).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("角色不存在")
		}
		return nil, err
	}
	if models.IsSuper(&role) {
		apiQuery := s.Orm.Model(&models.ApiModel{})
		if auth != "" {
			apiQuery = apiQuery.Where("auth = ?", auth)
		}
		var allAPIs []*models.ApiModel
		if err := apiQuery.Find(&allAPIs).Error; err != nil {
			return nil, err
		}
		role.Apis = allAPIs
	}
	return lo.Map(role.Apis, func(api *models.ApiModel, _ int) int { return api.ID }), nil
}

func (s *APIService) AssignRoleApis(roleID int, apiIDs []int) error {
	var roleCode string
	if err := s.Orm.Transaction(func(tx *gorm.DB) error {
		var role models.RoleModel
		if err := tx.Where("id = ?", roleID).First(&role).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("角色不存在")
			}
			return err
		}
		if models.IsSuper(&role) {
			return errors.New("不允许修改超级管理员角色")
		}
		apis, err := findModelsByIDs[models.ApiModel](tx, apiIDs)
		if err != nil {
			return err
		}
		if len(apis) != len(apiIDs) {
			return errors.New("部分API不存在")
		}
		if err := tx.Model(&role).Association("Apis").Replace(associationValues(apis)...); err != nil {
			return err
		}
		roleCode = role.Code
		return nil
	}); err != nil {
		return err
	}

	var apis []*models.ApiModel
	if err := s.Orm.Table("sys_api").
		Joins("JOIN sys_role_apis ON sys_role_apis.api_model_id = sys_api.id").
		Joins("JOIN sys_role ON sys_role.id = sys_role_apis.role_model_id").
		Where("sys_role.code = ? AND sys_api.deleted_at = 0", roleCode).Find(&apis).Error; err != nil {
		return err
	}
	unique := lo.UniqBy(apis, func(api *models.ApiModel) int { return api.ID })
	roleAPIs := lo.Map(unique, func(api *models.ApiModel, _ int) cache.RoleAPI {
		return cache.RoleAPI{ID: api.ID, Method: api.Method, Path: api.Path, Auth: api.Auth}
	})
	return s.Cache.SetRoleApis(context.Background(), roleCode, roleAPIs)
}
