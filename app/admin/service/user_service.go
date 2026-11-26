package service

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/samber/lo"
	"gorm.io/gorm"
	"soybean-backend/app/admin/models"
	"soybean-backend/app/admin/service/dto"
	"soybean-backend/app/admin/service/vo"
	"soybean-backend/common/cache"
	"soybean-backend/common/jwt"
	"soybean-backend/common/password"
	commonservice "soybean-backend/common/service"
	"soybean-backend/config"
)

type UserService struct {
	commonservice.Service
	JWTConfig config.JWTConfig
	Cache     *cache.RBACCache
}

func (s *UserService) Login(req *dto.LoginDTO) (*vo.LoginVO, error) {
	var user models.UserModel
	if err := s.Orm.Preload("Roles").Where("user_name = ?", req.UserName).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, err
	}
	if err := password.VerifyPassword(user.Password, req.Password); err != nil {
		return nil, errors.New("密码错误")
	}

	if err := s.Orm.Model(&models.UserModel{}).Where("id = ?", user.ID).
		Update("last_login_time", time.Now().Unix()).Error; err != nil && s.Log != nil {
		s.Log.Error("更新最后登录时间失败", "error", err, "userId", user.ID)
	}

	roles := lo.Map(user.Roles, func(role *models.RoleModel, _ int) string { return role.Code })
	accessToken, err := jwt.GenerateToken(s.JWTConfig, uint(user.ID), user.UserName, roles, jwt.AccessToken)
	if err != nil {
		return nil, err
	}
	refreshToken, err := jwt.GenerateToken(s.JWTConfig, uint(user.ID), user.UserName, roles, jwt.RefreshToken)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	if err := s.Cache.SetUserRoles(ctx, user.ID, roles); err != nil && s.Log != nil {
		s.Log.Error("缓存用户角色失败", "error", err, "userId", user.ID)
	}
	return &vo.LoginVO{Token: accessToken, RefreshToken: refreshToken}, nil
}

func (s *UserService) GetUserInfo(userID int) (*vo.UserInfoVO, error) {
	var user models.UserModel
	if err := s.Orm.Preload("Roles.Buttons").Where("id = ?", userID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, err
	}

	roles := lo.Map(user.Roles, func(role *models.RoleModel, _ int) string { return role.Code })
	buttons := lo.Uniq(lo.FlatMap(user.Roles, func(role *models.RoleModel, _ int) []string {
		return lo.Map(role.Buttons, func(button *models.ButtonModel, _ int) string { return button.Code })
	}))
	return &vo.UserInfoVO{
		UserId:   strconv.Itoa(user.ID),
		UserName: user.UserName,
		Roles:    roles,
		Buttons:  buttons,
	}, nil
}

func (s *UserService) RefreshToken(refreshToken string) (*vo.LoginVO, error) {
	claims, err := jwt.ParseToken(s.JWTConfig, refreshToken)
	if err != nil {
		return nil, err
	}
	if claims.Subject != string(jwt.RefreshToken) {
		return nil, errors.New("无效的刷新令牌")
	}

	var user models.UserModel
	if err := s.Orm.Preload("Roles").Where("id = ?", claims.UserID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, err
	}

	roles := lo.Map(user.Roles, func(role *models.RoleModel, _ int) string { return role.Code })
	accessToken, err := jwt.GenerateToken(s.JWTConfig, uint(user.ID), user.UserName, roles, jwt.AccessToken)
	if err != nil {
		return nil, err
	}
	newRefreshToken, err := jwt.GenerateToken(s.JWTConfig, uint(user.ID), user.UserName, roles, jwt.RefreshToken)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	if err := s.Cache.SetUserRoles(ctx, user.ID, roles); err != nil && s.Log != nil {
		s.Log.Error("刷新令牌时更新用户角色缓存失败", "error", err, "userId", user.ID)
	}
	return &vo.LoginVO{Token: accessToken, RefreshToken: newRefreshToken}, nil
}

