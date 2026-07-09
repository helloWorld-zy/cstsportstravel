package service

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/tenant/model"
	"github.com/travel-booking/server/internal/tenant/repository"
)

func setupTenantQuotaServiceTest(t *testing.T) (*TenantQuotaService, *miniredis.Miniredis, *redis.Client, *gorm.DB) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)

	schema := `
CREATE TABLE tenant_quota (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    quota_type TEXT NOT NULL,
    max_value INTEGER NOT NULL,
    current_value INTEGER NOT NULL DEFAULT 0,
    warn_threshold_pct INTEGER NOT NULL DEFAULT 80,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	require.NoError(t, db.Exec(schema).Error)

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close(); mr.Close() })

	repo := repository.NewTenantQuotaRepository(db)
	require.NoError(t, db.Create(&model.TenantQuota{
		TenantID:         1,
		QuotaType:        model.QuotaTypeProductCount,
		MaxValue:         5,
		CurrentValue:     0,
		WarnThresholdPct: 80,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}).Error)

	svc := NewTenantQuotaService(db, repo, nil, rdb, zap.NewNop())
	return svc, mr, rdb, db
}

func TestTenantQuotaService_IncrementQuota_Concurrency(t *testing.T) {
	svc, _, rdb, _ := setupTenantQuotaServiceTest(t)

	const concurrency = 10
	var success int64
	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := svc.IncrementQuota(1, model.QuotaTypeProductCount, 1); err == nil {
				atomic.AddInt64(&success, 1)
			}
		}()
	}
	wg.Wait()

	assert.Equal(t, int64(5), success, "only max (5) increments should succeed")

	finalVal, err := rdb.Get(context.Background(), "tenant:1:quota:product_count").Int64()
	require.NoError(t, err)
	assert.Equal(t, int64(5), finalVal, "Redis counter should equal max after concurrent increments")
}
