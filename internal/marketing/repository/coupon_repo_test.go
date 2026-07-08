package repository

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/travel-booking/server/internal/marketing/domain"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupCouponClaimTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.Exec(`CREATE TABLE coupon_claim (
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
	)`).Error
	require.NoError(t, err)
	return db
}

func TestCouponClaimRepository_TenantIsolation(t *testing.T) {
	db := setupCouponClaimTestDB(t)
	repo := NewCouponClaimRepository(db)

	now := time.Now()
	claim := &domain.CouponClaim{
		TenantID:  1,
		CouponID:  100,
		UserID:    10,
		DeviceID:  "device-1",
		Status:    domain.ClaimStatusAvailable,
		ClaimedAt: now,
	}
	require.NoError(t, repo.Create(claim))

	// FindByID should return the claim for the correct tenant.
	found, err := repo.FindByID(1, claim.ID)
	require.NoError(t, err)
	assert.Equal(t, claim.ID, found.ID)

	// FindByID with a different tenant should fail.
	_, err = repo.FindByID(2, claim.ID)
	assert.Error(t, err)

	// CountByUserAndCoupon should filter by tenant.
	count, err := repo.CountByUserAndCoupon(1, 10, 100)
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)

	count, err = repo.CountByUserAndCoupon(2, 10, 100)
	require.NoError(t, err)
	assert.Equal(t, int64(0), count)

	// CountByDeviceAndCoupon should filter by tenant.
	count, err = repo.CountByDeviceAndCoupon(1, "device-1", 100)
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)

	count, err = repo.CountByDeviceAndCoupon(2, "device-1", 100)
	require.NoError(t, err)
	assert.Equal(t, int64(0), count)

	// ListByUser should filter by tenant.
	claims, _, err := repo.ListByUser(1, 10, "all", 1, 10)
	require.NoError(t, err)
	assert.Len(t, claims, 1)

	claims, _, err = repo.ListByUser(2, 10, "all", 1, 10)
	require.NoError(t, err)
	assert.Len(t, claims, 0)
}

func TestCouponClaimRepository_OccupyUseReturn(t *testing.T) {
	db := setupCouponClaimTestDB(t)
	repo := NewCouponClaimRepository(db)

	now := time.Now()
	claim := &domain.CouponClaim{
		TenantID:  1,
		CouponID:  100,
		UserID:    10,
		Status:    domain.ClaimStatusAvailable,
		ClaimedAt: now,
	}
	require.NoError(t, repo.Create(claim))

	// Occupy claim with tenant isolation.
	require.NoError(t, repo.OccupyClaim(1, claim.ID, 999))
	found, err := repo.FindByID(1, claim.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.ClaimStatusOccupied, found.Status)
	assert.Equal(t, int64(999), *found.OrderID)

	// Use claim with tenant isolation.
	require.NoError(t, repo.UseClaim(1, claim.ID))
	found, err = repo.FindByID(1, claim.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.ClaimStatusUsed, found.Status)
	assert.NotNil(t, found.UsedAt)

	// Return claim with tenant isolation.
	require.NoError(t, repo.ReturnClaim(1, claim.ID))
	found, err = repo.FindByID(1, claim.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.ClaimStatusReturned, found.Status)
	assert.NotNil(t, found.ReturnedAt)

	// Operations on wrong tenant should fail.
	assert.Error(t, repo.UseClaim(2, claim.ID))
	assert.Error(t, repo.ReturnClaim(2, claim.ID))
}

func TestCouponClaimRepository_ExpireStaleClaims(t *testing.T) {
	db := setupCouponClaimTestDB(t)
	repo := NewCouponClaimRepository(db)

	expired := time.Now().Add(-time.Hour)
	claim := &domain.CouponClaim{
		TenantID:  1,
		CouponID:  100,
		UserID:    10,
		Status:    domain.ClaimStatusAvailable,
		ExpiredAt: &expired,
		ClaimedAt: time.Now(),
	}
	require.NoError(t, repo.Create(claim))

	affected, err := repo.ExpireStaleClaims(1)
	require.NoError(t, err)
	assert.Equal(t, int64(1), affected)

	found, err := repo.FindByID(1, claim.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.ClaimStatusExpired, found.Status)
}