func (s *UserService) UpdateUserPassword(userID int, req *dto.UpdatePasswordDTO) error {
	var user models.UserModel
	if err := s.Orm.Where("id = ?", userID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("用户不存在")
		}
		return err
	}
	if err := password.VerifyPassword(user.Password, req.OldPassword); err != nil {
		return errors.New("旧密码错误")
	}
	hashedPassword, err := password.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}
	return s.Orm.Model(&models.UserModel{}).Where("id = ?", userID).
		Update("password", hashedPassword).Error
}

func (s *UserService) CreateUser(req *dto.CreateUserDTO, operatorID int) (int, error) {
	var count int64
	if err := s.Orm.Model(&models.UserModel{}).Where("user_name = ?", req.UserName).Count(&count).Error; err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, errors.New("用户名已存在")
	}
	if lo.Contains(req.UserRoles, models.SuperRoleCode) {
		return 0, errors.New("不允许创建超级管理员角色的用户")
	}

	hashedPassword, err := password.HashPassword("123456")
	if err != nil {
		return 0, err
	}
	user := &models.UserModel{
		UserName:   req.UserName,
		Password:   hashedPassword,
		NickName:   req.NickName,
		UserPhone:  req.UserPhone,
		UserEmail:  req.UserEmail,
		UserGender: req.UserGender,
		Status:     req.Status,
		OperatorModel: models.OperatorModel{
			CreateById: operatorID,
		},
	}

	err = s.Orm.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}
		if len(req.UserRoles) == 0 {
			return nil
		}
		var roles []*models.RoleModel
		if err := tx.Where("code IN ?", req.UserRoles).Find(&roles).Error; err != nil {
			return err
		}
		return tx.Model(user).Association("Roles").Append(associationValues(roles)...)
	})
	if err != nil {
		return 0, err
	}
	return user.ID, nil
}

func (s *UserService) UpdateUser(req *dto.UpdateUserDTO, operatorID int) error {
	rolesChanged := false
	if err := s.Orm.Transaction(func(tx *gorm.DB) error {
		var user models.UserModel
		if err := tx.Preload("Roles").Where("id = ?", req.Id).First(&user).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("用户不存在")
			}
			return err
		}

		currentRoles := lo.Map(user.Roles, func(role *models.RoleModel, _ int) string { return role.Code })
		currentSuper := lo.Contains(currentRoles, models.SuperRoleCode)
		requestSuper := lo.Contains(req.UserRoles, models.SuperRoleCode)
		if currentSuper != requestSuper {
			if currentSuper {
				return errors.New("不能将超级管理员降级为普通用户")
			}
			return errors.New("不能将普通用户提升为超级管理员")
		}

		if req.UserName != user.UserName {
			var count int64
			if err := tx.Model(&models.UserModel{}).
				Where("user_name = ? AND id <> ?", req.UserName, req.Id).Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				return errors.New("用户名已存在")
			}
		}

		updates := map[string]any{
			"user_name":    req.UserName,
			"nick_name":    req.NickName,
			"user_phone":   req.UserPhone,
			"user_email":   req.UserEmail,
			"user_gender":  req.UserGender,
			"status":       req.Status,
			"update_by_id": operatorID,
		}
		if err := tx.Model(&models.UserModel{}).Where("id = ?", req.Id).Updates(updates).Error; err != nil {
			return err
		}

		var roles []*models.RoleModel
		if len(req.UserRoles) > 0 {
			if err := tx.Where("code IN ?", req.UserRoles).Find(&roles).Error; err != nil {
				return err
			}
		}
		if err := tx.Model(&user).Association("Roles").Replace(associationValues(roles)...); err != nil {
			return err
		}

		rolesChanged = !equalStrings(currentRoles, req.UserRoles)
		return nil
	}); err != nil {
		return err
	}
	if rolesChanged {
		ctx := context.Background()
		if err := s.Cache.SetUserRoles(ctx, req.Id, req.UserRoles); err != nil && s.Log != nil {
			s.Log.Error("更新用户角色缓存失败", "error", err, "userId", req.Id)
		}
	}
	return nil
}

