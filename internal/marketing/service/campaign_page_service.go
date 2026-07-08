// Package service implements business logic for the Marketing domain.
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/marketing/domain"
)

// CampaignPageService provides campaign page management operations.
type CampaignPageService struct {
	db       *gorm.DB
	asynqCli *asynq.Client
	logger   *zap.Logger
	baseURL  string // Base URL for generating H5 links
}

// NewCampaignPageService creates a new CampaignPageService.
func NewCampaignPageService(db *gorm.DB, asynqCli *asynq.Client, logger *zap.Logger, baseURL string) *CampaignPageService {
	return &CampaignPageService{
		db:       db,
		asynqCli: asynqCli,
		logger:   logger,
		baseURL:  baseURL,
	}
}

// Create creates a new campaign page with tenant isolation.
func (s *CampaignPageService) Create(ctx context.Context, page *domain.CampaignPage) error {
	// Validate all components
	for i := range page.Components {
		if err := page.Components[i].Validate(); err != nil {
			return fmt.Errorf("invalid component at index %d: %w", i, err)
		}
	}

	if page.Status == "" {
		page.Status = domain.CampaignPageStatusDraft
	}

	if err := s.db.WithContext(ctx).Create(page).Error; err != nil {
		s.logger.Error("failed to create campaign page", zap.Error(err))
		return fmt.Errorf("failed to create campaign page: %w", err)
	}
	return nil
}

// GetByID returns a campaign page by ID with tenant isolation.
func (s *CampaignPageService) GetByID(ctx context.Context, tenantID, id int64) (*domain.CampaignPage, error) {
	var page domain.CampaignPage
	err := s.db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		First(&page).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrCampaignPageNotFound
		}
		return nil, fmt.Errorf("failed to get campaign page: %w", err)
	}
	return &page, nil
}

// GetBySlug returns a published campaign page by slug.
// Used by C-side public API.
func (s *CampaignPageService) GetBySlug(ctx context.Context, tenantID int64, slug string) (*domain.CampaignPage, error) {
	var page domain.CampaignPage
	err := s.db.WithContext(ctx).
		Where("tenant_id = ? AND slug = ? AND status = ?", tenantID, slug, domain.CampaignPageStatusPublished).
		First(&page).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrCampaignPageNotFound
		}
		return nil, fmt.Errorf("failed to get campaign page by slug: %w", err)
	}

	// Check if page is still online (not past offline time)
	if !page.IsOnline() {
		return nil, domain.ErrCampaignPageNotFound
	}

	return &page, nil
}

// Update updates a campaign page. Only draft pages can be updated.
func (s *CampaignPageService) Update(ctx context.Context, page *domain.CampaignPage) error {
	existing, err := s.GetByID(ctx, page.TenantID, page.ID)
	if err != nil {
		return err
	}
	if existing.Status != domain.CampaignPageStatusDraft {
		return domain.ErrCampaignPageNotDraft
	}

	// Validate all components
	for i := range page.Components {
		if err := page.Components[i].Validate(); err != nil {
			return fmt.Errorf("invalid component at index %d: %w", i, err)
		}
	}

	page.UpdatedAt = time.Now()
	if err := s.db.WithContext(ctx).Save(page).Error; err != nil {
		s.logger.Error("failed to update campaign page", zap.Error(err))
		return fmt.Errorf("failed to update campaign page: %w", err)
	}
	return nil
}

// List returns campaign pages with filtering and pagination.
func (s *CampaignPageService) List(ctx context.Context, tenantID int64, req domain.CampaignPageListRequest) ([]domain.CampaignPage, int64, error) {
	var pages []domain.CampaignPage
	var total int64

	query := s.db.WithContext(ctx).Model(&domain.CampaignPage{}).Where("tenant_id = ?", tenantID)

	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count campaign pages: %w", err)
	}

	if err := query.Order("id DESC").
		Offset((req.Page - 1) * req.PageSize).
		Limit(req.PageSize).
		Find(&pages).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list campaign pages: %w", err)
	}

	return pages, total, nil
}

