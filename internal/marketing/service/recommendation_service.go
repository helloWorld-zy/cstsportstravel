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

// RecommendationService provides recommendation management operations.
type RecommendationService struct {
	db     *gorm.DB
	logger *zap.Logger
}

// NewRecommendationService creates a new RecommendationService.
func NewRecommendationService(db *gorm.DB, logger *zap.Logger) *RecommendationService {
	return &RecommendationService{db: db, logger: logger}
}

// Create creates a new recommendation with tenant isolation.
func (s *RecommendationService) Create(ctx context.Context, rec *domain.Recommendation) error {
	if err := domain.ValidateRecommendationType(rec.Type); err != nil {
		return err
	}
	if rec.Status == "" {
		rec.Status = "active"
	}
	if rec.MaxItems <= 0 {
		rec.MaxItems = 6
	}
	if err := s.db.WithContext(ctx).Create(rec).Error; err != nil {
		s.logger.Error("failed to create recommendation", zap.Error(err))
		return fmt.Errorf("failed to create recommendation: %w", err)
	}
	return nil
}

// GetByID returns a recommendation by ID with tenant isolation.
func (s *RecommendationService) GetByID(ctx context.Context, tenantID, id int64) (*domain.Recommendation, error) {
	var rec domain.Recommendation
	err := s.db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		First(&rec).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrRecommendationNotFound
		}
		return nil, fmt.Errorf("failed to get recommendation: %w", err)
	}
	return &rec, nil
}

// Update updates a recommendation with tenant isolation using a conditional UPDATE.
func (s *RecommendationService) Update(ctx context.Context, tenantID int64, rec *domain.Recommendation) error {
	if err := domain.ValidateRecommendationType(rec.Type); err != nil {
		return err
	}
	rec.UpdatedAt = time.Now()
	result := s.db.WithContext(ctx).Model(&domain.Recommendation{}).
		Where("tenant_id = ? AND id = ?", tenantID, rec.ID).
		Updates(map[string]interface{}{
			"type":       rec.Type,
			"name":       rec.Name,
			"target_ids": rec.TargetIDs,
			"max_items":  rec.MaxItems,
			"sort_order": rec.SortOrder,
			"status":     rec.Status,
			"updated_at": rec.UpdatedAt,
		})
	if result.Error != nil {
		s.logger.Error("failed to update recommendation", zap.Error(result.Error))
		return fmt.Errorf("failed to update recommendation: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return domain.ErrRecommendationNotFound
	}
	return nil
}

// Delete deletes a recommendation by ID with tenant isolation.
func (s *RecommendationService) Delete(ctx context.Context, tenantID, id int64) error {
	result := s.db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Delete(&domain.Recommendation{})
	if result.Error != nil {
		s.logger.Error("failed to delete recommendation", zap.Error(result.Error))
		return fmt.Errorf("failed to delete recommendation: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return domain.ErrRecommendationNotFound
	}
	return nil
}

// List returns recommendations with filtering and pagination.
func (s *RecommendationService) List(ctx context.Context, tenantID int64, req domain.RecommendationListRequest) ([]domain.Recommendation, int64, error) {
	var recs []domain.Recommendation
	var total int64

	query := s.db.WithContext(ctx).Model(&domain.Recommendation{}).Where("tenant_id = ?", tenantID)

	if req.Type != "" {
		query = query.Where("type = ?", req.Type)
	}
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count recommendations: %w", err)
	}

	if err := query.Order("sort_order ASC, id DESC").
		Offset((req.Page - 1) * req.PageSize).
		Limit(req.PageSize).
		Find(&recs).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list recommendations: %w", err)
	}

	return recs, total, nil
}

// GetActiveRecommendations returns active recommendations for C-side.
func (s *RecommendationService) GetActiveRecommendations(ctx context.Context, tenantID int64, recType string, limit int) ([]domain.Recommendation, error) {
	if limit <= 0 {
		limit = 8
	}

	var recs []domain.Recommendation
	query := s.db.WithContext(ctx).
		Where("tenant_id = ? AND status = ?", tenantID, "active")

	if recType != "" {
		query = query.Where("type = ?", recType)
	}

	err := query.Order("sort_order ASC").
		Limit(limit).
		Find(&recs).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get active recommendations: %w", err)
	}
	return recs, nil
}
