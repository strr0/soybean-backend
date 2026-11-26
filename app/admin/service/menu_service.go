package service

import (
	"errors"
	"strings"

	"github.com/samber/lo"
	"gorm.io/gorm"
	"soybean-backend/app/admin/models"
	"soybean-backend/app/admin/service/dto"
	"soybean-backend/app/admin/service/vo"
	commonservice "soybean-backend/common/service"
)

type MenuService struct {
	commonservice.Service
}

func (s *MenuService) AddMenu(req *dto.AddMenuDTO, operatorID int) (int, error) {
	if req.ParentId != 0 {
		var count int64
		if err := s.Orm.Model(&models.MenuModel{}).Where("id = ?", req.ParentId).Count(&count).Error; err != nil {
			return 0, err
		}
		if count == 0 {
			return 0, errors.New("父菜单不存在")
		}
	}

	menu := &models.MenuModel{
		ParentId:        req.ParentId,
		MenuType:        req.MenuType,
		MenuName:        req.MenuName,
		RouteName:       req.RouteName,
		RoutePath:       req.RoutePath,
		Component:       req.Component,
		I18NKey:         req.I18NKey,
		IconType:        req.IconType,
		Icon:            req.Icon,
		Status:          req.Status,
		KeepAlive:       req.KeepAlive,
		Constant:        req.Constant,
		OrderBy:         req.Order,
		Href:            req.Href,
		FixedIndexInTab: req.FixedIndexInTab,
		HideInMenu:      req.HideInMenu,
		ActiveMenu:      req.ActiveMenu,
		MultiTab:        req.MultiTab,
		Query:           req.Query,
		RbacOperatorModel: models.RbacOperatorModel{
			CreateByUserId: operatorID,
		},
	}
	for _, button := range req.Buttons {
		menu.Buttons = append(menu.Buttons, &models.ButtonModel{Label: button.Desc, Code: button.Code})
	}
	if err := s.Orm.Create(menu).Error; err != nil {
		return 0, err
	}
	return menu.ID, nil
}

func (s *MenuService) UpdateMenu(req *dto.EditMenuDTO, operatorID int) error {
	return s.Orm.Transaction(func(tx *gorm.DB) error {
		var menu models.MenuModel
		if err := tx.Where("id = ?", req.Id).First(&menu).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("菜单不存在")
			}
			return err
		}
		if req.ParentId != 0 && req.ParentId != menu.ParentId {
			var count int64
			if err := tx.Model(&models.MenuModel{}).Where("id = ?", req.ParentId).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				return errors.New("父菜单不存在")
			}
		}

		updates := map[string]any{
			"parent_id":          req.ParentId,
			"menu_type":          req.MenuType,
			"menu_name":          req.MenuName,
			"route_name":         req.RouteName,
			"route_path":         req.RoutePath,
			"component":          req.Component,
			"i18n_key":           req.I18NKey,
			"icon_type":          req.IconType,
			"icon":               req.Icon,
			"status":             req.Status,
			"keep_alive":         req.KeepAlive,
			"constant":           req.Constant,
			"order_by":           req.Order,
			"href":               req.Href,
			"fixed_index_in_tab": req.FixedIndexInTab,
			"hide_in_menu":       req.HideInMenu,
			"active_menu":        req.ActiveMenu,
			"multi_tab":          req.MultiTab,
			"update_by_user_id":  operatorID,
			"query":              req.Query,
		}
		if err := tx.Model(&models.MenuModel{}).Where("id = ?", req.Id).Updates(updates).Error; err != nil {
			return err
		}
		return updateMenuButtons(tx, req.Id, req.Buttons)
	})
}

