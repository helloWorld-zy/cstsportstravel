// Package repository provides data access for the Admin domain.
package repository

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/admin/model"
)

// BannerRepository provides CRUD operations for HomepageBanner.
type BannerRepository struct {
	db *gorm.DB
}

// NewBannerRepository creates a new BannerRepository.
func NewBannerRepository(db *gorm.DB) *BannerRepository {
	return &BannerRepository{db: db}
}

// Create inserts a new banner record.
func (r *BannerRepository) Create(banner *model.HomepageBanner) error {
	return r.db.Create(banner).Error
}

// Update saves changes to an existing banner.
func (r *BannerRepository) Update(banner *model.HomepageBanner) error {
	return r.db.Save(banner).Error
}

// FindByID returns a banner by its primary key with tenant isolation.
func (r *BannerRepository) FindByID(tenantID, id int64) (*model.HomepageBanner, error) {
	var banner model.HomepageBanner
	err := r.db.Where("tenant_id = ? AND id = ?", tenantID, id).First(&banner).Error
	if err != nil {
		return nil, err
	}
	return &banner, nil
}

// Delete removes a banner by ID with tenant isolation (hard delete).
func (r *BannerRepository) Delete(tenantID, id int64) error {
	return r.db.Where("tenant_id = ? AND id = ?", tenantID, id).Delete(&model.HomepageBanner{}).Error
}

// ListBanners returns banners for admin management with tenant isolation and optional filters.
func (r *BannerRepository) ListBanners(tenantID int64, position string, status string) ([]model.HomepageBanner, error) {
	query := r.db.Model(&model.HomepageBanner{}).Where("tenant_id = ?", tenantID)

	if position != "" {
		query = query.Where("position = ?", position)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var banners []model.HomepageBanner
	err := query.Order("sort_order ASC, id DESC").Find(&banners).Error
	if err != nil {
		return nil, fmt.Errorf("list banners: %w", err)
	}
	return banners, nil
}

// FindActiveBanners returns currently active banners for public display with tenant isolation.
// The tenant filter is always applied; callers without a tenant context must resolve a
// default tenant before calling this method.
func (r *BannerRepository) FindActiveBanners(tenantID int64, position string) ([]model.HomepageBanner, error) {
	if tenantID <= 0 {
		return nil, fmt.Errorf("tenant_id is required for banner lookup")
	}

	now := time.Now()
	query := r.db.Model(&model.HomepageBanner{}).
		Where("tenant_id = ?", tenantID).
		Where("status = ?", model.BannerStatusActive).
		Where("(start_at IS NULL OR start_at <= ?)", now).
		Where("(end_at IS NULL OR end_at >= ?)", now)

	if position != "" {
		query = query.Where("position = ?", position)
	}

	var banners []model.HomepageBanner
	err := query.Order("sort_order ASC, id ASC").Find(&banners).Error
	if err != nil {
		return nil, fmt.Errorf("find active banners: %w", err)
	}
	return banners, nil
}

// UpdateStatus updates the status of a banner with tenant isolation.
func (r *BannerRepository) UpdateStatus(tenantID, id int64, status string) error {
	return r.db.Model(&model.HomepageBanner{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Update("status", status).Error
}
