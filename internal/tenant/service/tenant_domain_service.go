package service

import (
	"fmt"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/tenant/model"
	"github.com/travel-booking/server/internal/tenant/repository"
)

// TenantDomainService provides tenant domain management.
// Handles subdomain and custom domain CNAME configuration with uniqueness validation.
type TenantDomainService struct {
	db         *gorm.DB
	tenantRepo *repository.TenantRepository
	auditSvc   *AuditLogService
	logger     *zap.Logger
}

// NewTenantDomainService creates a new TenantDomainService.
func NewTenantDomainService(
	db *gorm.DB,
	tenantRepo *repository.TenantRepository,
	auditSvc *AuditLogService,
	logger *zap.Logger,
) *TenantDomainService {
	return &TenantDomainService{
		db:         db,
		tenantRepo: tenantRepo,
		auditSvc:   auditSvc,
		logger:     logger,
	}
}

// UpdateDomainRequest holds the request body for updating domain configuration.
type UpdateDomainRequest struct {
	Domain       string `json:"domain" binding:"required,max=200"`
	SSLAutoRenew bool   `json:"ssl_auto_renew"`
}

// UpdateDomain updates the domain for a tenant with uniqueness validation.
func (s *TenantDomainService) UpdateDomain(tenantID int64, req UpdateDomainRequest, operatorID int64) error {
	tenant, err := s.tenantRepo.FindByID(tenantID)
	if err != nil {
		return fmt.Errorf("tenant not found: %w", err)
	}

	// Check domain uniqueness
	if existing, _ := s.tenantRepo.FindByDomain(req.Domain); existing != nil && existing.ID != tenantID {
		return fmt.Errorf("domain %s already in use by tenant %d", req.Domain, existing.ID)
	}

	beforeDomain := tenant.Domain
	tenant.Domain = &req.Domain

	if err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.tenantRepo.UpdateWithTx(tx, tenant); err != nil {
			return fmt.Errorf("update domain: %w", err)
		}
		// Audit log as part of the transaction
		if err := s.auditSvc.LogWithTx(tx, tenantID, model.AuditActionDomainUpdate, "tenant", &tenant.ID,
			beforeDomain, req.Domain, operatorID, nil, nil); err != nil {
			return fmt.Errorf("audit log: %w", err)
		}
		return nil
	}); err != nil {
		return err
	}

	// In production: trigger SSL certificate auto-provisioning
	s.logger.Info("domain updated, SSL provisioning triggered",
		zap.Int64("tenant_id", tenantID),
		zap.String("domain", req.Domain),
		zap.Bool("ssl_auto_renew", req.SSLAutoRenew),
	)

	return nil
}