func updateMenuButtons(tx *gorm.DB, menuID int, buttons []dto.ButtonDTO) error {
	if len(buttons) == 0 {
		return nil
	}
	var existing []*models.ButtonModel
	if err := tx.Where("menu_id = ?", menuID).Find(&existing).Error; err != nil {
		return err
	}
	byCode := make(map[string]*models.ButtonModel, len(existing))
	for _, button := range existing {
		byCode[button.Code] = button
	}
	keep := make(map[string]struct{}, len(buttons))
	for _, input := range buttons {
		keep[input.Code] = struct{}{}
		if button, exists := byCode[input.Code]; exists {
			if button.Label != input.Desc {
				if err := tx.Model(&models.ButtonModel{}).Where("id = ?", button.ID).
					Update("label", input.Desc).Error; err != nil {
					return err
				}
			}
			continue
		}

		button := &models.ButtonModel{MenuId: menuID, Label: input.Desc, Code: input.Code}
		err := tx.Create(button).Error
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			if err := tx.Model(&models.ButtonModel{}).Where("code = ?", input.Code).
				Updates(map[string]any{"menu_id": menuID, "label": input.Desc}).Error; err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
	}

	var removeIDs []int
	for _, button := range existing {
		if _, exists := keep[button.Code]; !exists {
			removeIDs = append(removeIDs, button.ID)
		}
	}
	if len(removeIDs) > 0 {
		if err := tx.Table("sys_role_buttons").Where("button_model_id IN ?", removeIDs).Delete("").Error; err != nil {
			return err
		}
		return tx.Where("id IN ?", removeIDs).Delete(&models.ButtonModel{}).Error
	}
	return nil
}

func (s *MenuService) DeleteMenu(id int) error {
	return s.Orm.Transaction(func(tx *gorm.DB) error {
		var menu models.MenuModel
		if err := tx.Where("id = ?", id).First(&menu).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("菜单不存在")
			}
			return err
		}
		var count int64
		if err := tx.Model(&models.MenuModel{}).Where("parent_id = ?", id).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return errors.New("请先删除子菜单")
		}
		if err := tx.Table("sys_role_menus").Where("menu_model_id = ?", id).Delete("").Error; err != nil {
			return err
		}
		if err := tx.Table("sys_role_buttons").Where("button_model_id IN (?)",
			tx.Model(&models.ButtonModel{}).Select("id").Where("menu_id = ?", id)).Delete("").Error; err != nil {
			return err
		}
		if err := tx.Table("sys_role_apis").Where("api_model_id IN (?)",
			tx.Model(&models.ApiModel{}).Select("id").Where("menu_id = ?", id)).Delete("").Error; err != nil {
			return err
		}
		if err := tx.Where("menu_id = ?", id).Delete(&models.ButtonModel{}).Error; err != nil {
			return err
		}
		if err := tx.Where("menu_id = ?", id).Delete(&models.ApiModel{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.MenuModel{}, id).Error
	})
}

func (s *MenuService) DeleteMenus(ids []int) error {
	if len(ids) == 0 {
		return errors.New("未选择要删除的菜单")
	}
	var count int64
	if err := s.Orm.Model(&models.MenuModel{}).Where("parent_id IN ?", ids).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("请先删除子菜单")
	}
	return s.Orm.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("sys_role_menus").Where("menu_model_id IN ?", ids).Delete("").Error; err != nil {
			return err
		}
		if err := tx.Table("sys_role_buttons").Where("button_model_id IN (?)",
			tx.Model(&models.ButtonModel{}).Select("id").Where("menu_id IN ?", ids)).Delete("").Error; err != nil {
			return err
		}
		if err := tx.Table("sys_role_apis").Where("api_model_id IN (?)",
			tx.Model(&models.ApiModel{}).Select("id").Where("menu_id IN ?", ids)).Delete("").Error; err != nil {
			return err
		}
		if err := tx.Where("menu_id IN ?", ids).Delete(&models.ButtonModel{}).Error; err != nil {
			return err
		}
		if err := tx.Where("menu_id IN ?", ids).Delete(&models.ApiModel{}).Error; err != nil {
			return err
		}
		return tx.Where("id IN ?", ids).Delete(&models.MenuModel{}).Error
	})
}

