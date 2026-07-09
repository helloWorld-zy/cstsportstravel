package service

import (
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/shared/encryption"
	"github.com/travel-booking/server/internal/tenant/model"
	"github.com/travel-booking/server/internal/tenant/repository"
)

// TenantPaymentConfigService provides payment channel configuration management.
// API keys are encrypted using AES-256-GCM before storage.
// Configuration changes require platform admin review.
type TenantPaymentConfigService struct {
	db          *gorm.DB
	paymentRepo *repository.TenantPaymentConfigRepository
	auditSvc    *AuditLogService
	encryptor   *encryption.Encryptor
	logger      *zap.Logger
}

// NewTenantPaymentConfigService creates a new TenantPaymentConfigService.
func NewTenantPaymentConfigService(
	db *gorm.DB,
	paymentRepo *repository.TenantPaymentConfigRepository,
	auditSvc *AuditLogService,
	encryptor *encryption.Encryptor,
	logger *zap.Logger,
) *TenantPaymentConfigService {
	return &TenantPaymentConfigService{
		db:          db,
		paymentRepo: paymentRepo,
		auditSvc:    auditSvc,
		encryptor:   encryptor,
		logger:      logger,
	}
}

// UpdatePaymentConfigRequest holds the request body for updating payment config.
type UpdatePaymentConfigRequest struct {
	IsEnabled         *bool   `json:"is_enabled"`
	MerchantID        *string `json:"merchant_id"`
	APIKey            *string `json:"api_key"` // plaintext, will be encrypted
	AppID             *string `json:"app_id"`
	SettlementAccount *string `json:"settlement_account"`
}

// ReviewRequest holds the request body for reviewing a payment config change.
type ReviewRequest struct {
	Action  string `json:"action" binding:"required,oneof=approve reject"`
	Comment string `json:"comment"`
}

// PaymentConfigResponse is the API response with masked sensitive fields.
type PaymentConfigResponse struct {
	ID                int64   `json:"id"`
	TenantID          int64   `json:"tenant_id"`
	Channel           string  `json:"channel"`
	IsEnabled         bool    `json:"is_enabled"`
	MerchantID        *string `json:"merchant_id,omitempty"`
	APIKeyMasked      *string `json:"api_key_masked,omitempty"` // masked: sk-1234****5678
	AppID             *string `json:"app_id,omitempty"`
	SettlementAccount *string `json:"settlement_account,omitempty"`
	ReviewStatus      string  `json:"review_status"`
	ReviewedBy        *int64  `json:"reviewed_by,omitempty"`
	ReviewedAt        *string `json:"reviewed_at,omitempty"`
	CreatedAt         string  `json:"created_at"`
	UpdatedAt         string  `json:"updated_at"`
}

// GetByTenant returns all payment configs for a tenant with masked API keys.
func (s *TenantPaymentConfigService) GetByTenant(tenantID int64) ([]PaymentConfigResponse, error) {
	configs, err := s.paymentRepo.ListByTenant(tenantID)
	if err != nil {
		return nil, err
	}

	results := make([]PaymentConfigResponse, len(configs))
	for i, c := range configs {
		results[i] = s.toResponse(&c)
	}
	return results, nil
}

// GetByTenantAndChannel returns a specific payment config with masked API key.
func (s *TenantPaymentConfigService) GetByTenantAndChannel(tenantID int64, channel string) (*PaymentConfigResponse, error) {
	config, err := s.paymentRepo.FindByTenantAndChannel(tenantID, channel)
	if err != nil {
		return nil, err
	}
	resp := s.toResponse(config)
	return &resp, nil
}

