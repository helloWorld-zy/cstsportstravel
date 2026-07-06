// Package cache provides tenant-isolated Redis cache operations.
// Key format: tenant:{tenant_id}:{entity}:{pk}
package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// TenantCache provides Redis cache operations with tenant isolation.
// All keys are prefixed with tenant:{tenant_id}: to prevent cross-tenant data leaks.
type TenantCache struct {
	client *redis.Client
}

// NewTenantCache creates a new TenantCache.
func NewTenantCache(client *redis.Client) *TenantCache {
	return &TenantCache{client: client}
}

// Key generates a tenant-isolated Redis key.
// Format: tenant:{tenant_id}:{entity}:{pk}
func (c *TenantCache) Key(tenantID int64, entity string, pk interface{}) string {
	return fmt.Sprintf("tenant:%d:%s:%v", tenantID, entity, pk)
}

// KeyPrefix generates a tenant-isolated Redis key prefix for pattern matching.
// Format: tenant:{tenant_id}:{entity}:*
func (c *TenantCache) KeyPrefix(tenantID int64, entity string) string {
	return fmt.Sprintf("tenant:%d:%s:*", tenantID, entity)
}

// Set stores a value with tenant isolation.
func (c *TenantCache) Set(ctx context.Context, tenantID int64, entity string, pk interface{}, value interface{}, ttl time.Duration) error {
	key := c.Key(tenantID, entity, pk)
	return c.client.Set(ctx, key, value, ttl).Err()
}

// Get retrieves a value with tenant isolation.
func (c *TenantCache) Get(ctx context.Context, tenantID int64, entity string, pk interface{}) (string, error) {
	key := c.Key(tenantID, entity, pk)
	return c.client.Get(ctx, key).Result()
}

// Delete removes a value with tenant isolation.
func (c *TenantCache) Delete(ctx context.Context, tenantID int64, entity string, pk interface{}) error {
	key := c.Key(tenantID, entity, pk)
	return c.client.Del(ctx, key).Err()
}

// DeleteByTenant removes all cached data for a tenant entity type.
func (c *TenantCache) DeleteByTenant(ctx context.Context, tenantID int64, entity string) error {
	pattern := c.KeyPrefix(tenantID, entity)
	var cursor uint64
	for {
		keys, nextCursor, err := c.client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			if err := c.client.Del(ctx, keys...).Err(); err != nil {
				return err
			}
		}
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
	return nil
}

// SetBrandConfig caches the brand configuration for a tenant.
func (c *TenantCache) SetBrandConfig(ctx context.Context, tenantID int64, config interface{}) error {
	key := fmt.Sprintf("tenant:%d:brand", tenantID)
	return c.client.Set(ctx, key, config, 30*time.Minute).Err()
}

// GetBrandConfig retrieves the cached brand configuration for a tenant.
func (c *TenantCache) GetBrandConfig(ctx context.Context, tenantID int64) (string, error) {
	key := fmt.Sprintf("tenant:%d:brand", tenantID)
	return c.client.Get(ctx, key).Result()
}

// InvalidateBrandConfig removes the cached brand configuration for a tenant.
func (c *TenantCache) InvalidateBrandConfig(ctx context.Context, tenantID int64) error {
	key := fmt.Sprintf("tenant:%d:brand", tenantID)
	return c.client.Del(ctx, key).Err()
}