func (s *MenuService) GetMenuList(req *dto.GetMenuListDTO) ([]*models.MenuModel, int64, error) {
	query := s.Orm.Model(&models.MenuModel{}).Where("constant = ? AND parent_id = ?", false, 0)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var menus []*models.MenuModel
	if err := query.Preload("Buttons").Preload("CreatedBy").Preload("UpdatedBy").
		Order("order_by ASC").Scopes(req.Paginate()).Find(&menus).Error; err != nil {
		return nil, 0, err
	}
	for _, menu := range menus {
		if err := s.loadChildren(menu); err != nil {
			return nil, 0, err
		}
	}
	return menus, total, nil
}

func (s *MenuService) loadChildren(menu *models.MenuModel) error {
	var children []*models.MenuModel
	if err := s.Orm.Preload("Buttons").Preload("CreatedBy").Preload("UpdatedBy").
		Where("parent_id = ?", menu.ID).Order("order_by ASC").Find(&children).Error; err != nil {
		return err
	}
	menu.Children = children
	for _, child := range children {
		if err := s.loadChildren(child); err != nil {
			return err
		}
	}
	return nil
}

func (s *MenuService) GetMenuAll(constant bool) ([]*models.MenuModel, error) {
	var menus []*models.MenuModel
	err := s.Orm.Where("constant = ?", constant).Preload("Buttons").Preload("CreatedBy").Preload("UpdatedBy").
		Order("order_by ASC").Find(&menus).Error
	return menus, err
}

func (s *MenuService) GetNoConstantMenuAll() ([]*models.MenuModel, error) {
	var menus []*models.MenuModel
	err := s.Orm.Where("constant = ?", false).Order("order_by ASC").Find(&menus).Error
	return menus, err
}

func (s *MenuService) GetMenuTree() ([]*models.MenuModel, error) {
	menus, err := s.GetNoConstantMenuAll()
	if err != nil {
		return nil, err
	}
	return s.BuildMenuTree(menus), nil
}

func (s *MenuService) GetMenuInfo(menuID int) (*models.MenuModel, error) {
	var menu models.MenuModel
	if err := s.Orm.Preload("Buttons").Where("id = ?", menuID).First(&menu).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("菜单不存在")
		}
		return nil, err
	}
	return &menu, nil
}

func (s *MenuService) GetAllPageNames() ([]string, error) {
	var menus []*models.MenuModel
	if err := s.Orm.Where("menu_type = ? AND status = ?", "2", models.MenuStatusEnable).
		Order("order_by ASC").Find(&menus).Error; err != nil {
		return nil, err
	}
	var names []string
	for _, menu := range menus {
		if menu.Component != "" {
			names = append(names, menu.RouteName)
		}
	}
	return names, nil
}

func (s *MenuService) RouteExists(routeName string) (bool, error) {
	if routeName == "" {
		return false, nil
	}
	var count int64
	err := s.Orm.Model(&models.MenuModel{}).Where("route_name = ? AND status = ?", routeName, models.MenuStatusEnable).
		Count(&count).Error
	return count > 0, err
}

func (s *MenuService) ConvertFrontMenu(menus []*models.MenuModel) []*vo.FrontRouteItemVO {
	result := make([]*vo.FrontRouteItemVO, 0, len(menus))
	for _, menu := range menus {
		route := &vo.FrontRouteItemVO{
			Name:      menu.RouteName,
			Path:      menu.RoutePath,
			Component: menu.Component,
			Meta: vo.FrontRouteMetaVO{
				Title:      menu.MenuName,
				I18NKey:    menu.I18NKey,
				Icon:       menu.Icon,
				Order:      menu.OrderBy,
				HideInMenu: menu.HideInMenu,
				MultiTab:   menu.MultiTab,
				ActiveMenu: menu.ActiveMenu,
				KeepAlive:  menu.KeepAlive,
				Constant:   menu.Constant,
			},
			Props:    strings.Contains(menu.RoutePath, ":"),
			Children: s.ConvertFrontMenu(menu.Children),
		}
		if menu.Component == "" && len(menu.Children) > 0 {
			route.Redirect = menu.Children[0].RoutePath
		}
		result = append(result, route)
	}
	return result
}