func (s *UserService) DeleteUser(userID int) error {
	if err := s.Orm.Transaction(func(tx *gorm.DB) error {
		var user models.UserModel
		if err := tx.Preload("Roles").Where("id = ?", userID).First(&user).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("用户不存在")
			}
			return err
		}
		if models.IsSuper(user.Roles...) {
			return errors.New("不能删除超级管理员账户")
		}
		if err := tx.Model(&user).Association("Roles").Clear(); err != nil {
			return err
		}
		return tx.Delete(&user).Error
	}); err != nil {
		return err
	}
	if err := s.Cache.ClearUserRoleCache(context.Background(), userID); err != nil && s.Log != nil {
		s.Log.Error("清除用户角色缓存失败", "error", err, "userId", userID)
	}
	return nil
}

func (s *UserService) DeleteUsers(userIDs []int) error {
	if len(userIDs) == 0 {
		return errors.New("用户ID列表不能为空")
	}
	if err := s.Orm.Transaction(func(tx *gorm.DB) error {
		var users []*models.UserModel
		if err := tx.Preload("Roles").Where("id IN ?", userIDs).Find(&users).Error; err != nil {
			return err
		}
		if len(users) != len(userIDs) {
			return errors.New("部分用户不存在")
		}
		for _, user := range users {
			if models.IsSuper(user.Roles...) {
				return errors.New("不能删除超级管理员账户")
			}
		}
		if err := tx.Table("sys_user_roles").Where("user_model_id IN ?", userIDs).Delete("").Error; err != nil {
			return err
		}
		return tx.Where("id IN ?", userIDs).Delete(&models.UserModel{}).Error
	}); err != nil {
		return err
	}
	for _, userID := range userIDs {
		if err := s.Cache.ClearUserRoleCache(context.Background(), userID); err != nil && s.Log != nil {
			s.Log.Error("清除用户角色缓存失败", "error", err, "userId", userID)
		}
	}
	return nil
}

func (s *UserService) GetUserRoles(userID int) ([]*models.RoleModel, error) {
	var user models.UserModel
	if err := s.Orm.Preload("Roles").Where("id = ?", userID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, err
	}
	return user.Roles, nil
}

func (s *UserService) GetUserList(req *dto.GetUserListDTO) ([]*models.UserModel, int64, error) {
	query := s.Orm.Model(&models.UserModel{})
	if req.UserName != "" {
		query = query.Where("user_name LIKE ?", "%"+req.UserName+"%")
	}
	if req.UserGender != nil && *req.UserGender != "" {
		query = query.Where("user_gender = ?", *req.UserGender)
	}
	if req.NickName != "" {
		query = query.Where("nick_name LIKE ?", "%"+req.NickName+"%")
	}
	if req.UserPhone != "" {
		query = query.Where("user_phone LIKE ?", "%"+req.UserPhone+"%")
	}
	if req.UserEmail != "" {
		query = query.Where("user_email LIKE ?", "%"+req.UserEmail+"%")
	}
	if req.UserStatus != nil && *req.UserStatus != "" {
		query = query.Where("status = ?", *req.UserStatus)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var users []*models.UserModel
	if err := query.Preload("Roles").Preload("CreatedBy").Preload("UpdatedBy").
		Order("id DESC").Scopes(req.Paginate()).Find(&users).Error; err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

func (s *UserService) ConvertUserVO(users []*models.UserModel) []*vo.UserItemVO {
	result := make([]*vo.UserItemVO, 0, len(users))
	for _, user := range users {
		result = append(result, &vo.UserItemVO{
			Id:         user.ID,
			CreateBy:   user.SafeCreateByNickName(),
			CreateTime: user.CreateTime(),
			UpdateBy:   user.SafeUpdateByNickName(),
			UpdateTime: user.UpdateTime(),
			Status:     user.Status,
			UserName:   user.UserName,
			UserGender: user.UserGender,
			NickName:   user.NickName,
			UserPhone:  user.UserPhone,
			UserEmail:  user.UserEmail,
			UserRoles:  lo.Map(user.Roles, func(role *models.RoleModel, _ int) string { return role.Code }),
		})
	}
	return result
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	set := make(map[string]struct{}, len(left))
	for _, value := range left {
		set[value] = struct{}{}
	}
	for _, value := range right {
		if _, exists := set[value]; !exists {
			return false
		}
	}
	return true
}
