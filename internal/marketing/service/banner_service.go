// Package service implements business logic for the Marketing domain.
package service

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/marketing/domain"
)

// BannerService provides banner management operations.
type BannerService struct {
	db     *gorm.DB
	logger *zap.Logger
}

// NewBannerService creates a new BannerService.
func NewBannerService(db *gorm.DB, logger *zap.Logger) *BannerService {
	return &BannerService{db: db, logger: logger}
}

// Create creates a new banner with tenant isolation.
func (s *BannerService) Create(ctx context.Context, banner *domain.Banner) error {
	if err := domain.ValidateBannerPosition(banner.Position); err != nil {
		return err
	}
	if banner.Status == "" {
		banner.Status = domain.BannerStatusActive
	}
	if err := s.db.WithContext(ctx).Create(banner).Error; err != nil {
		s.logger.Error("failed to create banner", zap.Error(err))
		return fmt.Errorf("failed to create banner: %w", err)
	}
	return nil
}

// GetByID returns a banner by ID with tenant isolation.
func (s *BannerService) GetByID(ctx context.Context, tenantID, id int64) (*domain.Banner, error) {
	var banner domain.Banner
	err := s.db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		First(&banner).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrBannerNotFound
		}
		return nil, fmt.Errorf("failed to get banner: %w", err)
	}
	return &banner, nil
}

// Update updates a banner with tenant isolation using a conditional UPDATE.
func (s *BannerService) Update(ctx context.Context, tenantID int64, banner *domain.Banner) error {
	if err := domain.ValidateBannerPosition(banner.Position); err != nil {
		return err
	}
	banner.UpdatedAt = time.Now()
	result := s.db.WithContext(ctx).Model(&domain.Banner{}).
		Where("tenant_id = ? AND id = ?", tenantID, banner.ID).
		Updates(map[string]interface{}{
			"position":    banner.Position,
			"title":       banner.Title,
			"image_url":   banner.ImageURL,
			"link_url":    banner.LinkURL,
			"start_time":  banner.StartTime,
			"end_time":    banner.EndTime,
			"sort_order":  banner.SortOrder,
			"status":      banner.Status,
			"updated_at":  banner.UpdatedAt,
		})
	if result.Error != nil {
		s.logger.Error("failed to update banner", zap.Error(result.Error))
		return fmt.Errorf("failed to update banner: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return domain.ErrBannerNotFound
	}
	return nil
}

// Delete deletes a banner by ID with tenant isolation.
func (s *BannerService) Delete(ctx context.Context, tenantID, id int64) error {
	result := s.db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Delete(&domain.Banner{})
	if result.Error != nil {
		s.logger.Error("failed to delete banner", zap.Error(result.Error))
		return fmt.Errorf("failed to delete banner: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return domain.ErrBannerNotFound
	}
	return nil
}

// List returns banners with filtering and pagination.
func (s *BannerService) List(ctx context.Context, req domain.BannerListRequest) ([]domain.Banner, int64, error) {
	var banners []domain.Banner
	var total int64

	query := s.db.WithContext(ctx).Model(&domain.Banner{})

	if req.Position != "" {
		query = query.Where("position = ?", req.Position)
	}
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count banners: %w", err)
	}

	if err := query.Order("sort_order ASC, id DESC").
		Offset((req.Page - 1) * req.PageSize).
		Limit(req.PageSize).
		Find(&banners).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list banners: %w", err)
	}

	return banners, total, nil
}

// UpdateSortOrder batch-updates banner sort orders.
func (s *BannerService) UpdateSortOrder(ctx context.Context, tenantID int64, items []domain.BannerSortItem) error {
	if len(items) == 0 {
		return domain.ErrInvalidSortItems
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, item := range items {
			result := tx.Model(&domain.Banner{}).
				Where("tenant_id = ? AND id = ?", tenantID, item.ID).
				Update("sort_order", item.SortOrder)
			if result.Error != nil {
				return fmt.Errorf("failed to update sort order for banner %d: %w", item.ID, result.Error)
			}
			if result.RowsAffected == 0 {
				return fmt.Errorf("%w: banner %d", domain.ErrBannerNotFound, item.ID)
			}
		}
		return nil
	})
}

// GetActiveBanners returns active banners for a given position at the current time.
// Used by C-side public API.
func (s *BannerService) GetActiveBanners(ctx context.Context, tenantID int64, position string) ([]domain.Banner, error) {
	if err := domain.ValidateBannerPosition(position); err != nil {
		return nil, err
	}

	now := time.Now()
	var banners []domain.Banner
	err := s.db.WithContext(ctx).
		Where("tenant_id = ? AND position = ? AND status = ?", tenantID, position, domain.BannerStatusActive).
		Where("(start_time IS NULL OR start_time <= ?)", now).
		Where("(end_time IS NULL OR end_time >= ?)", now).
		Order("sort_order ASC").
		Find(&banners).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get active banners: %w", err)
	}
	return banners, nil
}