func (s *MenuService) ConvertMenuVO(menus []*models.MenuModel) []*vo.MenuVO {
	result := make([]*vo.MenuVO, 0, len(menus))
	for _, menu := range menus {
		result = append(result, &vo.MenuVO{
			Id:              menu.ID,
			ParentId:        menu.ParentId,
			MenuType:        menu.MenuType,
			MenuName:        menu.MenuName,
			RouteName:       menu.RouteName,
			RoutePath:       menu.RoutePath,
			Component:       menu.Component,
			I18NKey:         menu.I18NKey,
			IconType:        menu.IconType,
			Icon:            menu.Icon,
			Status:          menu.Status,
			KeepAlive:       menu.KeepAlive,
			Constant:        menu.Constant,
			Order:           menu.OrderBy,
			Href:            menu.Href,
			FixedIndexInTab: menu.FixedIndexInTab,
			HideInMenu:      menu.HideInMenu,
			ActiveMenu:      menu.ActiveMenu,
			MultiTab:        menu.MultiTab,
			CreateBy:        menu.SafeCreateByNickName(),
			UpdateBy:        menu.SafeUpdateByNickName(),
			CreateTime:      menu.CreateTime(),
			UpdateTime:      menu.UpdateTime(),
			Query:           menu.Query,
			Buttons:         s.ConvertButtonVO(menu.Buttons),
			Children:        s.ConvertMenuVO(menu.Children),
		})
	}
	return result
}

func (s *MenuService) ConvertButtonVO(buttons []*models.ButtonModel) []*vo.ButtonVO {
	result := make([]*vo.ButtonVO, 0, len(buttons))
	for _, button := range buttons {
		result = append(result, &vo.ButtonVO{Code: button.Code, Desc: button.Label})
	}
	return result
}

func (s *MenuService) ConvertMenuTreeVO(menus []*models.MenuModel) []*vo.MenuTreeVO {
	result := make([]*vo.MenuTreeVO, 0, len(menus))
	for _, menu := range menus {
		result = append(result, &vo.MenuTreeVO{
			Id:       menu.ID,
			Label:    menu.MenuName,
			PId:      menu.ParentId,
			Children: s.ConvertMenuTreeVO(menu.Children),
		})
	}
	return result
}

func (s *MenuService) GetMenuHomeByRoleIds(isSuper bool, roleIDs ...int) ([]*models.MenuModel, error) {
	if isSuper {
		roleIDs = []int{1}
	}
	if len(roleIDs) == 0 {
		return nil, nil
	}
	var roles []*models.RoleModel
	if err := s.Orm.Preload("HomeMenu").Where("home_menu_id IN ?", roleIDs).Order("id ASC").Find(&roles).Error; err != nil {
		return nil, err
	}
	menus := make([]*models.MenuModel, 0, len(roles))
	for _, role := range roles {
		if role.HomeMenu != nil {
			menus = append(menus, role.HomeMenu)
		}
	}
	return menus, nil
}

func (s *MenuService) GetMenuListByRoleIds(isSuper bool, roleIDs ...int) ([]*models.MenuModel, error) {
	var menus []*models.MenuModel
	if isSuper {
		if err := s.Orm.Where("constant = ?", false).
			Order("order_by ASC").Find(&menus).Error; err != nil {
			return nil, err
		}
	} else {
		if len(roleIDs) == 0 {
			return []*models.MenuModel{}, nil
		}
		var roles []*models.RoleModel
		if err := s.Orm.Preload("Menus").Where("id IN ?", roleIDs).Find(&roles).Error; err != nil {
			return nil, err
		}
		menuIDs := lo.Uniq(lo.FlatMap(roles, func(role *models.RoleModel, _ int) []int {
			return lo.Map(role.Menus, func(menu *models.MenuModel, _ int) int { return menu.ID })
		}))
		if len(menuIDs) > 0 {
			if err := s.Orm.Where("constant = ? AND status = ? AND id IN ?", false, models.MenuStatusEnable, menuIDs).
				Order("order_by ASC").Find(&menus).Error; err != nil {
				return nil, err
			}
		}
	}
	return s.BuildMenuTree(menus), nil
}