// Publish publishes a campaign page, either immediately or at a scheduled time.
// After publishing, generates H5 link and QR code.
func (s *CampaignPageService) Publish(ctx context.Context, tenantID, id int64, req domain.PublishRequest) (*domain.CampaignPage, error) {
	page, err := s.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if !page.IsPublishable() {
		if len(page.Components) == 0 {
			return nil, domain.ErrNoComponents
		}
		return nil, domain.ErrCampaignPageNotDraft
	}

	if req.PublishAt == nil {
		// Publish immediately
		return s.doPublish(ctx, page)
	}

	// Schedule publish via Asynq
	page.PublishAt = req.PublishAt
	page.UpdatedAt = time.Now()
	if err := s.db.WithContext(ctx).Save(page).Error; err != nil {
		return nil, fmt.Errorf("failed to schedule publish: %w", err)
	}

	// Enqueue Asynq delayed task
	taskPayload := map[string]interface{}{
		"campaign_page_id": page.ID,
		"tenant_id":        tenantID,
	}
	taskJSON, _ := json.Marshal(taskPayload)
	task := asynq.NewTask("campaign:publish", taskJSON)
	info, err := s.asynqCli.Enqueue(task, asynq.ProcessAt(*req.PublishAt))
	if err != nil {
		s.logger.Error("failed to enqueue publish task", zap.Error(err))
		return nil, fmt.Errorf("failed to schedule publish task: %w", err)
	}
	s.logger.Info("scheduled campaign page publish",
		zap.Int64("page_id", page.ID),
		zap.Time("publish_at", *req.PublishAt),
		zap.String("task_id", info.ID),
	)

	return page, nil
}

// doPublish performs the actual publish operation.
func (s *CampaignPageService) doPublish(ctx context.Context, page *domain.CampaignPage) (*domain.CampaignPage, error) {
	now := time.Now()
	page.Status = domain.CampaignPageStatusPublished
	page.PublishedAt = &now
	page.H5URL = fmt.Sprintf("%s/campaign/%s", s.baseURL, page.Slug)
	page.QRCodeURL = fmt.Sprintf("%s/api/v1/marketing/campaign-pages/%d/qr", s.baseURL, page.ID)
	page.UpdatedAt = now

	if err := s.db.WithContext(ctx).Save(page).Error; err != nil {
		s.logger.Error("failed to publish campaign page", zap.Error(err))
		return nil, fmt.Errorf("failed to publish campaign page: %w", err)
	}

	// Schedule offline task if offline_at is set
	if page.OfflineAt != nil && s.asynqCli != nil {
		taskPayload := map[string]interface{}{
			"campaign_page_id": page.ID,
			"tenant_id":        page.TenantID,
		}
		taskJSON, _ := json.Marshal(taskPayload)
		task := asynq.NewTask("campaign:offline", taskJSON)
		_, err := s.asynqCli.Enqueue(task, asynq.ProcessAt(*page.OfflineAt))
		if err != nil {
			s.logger.Error("failed to enqueue offline task", zap.Error(err))
			// Don't fail the publish for this
		}
	}

	s.logger.Info("campaign page published",
		zap.Int64("page_id", page.ID),
		zap.String("h5_url", page.H5URL),
	)
	return page, nil
}

// Offline takes a campaign page offline.
func (s *CampaignPageService) Offline(ctx context.Context, tenantID, id int64) (*domain.CampaignPage, error) {
	page, err := s.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if page.Status != domain.CampaignPageStatusPublished {
		return nil, domain.ErrCampaignPageNotPublished
	}

	page.Status = domain.CampaignPageStatusOffline
	page.UpdatedAt = time.Now()
	if err := s.db.WithContext(ctx).Save(page).Error; err != nil {
		s.logger.Error("failed to offline campaign page", zap.Error(err))
		return nil, fmt.Errorf("failed to offline campaign page: %w", err)
	}

	s.logger.Info("campaign page offlined", zap.Int64("page_id", page.ID))
	return page, nil
}

// PublishByTask is called by the Asynq task handler to publish a scheduled page.
func (s *CampaignPageService) PublishByTask(ctx context.Context, pageID, tenantID int64) error {
	page, err := s.GetByID(ctx, tenantID, pageID)
	if err != nil {
		return err
	}
	if page.Status != domain.CampaignPageStatusDraft {
		s.logger.Info("campaign page already processed, skipping", zap.Int64("page_id", pageID))
		return nil
	}
	_, err = s.doPublish(ctx, page)
	return err
}

// OfflineByTask is called by the Asynq task handler to offline a scheduled page.
func (s *CampaignPageService) OfflineByTask(ctx context.Context, pageID, tenantID int64) error {
	page, err := s.GetByID(ctx, tenantID, pageID)
	if err != nil {
		return err
	}
	if page.Status != domain.CampaignPageStatusPublished {
		return nil
	}
	page.Status = domain.CampaignPageStatusOffline
	page.UpdatedAt = time.Now()
	return s.db.WithContext(ctx).Save(page).Error
}
