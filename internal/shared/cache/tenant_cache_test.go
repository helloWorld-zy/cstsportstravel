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

func setupTenantCacheTest(t *testing.T) (*miniredis.Miniredis, *TenantCache) {
	s := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: s.Addr()})
	t.Cleanup(func() {
		_ = rdb.Close()
		s.Close()
	})
	return s, NewTenantCache(rdb)
}

func TestTenantCache_Key(t *testing.T) {
	_, tc := setupTenantCacheTest(t)

	key := tc.Key(42, "coupon", "123:device:abc:claims")
	assert.Equal(t, "tenant:42:coupon:123:device:abc:claims", key)
}

func TestTenantCache_KeyPrefix(t *testing.T) {
	_, tc := setupTenantCacheTest(t)

	prefix := tc.KeyPrefix(7, "product")
	assert.Equal(t, "tenant:7:product:*", prefix)
}

func TestTenantCache_SetGet(t *testing.T) {
	_, tc := setupTenantCacheTest(t)
	ctx := context.Background()

	require.NoError(t, tc.Set(ctx, 1, "user", 100, "alice", time.Minute))

	val, err := tc.Get(ctx, 1, "user", 100)
	require.NoError(t, err)
	assert.Equal(t, "alice", val)
}

func TestTenantCache_Get_NotFound(t *testing.T) {
	_, tc := setupTenantCacheTest(t)
	ctx := context.Background()

	_, err := tc.Get(ctx, 1, "user", 999)
	assert.ErrorIs(t, err, redis.Nil)
}

func TestTenantCache_Delete(t *testing.T) {
	_, tc := setupTenantCacheTest(t)
	ctx := context.Background()

	require.NoError(t, tc.Set(ctx, 1, "user", 100, "alice", time.Minute))
	require.NoError(t, tc.Delete(ctx, 1, "user", 100))

	_, err := tc.Get(ctx, 1, "user", 100)
	assert.ErrorIs(t, err, redis.Nil)
}

func TestTenantCache_DeleteByTenant(t *testing.T) {
	_, tc := setupTenantCacheTest(t)
	ctx := context.Background()

	require.NoError(t, tc.Set(ctx, 5, "user", 1, "a", time.Minute))
	require.NoError(t, tc.Set(ctx, 5, "user", 2, "b", time.Minute))
	require.NoError(t, tc.Set(ctx, 5, "config", 1, "c", time.Minute))
	require.NoError(t, tc.Set(ctx, 6, "user", 1, "d", time.Minute))

	require.NoError(t, tc.DeleteByTenant(ctx, 5, "user"))

	_, err := tc.Get(ctx, 5, "user", 1)
	assert.ErrorIs(t, err, redis.Nil)
	_, err = tc.Get(ctx, 5, "user", 2)
	assert.ErrorIs(t, err, redis.Nil)

	val, err := tc.Get(ctx, 5, "config", 1)
	require.NoError(t, err)
	assert.Equal(t, "c", val)

	val, err = tc.Get(ctx, 6, "user", 1)
	require.NoError(t, err)
	assert.Equal(t, "d", val)
}

func TestTenantCache_BrandConfig(t *testing.T) {
	_, tc := setupTenantCacheTest(t)
	ctx := context.Background()

	require.NoError(t, tc.SetBrandConfig(ctx, 3, `{"name":"brand"}`))

	val, err := tc.GetBrandConfig(ctx, 3)
	require.NoError(t, err)
	assert.Equal(t, `{"name":"brand"}`, val)

	require.NoError(t, tc.InvalidateBrandConfig(ctx, 3))
	_, err = tc.GetBrandConfig(ctx, 3)
	assert.ErrorIs(t, err, redis.Nil)
}
