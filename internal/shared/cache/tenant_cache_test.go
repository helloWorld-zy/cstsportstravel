package cache

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTenantCache(t *testing.T) (*TenantCache, *miniredis.Miniredis) {
	s := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: s.Addr()})
	t.Cleanup(func() { rdb.Close(); s.Close() })
	return NewTenantCache(rdb), s
}

func TestTenantCache_Key(t *testing.T) {
	c, _ := setupTenantCache(t)
	assert.Equal(t, "tenant:7:product:42", c.Key(7, "product", 42))
	assert.Equal(t, "tenant:7:product:*", c.KeyPrefix(7, "product"))
}

func TestTenantCache_SetGetDelete(t *testing.T) {
	c, _ := setupTenantCache(t)
	ctx := context.Background()

	require.NoError(t, c.Set(ctx, 7, "product", 42, "hello", time.Minute))
	val, err := c.Get(ctx, 7, "product", 42)
	require.NoError(t, err)
	assert.Equal(t, "hello", val)

	require.NoError(t, c.Delete(ctx, 7, "product", 42))
	_, err = c.Get(ctx, 7, "product", 42)
	assert.Error(t, err)
}

func TestTenantCache_DeleteByTenant(t *testing.T) {
	c, _ := setupTenantCache(t)
	ctx := context.Background()

	require.NoError(t, c.Set(ctx, 7, "product", 1, "a", time.Minute))
	require.NoError(t, c.Set(ctx, 7, "product", 2, "b", time.Minute))
	require.NoError(t, c.Set(ctx, 8, "product", 1, "c", time.Minute))

	require.NoError(t, c.DeleteByTenant(ctx, 7, "product"))

	_, err := c.Get(ctx, 7, "product", 1)
	assert.Error(t, err)
	_, err = c.Get(ctx, 7, "product", 2)
	assert.Error(t, err)

	val, err := c.Get(ctx, 8, "product", 1)
	require.NoError(t, err)
	assert.Equal(t, "c", val)
}

func TestTenantCache_BrandConfig(t *testing.T) {
	c, _ := setupTenantCache(t)
	ctx := context.Background()

	require.NoError(t, c.SetBrandConfig(ctx, 7, "config"))
	val, err := c.GetBrandConfig(ctx, 7)
	require.NoError(t, err)
	assert.Equal(t, "config", val)

	require.NoError(t, c.InvalidateBrandConfig(ctx, 7))
	_, err = c.GetBrandConfig(ctx, 7)
	assert.Error(t, err)
}