// Update creates or updates a payment config for a tenant and channel.
// API key is encrypted before storage. Sets review_status to pending.
func (s *TenantPaymentConfigService) Update(tenantID int64, channel string, req UpdatePaymentConfigRequest, operatorID int64) error {
	// Validate channel
	if !isValidChannel(channel) {
		return fmt.Errorf("invalid payment channel: %s", channel)
	}

	config, err := s.paymentRepo.FindByTenantAndChannel(tenantID, channel)
	if err != nil {
		config = &model.TenantPaymentConfig{
			TenantID:  tenantID,
			Channel:   channel,
			ReviewStatus: model.ReviewStatusPending,
		}
	}

	beforeState := *config

	if req.IsEnabled != nil {
		config.IsEnabled = *req.IsEnabled
	}
	if req.MerchantID != nil {
		config.MerchantID = req.MerchantID
	}
	if req.APIKey != nil && *req.APIKey != "" {
		// Encrypt API key with AES-256-GCM
		encrypted, err := s.encryptor.Encrypt(*req.APIKey)
		if err != nil {
			return fmt.Errorf("encrypt api_key: %w", err)
		}
		config.APIKeyEncrypted = &encrypted
	}
	if req.AppID != nil {
		config.AppID = req.AppID
	}
	if req.SettlementAccount != nil {
		config.SettlementAccount = req.SettlementAccount
	}

	// Require review for changes
	config.ReviewStatus = model.ReviewStatusPending
	config.ReviewedBy = nil
	config.ReviewedAt = nil

	if err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.paymentRepo.UpsertWithTx(tx, config); err != nil {
			return fmt.Errorf("save payment config: %w", err)
		}
		// Audit log as part of the transaction
		if err := s.auditSvc.LogWithTx(tx, tenantID, model.AuditActionPaymentUpdate, "tenant_payment_config", &config.ID,
			beforeState, config, operatorID, nil, nil); err != nil {
			return fmt.Errorf("audit log: %w", err)
		}
		return nil
	}); err != nil {
		return err
	}

	return nil
}

// Review processes a review action (approve/reject) on a payment config.
func (s *TenantPaymentConfigService) Review(tenantID int64, channel string, req ReviewRequest, reviewerID int64) error {
	config, err := s.paymentRepo.FindByTenantAndChannel(tenantID, channel)
	if err != nil {
		return fmt.Errorf("payment config not found: %w", err)
	}

	beforeStatus := config.ReviewStatus

	config.ReviewStatus = req.Action
	config.ReviewedBy = &reviewerID
	now := time.Now()
	config.ReviewedAt = &now

	// If approved, enable the channel
	if req.Action == "approve" {
		config.IsEnabled = true
	}

	reason := req.Comment
	if err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.paymentRepo.UpdateWithTx(tx, config); err != nil {
			return fmt.Errorf("update payment config: %w", err)
		}
		// Audit log as part of the transaction
		if err := s.auditSvc.LogWithTx(tx, tenantID, model.AuditActionReview, "tenant_payment_config", &config.ID,
			beforeStatus, req.Action, reviewerID, nil, &reason); err != nil {
			return fmt.Errorf("audit log: %w", err)
		}
		return nil
	}); err != nil {
		return err
	}

	return nil
}

// toResponse converts a config to a response with masked API key.
func (s *TenantPaymentConfigService) toResponse(config *model.TenantPaymentConfig) PaymentConfigResponse {
	resp := PaymentConfigResponse{
		ID:                config.ID,
		TenantID:          config.TenantID,
		Channel:           config.Channel,
		IsEnabled:         config.IsEnabled,
		MerchantID:        config.MerchantID,
		AppID:             config.AppID,
		SettlementAccount: config.SettlementAccount,
		ReviewStatus:      config.ReviewStatus,
		ReviewedBy:        config.ReviewedBy,
		CreatedAt:         config.CreatedAt.Format(time.RFC3339),
		UpdatedAt:         config.UpdatedAt.Format(time.RFC3339),
	}
	if config.ReviewedAt != nil {
		t := config.ReviewedAt.Format(time.RFC3339)
		resp.ReviewedAt = &t
	}
	// Mask API key: decrypt first, then mask first 4 and last 4 characters.
	if config.APIKeyEncrypted != nil && *config.APIKeyEncrypted != "" {
		plaintext, err := s.encryptor.Decrypt(*config.APIKeyEncrypted)
		if err != nil {
			s.logger.Error("failed to decrypt API key for masking", zap.Error(err))
			masked := "*** decryption error ***"
			resp.APIKeyMasked = &masked
		} else {
			masked := maskAPIKey(plaintext)
			resp.APIKeyMasked = &masked
		}
	}
	return resp
}

// maskAPIKey masks an API key showing first 4 and last 4 characters.
func maskAPIKey(key string) string {
	if len(key) <= 8 {
		return strings.Repeat("*", len(key))
	}
	return key[:4] + strings.Repeat("*", len(key)-8) + key[len(key)-4:]
}

// isValidChannel checks if a payment channel is valid.
func isValidChannel(channel string) bool {
	for _, ch := range model.AllPaymentChannels() {
		if ch == channel {
			return true
		}
	}
	return false
}
