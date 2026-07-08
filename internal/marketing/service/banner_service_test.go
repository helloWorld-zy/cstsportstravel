package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/travel-booking/server/internal/marketing/domain"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupBannerTestDB(t *testing.T) (*gorm.DB, *BannerService) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&domain.Banner{})
	require.NoError(t, err)
	svc := NewBannerService(db, zap.NewNop())
	return db, svc
}

func TestBannerService_Update_TenantIsolation(t *testing.T) {
	_, svc := setupBannerTestDB(t)
	ctx := context.Background()

	banner := &domain.Banner{
		TenantID:  1,
		Position:  domain.BannerPositionHomeTop,
		Title:     "Original",
		ImageURL:  "https://example.com/original.jpg",
		Status:    domain.BannerStatusActive,
		StartTime: nil,
		EndTime:   nil,
		SortOrder: 1,
	}
	require.NoError(t, svc.Create(ctx, banner))

	updated := &domain.Banner{
		ID:        banner.ID,
		TenantID:  1,
		Position:  domain.BannerPositionHomeTop,
		Title:     "Updated",
		ImageURL:  "https://example.com/updated.jpg",
		Status:    domain.BannerStatusActive,
		SortOrder: 2,
		StartTime: nil,
		EndTime:   nil,
	}
	require.NoError(t, svc.Update(ctx, 1, updated))

	found, err := svc.GetByID(ctx, 1, banner.ID)
	require.NoError(t, err)
	assert.Equal(t, "Updated", found.Title)
	assert.Equal(t, 2, found.SortOrder)

	// Updating with wrong tenant should return not found and not modify the banner.
	updated.Title = "Hacked"
	err = svc.Update(ctx, 2, updated)
	assert.Equal(t, domain.ErrBannerNotFound, err)

	found, err = svc.GetByID(ctx, 1, banner.ID)
	require.NoError(t, err)
	assert.Equal(t, "Updated", found.Title)
}

func TestBannerService_Delete_TenantIsolation(t *testing.T) {
	_, svc := setupBannerTestDB(t)
	ctx := context.Background()

	banner := &domain.Banner{
		TenantID:  1,
		Position:  domain.BannerPositionHomeTop,
		Title:     "Banner",
		ImageURL:  "https://example.com/banner.jpg",
		Status:    domain.BannerStatusActive,
		StartTime: nil,
		EndTime:   nil,
		SortOrder: 1,
	}
	require.NoError(t, svc.Create(ctx, banner))

	// Delete with wrong tenant should return not found.
	err := svc.Delete(ctx, 2, banner.ID)
	assert.Equal(t, domain.ErrBannerNotFound, err)

	// Delete with correct tenant should succeed.
	require.NoError(t, svc.Delete(ctx, 1, banner.ID))

	_, err = svc.GetByID(ctx, 1, banner.ID)
	assert.Equal(t, domain.ErrBannerNotFound, err)
}

func TestBannerService_GetActiveBanners(t *testing.T) {
	_, svc := setupBannerTestDB(t)
	ctx := context.Background()

	now := time.Now()
	start := now.Add(-time.Hour)
	end := now.Add(time.Hour)
	banner := &domain.Banner{
		TenantID:  1,
		Position:  domain.BannerPositionHomeTop,
		Title:     "Active",
		ImageURL:  "https://example.com/active.jpg",
		Status:    domain.BannerStatusActive,
		StartTime: &start,
		EndTime:   &end,
		SortOrder: 1,
	}
	require.NoError(t, svc.Create(ctx, banner))

	active, err := svc.GetActiveBanners(ctx, 1, domain.BannerPositionHomeTop)
	require.NoError(t, err)
	assert.Len(t, active, 1)

	active, err = svc.GetActiveBanners(ctx, 2, domain.BannerPositionHomeTop)
	require.NoError(t, err)
	assert.Len(t, active, 0)
}