func (s *MenuService) BuildMenuTree(menus []*models.MenuModel) []*models.MenuModel {
	menuMap := lo.SliceToMap(menus, func(menu *models.MenuModel) (int, *models.MenuModel) { return menu.ID, menu })
	var roots []*models.MenuModel
	for _, menu := range menus {
		if menu.ParentId == 0 {
			roots = append(roots, menu)
		} else if parent, exists := menuMap[menu.ParentId]; exists {
			parent.Children = append(parent.Children, menu)
		}
	}
	if len(roots) == 0 {
		return menus
	}
	return roots
}

func (s *MenuService) GetAllButtons() ([]*models.ButtonModel, error) {
	var buttons []*models.ButtonModel
	err := s.Orm.Find(&buttons).Error
	return buttons, err
}

func (s *MenuService) GetButtonIdsByRole(roleID int) ([]int, error) {
	var role models.RoleModel
	if err := s.Orm.Preload("Buttons").Where("id = ?", roleID).First(&role).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("角色不存在")
		}
		return nil, err
	}
	if models.IsSuper(&role) {
		buttons, err := s.GetAllButtons()
		if err != nil {
			return nil, err
		}
		role.Buttons = buttons
	}
	return lo.Map(role.Buttons, func(button *models.ButtonModel, _ int) int { return button.ID }), nil
}

func (s *MenuService) AssignRoleButtons(roleID int, buttonIDs []int) error {
	return s.Orm.Transaction(func(tx *gorm.DB) error {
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
		buttons, err := findModelsByIDs[models.ButtonModel](tx, buttonIDs)
		if err != nil {
			return err
		}
		if len(buttons) != len(buttonIDs) {
			return errors.New("部分按钮不存在")
		}
		return tx.Model(&role).Association("Buttons").Replace(associationValues(buttons)...)
	})
}

func (s *MenuService) GetMenuIdsByRoleId(roleID int) (*vo.RoleMenuIdsVO, error) {
	var role models.RoleModel
	if err := s.Orm.Preload("Menus").Preload("HomeMenu").Where("id = ?", roleID).First(&role).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("角色不存在")
		}
		return nil, err
	}
	if models.IsSuper(&role) {
		var allMenus []*models.MenuModel
		if err := s.Orm.Find(&allMenus).Error; err != nil {
			return nil, err
		}
		role.Menus = allMenus
	}
	routeName := "home"
	if role.HomeMenu != nil {
		routeName = role.HomeMenu.RouteName
	}
	return &vo.RoleMenuIdsVO{
		MenuIds:       lo.Map(role.Menus, func(menu *models.MenuModel, _ int) int { return menu.ID }),
		HomeRouteName: routeName,
	}, nil
}

func (s *MenuService) UpdateMenuIdByRole(roleID int, req *dto.UpdateMenuIdByRoleDTO) error {
	return s.Orm.Transaction(func(tx *gorm.DB) error {
		var role models.RoleModel
		if err := tx.Where("id = ?", roleID).First(&role).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("角色不存在")
			}
			return err
		}
		if models.IsSuper(&role) {
			return errors.New("超级管理员不能修改菜单")
		}
		menus, err := findModelsByIDs[models.MenuModel](tx, req.MenuIds)
		if err != nil {
			return err
		}
		if len(menus) != len(req.MenuIds) {
			return errors.New("部分菜单不存在")
		}
		if err := tx.Model(&role).Association("Menus").Replace(associationValues(menus)...); err != nil {
			return err
		}
		if req.HomeRouteName != "" {
			var homeMenu models.MenuModel
			if err := tx.Where("route_name = ?", req.HomeRouteName).First(&homeMenu).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return errors.New("首页菜单不存在")
				}
				return err
			}
			return tx.Model(&models.RoleModel{}).Where("id = ?", roleID).
				Update("home_menu_id", homeMenu.ID).Error
		}
		return nil
	})
}

func associationValues[T any](items []*T) []any {
	values := make([]any, 0, len(items))
	for _, item := range items {
		values = append(values, item)
	}
	return values
}

func findModelsByIDs[T any](tx *gorm.DB, ids []int) ([]*T, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var models []*T
	err := tx.Where("id IN ?", ids).Find(&models).Error
	return models, err
}
