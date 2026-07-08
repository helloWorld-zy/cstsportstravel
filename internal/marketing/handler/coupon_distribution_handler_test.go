package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/marketing/domain"
	"github.com/travel-booking/server/internal/marketing/repository"
	sharedcache "github.com/travel-booking/server/internal/shared/cache"
)

func setupCouponClaimTest(t *testing.T) (*gin.Engine, *miniredis.Miniredis, *gorm.DB) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	schema := `
CREATE TABLE coupon (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    coupon_name TEXT NOT NULL,
    coupon_type TEXT NOT NULL,
    discount_amount INTEGER,
    discount_rate INTEGER,
    discount_cap INTEGER,
    min_consumption INTEGER,
    total_stock INTEGER NOT NULL,
    claimed_count INTEGER NOT NULL DEFAULT 0,
    used_count INTEGER NOT NULL DEFAULT 0,
    per_user_limit INTEGER NOT NULL DEFAULT 1,
    per_device_limit INTEGER,
    validity_type TEXT NOT NULL,
    valid_from DATETIME,
    valid_to DATETIME,
    valid_days INTEGER,
    applicable_scope TEXT NOT NULL DEFAULT 'all',
    applicable_ids TEXT,
    applicable_channels TEXT,
    stackable INTEGER NOT NULL DEFAULT 0,
    stackable_types TEXT,
    exchange_product_id INTEGER,
    status TEXT NOT NULL DEFAULT 'not_started',
    created_by INTEGER NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE coupon_claim (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    coupon_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    device_id TEXT,
    status TEXT NOT NULL DEFAULT 'available',
    order_id INTEGER,
    claimed_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    used_at DATETIME,
    expired_at DATETIME,
    returned_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	require.NoError(t, db.Exec(schema).Error)

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { rdb.Close(); mr.Close() })

	couponRepo := repository.NewCouponRepository(db)
	claimRepo := repository.NewCouponClaimRepository(db)
	h := NewCouponDistributionHandler(couponRepo, claimRepo, db, rdb, zap.NewNop())

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/coupons/:id/claim", func(c *gin.Context) {
		c.Set("tenant_id", int64(1))
		c.Set("user_id", int64(42))
		h.ClaimCoupon(c)
	})
	return r, mr, db
}

func TestCouponDistributionHandler_ClaimCoupon(t *testing.T) {
	r, _, db := setupCouponClaimTest(t)

	coupon := &domain.Coupon{
		TenantID:       1,
		CouponName:     "Test Coupon",
		CouponType:     domain.CouponTypeCash,
		DiscountAmount: 1000,
		TotalStock:     10,
		ClaimedCount:   0,
		PerUserLimit:   1,
		ValidityType:   domain.ValidityTypeRelative,
		Status:         domain.CouponStatusActive,
		CreatedBy:      1,
	}
	require.NoError(t, db.Create(coupon).Error)

	body, _ := json.Marshal(map[string]interface{}{})
	req := httptest.NewRequest(http.MethodPost, "/coupons/1/claim", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Coupon claimed successfully")

	var count int64
	require.NoError(t, db.Model(&domain.CouponClaim{}).Where("tenant_id = 1 AND coupon_id = 1 AND user_id = 42").Count(&count).Error)
	assert.Equal(t, int64(1), count)

	var updated domain.Coupon
	require.NoError(t, db.First(&updated, coupon.ID).Error)
	assert.Equal(t, 1, updated.ClaimedCount)
}

func TestCouponDistributionHandler_ClaimCoupon_UsesTenantCache(t *testing.T) {
	r, mr, db := setupCouponClaimTest(t)

	coupon := &domain.Coupon{
		TenantID:       1,
		CouponName:     "Test Coupon",
		CouponType:     domain.CouponTypeCash,
		DiscountAmount: 1000,
		TotalStock:     10,
		ClaimedCount:   0,
		PerUserLimit:   1,
		PerDeviceLimit: func() *int { v := 2; return &v }(),
		ValidityType:   domain.ValidityTypeRelative,
		Status:         domain.CouponStatusActive,
		CreatedBy:      1,
	}
	require.NoError(t, db.Create(coupon).Error)

	body, _ := json.Marshal(map[string]interface{}{})
	req := httptest.NewRequest(http.MethodPost, "/coupons/1/claim", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Device-ID", "device-abc")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// Verify the per-device counter used the tenant-isolated cache key format.
	tc := sharedcache.NewTenantCache(redis.NewClient(&redis.Options{Addr: mr.Addr()}))
	val, err := tc.Get(context.Background(), 1, "coupon", "1:device:device-abc:claims")
	require.NoError(t, err)
	assert.Equal(t, "1", val)
}
