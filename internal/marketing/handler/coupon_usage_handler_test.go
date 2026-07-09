package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/marketing/domain"
	"github.com/travel-booking/server/internal/marketing/repository"
)

func setupCouponUsageTest(t *testing.T) (*gin.Engine, *gorm.DB) {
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

	couponRepo := repository.NewCouponRepository(db)
	claimRepo := repository.NewCouponClaimRepository(db)
	h := NewCouponUsageHandler(couponRepo, claimRepo, db, zap.NewNop())

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/coupons/occupy", func(c *gin.Context) {
		uid, _ := strconv.ParseInt(c.GetHeader("X-Test-User-ID"), 10, 64)
		c.Set("tenant_id", int64(1))
		c.Set("user_id", uid)
		h.OccupyCoupon(c)
	})
	return r, db
}

func TestCouponUsageHandler_OccupyCoupon_IDOR(t *testing.T) {
	r, db := setupCouponUsageTest(t)

	claim := &domain.CouponClaim{
		TenantID:  1,
		CouponID:  1,
		UserID:    42,
		Status:    domain.ClaimStatusAvailable,
		ClaimedAt: time.Now(),
	}
	require.NoError(t, db.Create(claim).Error)

	body, _ := json.Marshal(OccupyCouponRequest{ClaimID: claim.ID, OrderID: 100})

	// Same owner: should succeed.
	req1 := httptest.NewRequest(http.MethodPost, "/coupons/occupy", bytes.NewReader(body))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set("X-Test-User-ID", "42")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)
	assert.Equal(t, http.StatusOK, w1.Code, w1.Body.String())

	// Reset claim status for the cross-user attempt.
	require.NoError(t, db.Model(&domain.CouponClaim{}).Where("id = ?", claim.ID).Update("status", domain.ClaimStatusAvailable).Error)

	// Different user: should be forbidden (R058 IDOR fix).
	req2 := httptest.NewRequest(http.MethodPost, "/coupons/occupy", bytes.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("X-Test-User-ID", "99")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusForbidden, w2.Code, w2.Body.String())
	assert.Contains(t, w2.Body.String(), "does not belong to current user")
}
