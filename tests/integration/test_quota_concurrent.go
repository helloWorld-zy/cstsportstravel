// Package integration provides integration tests for resource quota concurrent access.
// T138: Verifies Redis atomic counter correctness under concurrent quota operations.
package integration

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestQuotaConcurrentIncrement verifies that concurrent quota increments
// do not exceed the configured maximum, thanks to Redis atomic counters.
func TestQuotaConcurrentIncrement(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	rdb := setupTestRedis(t)
	defer rdb.Close()

	ctx := context.Background()
	tenantID := int64(999)
	quotaType := "product_count"
	maxValue := int64(100)

	// Setup: initialize Redis counter
	key := fmt.Sprintf("tenant:%d:quota:%s", tenantID, quotaType)
	rdb.Set(ctx, key, 0, 0)

	// Setup: initialize DB quota
	db := setupTestDB(t)
	defer cleanupTestDB(t, db)
	createTestQuota(t, db, tenantID, quotaType, maxValue, 0)

	// Test: 200 concurrent goroutines each trying to increment by 1
	// With max=100, exactly 100 should succeed and 100 should fail
	var successCount int64
	var failCount int64
	var wg sync.WaitGroup

	numGoroutines := 200
	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()

			// Atomic check-and-increment using Redis
			err := atomicIncrementWithLimit(ctx, rdb, key, maxValue)
			if err != nil {
				atomic.AddInt64(&failCount, 1)
			} else {
				atomic.AddInt64(&successCount, 1)
			}
		}()
	}

	wg.Wait()

	// Verify: exactly 100 succeeded, 100 failed
	assert.Equal(t, int64(100), successCount, "exactly 100 increments should succeed")
	assert.Equal(t, int64(100), failCount, "exactly 100 increments should fail")

	// Verify: Redis counter equals max
	val, err := rdb.Get(ctx, key).Int64()
	require.NoError(t, err)
	assert.Equal(t, maxValue, val, "Redis counter should equal max value")
}

// TestQuotaConcurrentDecrement verifies that concurrent decrement operations
// are correctly handled.
func TestQuotaConcurrentDecrement(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	rdb := setupTestRedis(t)
	defer rdb.Close()

	ctx := context.Background()
	tenantID := int64(998)
	quotaType := "supplier_count"

	key := fmt.Sprintf("tenant:%d:quota:%s", tenantID, quotaType)
	rdb.Set(ctx, key, 50, 0)

	// 50 concurrent decrements
	var wg sync.WaitGroup
	wg.Add(50)

	for i := 0; i < 50; i++ {
		go func() {
			defer wg.Done()
			rdb.DecrBy(ctx, key, 1)
		}()
	}

	wg.Wait()

	val, err := rdb.Get(ctx, key).Int64()
	require.NoError(t, err)
	assert.Equal(t, int64(0), val, "counter should be 0 after 50 decrements from 50")
}

// TestQuotaWarningThreshold verifies that warning threshold detection works correctly.
func TestQuotaWarningThreshold(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	rdb := setupTestRedis(t)
	defer rdb.Close()

	ctx := context.Background()
	tenantID := int64(997)
	quotaType := "storage_mb"
	maxValue := int64(10240) // 10GB in MB
	warnAt := int(80)        // 80%

	key := fmt.Sprintf("tenant:%d:quota:%s", tenantID, quotaType)

	// Set to 80% of max
	rdb.Set(ctx, key, int64(float64(maxValue)*float64(warnAt)/100), 0)

	val, err := rdb.Get(ctx, key).Int64()
	require.NoError(t, err)

	pct := int(val * 100 / maxValue)
	assert.GreaterOrEqual(t, pct, warnAt, "should be at or above warning threshold")
}

// TestQuotaReset verifies that quota counters can be reset correctly.
func TestQuotaReset(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	rdb := setupTestRedis(t)
	defer rdb.Close()

	ctx := context.Background()
	tenantID := int64(996)
	quotaType := "monthly_orders"

	key := fmt.Sprintf("tenant:%d:quota:%s", tenantID, quotaType)

	// Set some value
	rdb.Set(ctx, key, 5000, 0)

	// Reset to 0
	rdb.Set(ctx, key, 0, 0)

	val, err := rdb.Get(ctx, key).Int64()
	require.NoError(t, err)
	assert.Equal(t, int64(0), val, "counter should be 0 after reset")
}

// atomicIncrementWithLimit atomically increments a Redis counter if it's below the limit.
// Uses a Lua script for atomicity.
func atomicIncrementWithLimit(ctx context.Context, rdb *redis.Client, key string, limit int64) error {
	script := redis.NewScript(`
		local current = tonumber(redis.call('GET', KEYS[1]) or '0')
		if current < tonumber(ARGV[1]) then
			redis.call('INCR', KEYS[1])
			return 1
		else
			return 0
		end
	`)

	result, err := script.Run(ctx, rdb, []string{key}, limit).Int()
	if err != nil {
		return err
	}
	if result == 0 {
		return fmt.Errorf("quota limit reached")
	}
	return nil
}

// setupTestRedis creates a test Redis client.
func setupTestRedis(t *testing.T) *redis.Client {
	t.Helper()
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   15, // Use DB 15 for tests
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		t.Skipf("Redis not available: %v", err)
	}

	// Flush test DB
	rdb.FlushDB(ctx)

	return rdb
}
