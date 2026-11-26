package models

func IsSuper(roles ...*RoleModel) bool {
	for _, role := range roles {
		if isSuper(role.Code) {
			return true
		}
	}
	return false
}

func IsSuperByCode(roleCodes ...string) bool {
	for _, roleCode := range roleCodes {
		if isSuper(roleCode) {
			return true
		}
	}
	return false
}

func isSuper(roleCode string) bool {
	return roleCode == SuperRoleCode
}
