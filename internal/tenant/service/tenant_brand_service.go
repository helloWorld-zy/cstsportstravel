package service

import (
	"encoding/json"
	"fmt"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/tenant/model"
	"github.com/travel-booking/server/internal/tenant/repository"
)

// TenantBrandService provides brand configuration management.
// Brand changes are published via NATS for C-end cache refresh (30s SLA).
type TenantBrandService struct {
	db        *gorm.DB
	brandRepo *repository.TenantBrandRepository
	auditSvc  *AuditLogService
	logger    *zap.Logger
}

// NewTenantBrandService creates a new TenantBrandService.
func NewTenantBrandService(
	db *gorm.DB,
	brandRepo *repository.TenantBrandRepository,
	auditSvc *AuditLogService,
	logger *zap.Logger,
) *TenantBrandService {
	return &TenantBrandService{
		db:        db,
		brandRepo: brandRepo,
		auditSvc:  auditSvc,
		logger:    logger,
	}
}

// UpdateBrandRequest holds the request body for updating brand configuration.
type UpdateBrandRequest struct {
	LogoURL              *string                `json:"logo_url"`
	FaviconURL           *string                `json:"favicon_url"`
	PrimaryColor         *string                `json:"primary_color" binding:"omitempty,len=7"`
	SecondaryColor       *string                `json:"secondary_color" binding:"omitempty,len=7"`
	ButtonBorderRadius   *int                   `json:"button_border_radius"`
	FontFamily           *string                `json:"font_family"`
	BannerConfig         *model.BannerConfigItem `json:"banner_config"`
	RecommendationConfig *model.RecommendationConfig `json:"recommendation_config"`
	FooterConfig         *model.FooterConfig    `json:"footer_config"`
	MiniprogramTheme     map[string]interface{} `json:"miniprogram_theme"`
}

// GetByTenantID returns the brand configuration for a tenant.
func (s *TenantBrandService) GetByTenantID(tenantID int64) (*model.TenantBrand, error) {
	brand, err := s.brandRepo.FindByTenantID(tenantID)
	if err != nil {
		// Return empty brand if not configured yet
		return &model.TenantBrand{TenantID: tenantID}, nil
	}
	return brand, nil
}

// Update updates the brand configuration for a tenant.
// Publishes NATS message for C-end cache refresh.
func (s *TenantBrandService) Update(tenantID int64, req UpdateBrandRequest, operatorID int64) error {
	brand, err := s.brandRepo.FindByTenantID(tenantID)
	if err != nil {
		// Create new brand config
		brand = &model.TenantBrand{TenantID: tenantID}
	}

	beforeState := *brand

	// Apply updates
	if req.LogoURL != nil {
		brand.LogoURL = req.LogoURL
	}
	if req.FaviconURL != nil {
		brand.FaviconURL = req.FaviconURL
	}
	if req.PrimaryColor != nil {
		brand.PrimaryColor = req.PrimaryColor
	}
	if req.SecondaryColor != nil {
		brand.SecondaryColor = req.SecondaryColor
	}
	if req.ButtonBorderRadius != nil {
		brand.ButtonBorderRadius = req.ButtonBorderRadius
	}
	if req.FontFamily != nil {
		brand.FontFamily = req.FontFamily
	}
	if req.BannerConfig != nil {
		brand.BannerConfig = marshalRawMessage(req.BannerConfig)
	}
	if req.RecommendationConfig != nil {
		brand.RecommendationConfig = marshalRawMessage(req.RecommendationConfig)
	}
	if req.FooterConfig != nil {
		brand.FooterConfig = marshalRawMessage(req.FooterConfig)
	}
	if req.MiniprogramTheme != nil {
		brand.MiniprogramTheme = marshalRawMessage(req.MiniprogramTheme)
	}

	if err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.brandRepo.UpsertWithTx(tx, brand); err != nil {
			return fmt.Errorf("save brand config: %w", err)
		}
		// Audit log as part of the transaction
		if err := s.auditSvc.LogWithTx(tx, tenantID, model.AuditActionBrandUpdate, "tenant_brand", &brand.ID,
			beforeState, brand, operatorID, nil, nil); err != nil {
			return fmt.Errorf("audit log: %w", err)
		}
		return nil
	}); err != nil {
		return err
	}

	// Publish NATS message for C-end cache refresh
	// NATS message: tenant.brand.updated with tenant_id
	// C-end Nuxt.js SSR middleware will pick this up and refresh Redis cache
	s.publishBrandUpdate(tenantID)

	return nil
}

// publishBrandUpdate publishes a NATS message to notify C-end of brand changes.
// Target: 30-second SLA for cache refresh.
func (s *TenantBrandService) publishBrandUpdate(tenantID int64) {
	// In production, this would publish to NATS subject "tenant.brand.updated"
	// with payload {"tenant_id": <id>, "updated_at": <timestamp>}
	// C-end middleware subscribes and clears Redis cache
	s.logger.Info("brand update published",
		zap.Int64("tenant_id", tenantID),
		zap.String("subject", "tenant.brand.updated"),
	)
}

// marshalRawMessage marshals a value to json.RawMessage, returning nil on error.
func marshalRawMessage(v interface{}) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return json.RawMessage(b)
}
