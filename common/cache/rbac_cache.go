package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	SuperRoleCode     = "R_SUPER"
	ApiNotRequireAuth = "2"
)

const (
	RoleApisCacheKey  = "soybean:rbac:role:%s:apis"
	UserRolesCacheKey = "soybean:rbac:user:%d:roles"
	ApiAuthCacheKey   = "soybean:rbac:api:%s:%s"
	CacheExpiration   = 12 * time.Hour
)

type RoleAPI struct {
	ID     int    `json:"id"`
	Method string `json:"method"`
	Path   string `json:"path"`
	Auth   string `json:"auth"`
}

var ErrCacheMiss = errors.New("cache miss")

type RBACCache struct {
	client *redis.Client
}

func NewRBACCache(client *redis.Client) *RBACCache {
	return &RBACCache{client: client}
}

func (c *RBACCache) SetRoleApis(ctx context.Context, roleCode string, apis []RoleAPI) error {
	data, err := json.Marshal(apis)
	if err != nil {
		return fmt.Errorf("serialize role apis: %w", err)
	}
	return c.client.Set(ctx, fmt.Sprintf(RoleApisCacheKey, roleCode), data, CacheExpiration).Err()
}

func (c *RBACCache) GetRoleApis(ctx context.Context, roleCode string) ([]RoleAPI, error) {
	result, err := c.client.Get(ctx, fmt.Sprintf(RoleApisCacheKey, roleCode)).Result()
	if errors.Is(err, redis.Nil) {
		return nil, ErrCacheMiss
	}
	if err != nil {
		return nil, err
	}
	var apis []RoleAPI
	if err := json.Unmarshal([]byte(result), &apis); err != nil {
		return nil, fmt.Errorf("deserialize role apis: %w", err)
	}
	return apis, nil
}

func (c *RBACCache) SetUserRoles(ctx context.Context, userID int, roleCodes []string) error {
	data, err := json.Marshal(roleCodes)
	if err != nil {
		return fmt.Errorf("serialize user roles: %w", err)
	}
	return c.client.Set(ctx, fmt.Sprintf(UserRolesCacheKey, userID), data, CacheExpiration).Err()
}

func (c *RBACCache) GetUserRoles(ctx context.Context, userID int) ([]string, error) {
	result, err := c.client.Get(ctx, fmt.Sprintf(UserRolesCacheKey, userID)).Result()
	if errors.Is(err, redis.Nil) {
		return nil, ErrCacheMiss
	}
	if err != nil {
		return nil, err
	}
	var roles []string
	if err := json.Unmarshal([]byte(result), &roles); err != nil {
		return nil, fmt.Errorf("deserialize user roles: %w", err)
	}
	return roles, nil
}

func (c *RBACCache) VerifyApiAuth(ctx context.Context, method, path string, roleCodes []string) (bool, error) {
	for _, roleCode := range roleCodes {
		if roleCode == SuperRoleCode {
			return true, nil
		}
	}

	key := fmt.Sprintf(ApiAuthCacheKey, method, path)
	auth, err := c.client.Get(ctx, key).Result()
	if err == nil && auth == ApiNotRequireAuth {
		return true, nil
	}
	if err != nil && !errors.Is(err, redis.Nil) {
		return false, err
	}

	for _, roleCode := range roleCodes {
		apis, err := c.GetRoleApis(ctx, roleCode)
		if errors.Is(err, ErrCacheMiss) {
			continue
		}
		if err != nil {
			return false, err
		}
		for _, api := range apis {
			if api.Method == method && api.Path == path {
				return true, nil
			}
		}
	}
	return false, nil
}

func (c *RBACCache) PreCacheApiAuth(ctx context.Context, api RoleAPI) error {
	return c.client.Set(ctx, fmt.Sprintf(ApiAuthCacheKey, api.Method, api.Path), api.Auth, CacheExpiration).Err()
}

func (c *RBACCache) ClearRoleApiCache(ctx context.Context, roleCode string) error {
	return c.client.Del(ctx, fmt.Sprintf(RoleApisCacheKey, roleCode)).Err()
}

func (c *RBACCache) ClearUserRoleCache(ctx context.Context, userID int) error {
	return c.client.Del(ctx, fmt.Sprintf(UserRolesCacheKey, userID)).Err()
}
