package service

import (
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/tenant/model"
	"github.com/travel-booking/server/internal/tenant/repository"
)

// TenantLifecycleService provides tenant lifecycle management.
// Handles creation, initialization, status transitions, appeal periods, and freeze periods.
type TenantLifecycleService struct {
	db          *gorm.DB
	tenantRepo  *repository.TenantRepository
	quotaRepo   *repository.TenantQuotaRepository
	auditSvc    *AuditLogService
	initSvc     *TenantInitService
	logger      *zap.Logger
}

// NewTenantLifecycleService creates a new TenantLifecycleService.
func NewTenantLifecycleService(
	db *gorm.DB,
	tenantRepo *repository.TenantRepository,
	quotaRepo *repository.TenantQuotaRepository,
	auditSvc *AuditLogService,
	initSvc *TenantInitService,
	logger *zap.Logger,
) *TenantLifecycleService {
	return &TenantLifecycleService{
		db:         db,
		tenantRepo: tenantRepo,
		quotaRepo:  quotaRepo,
		auditSvc:   auditSvc,
		initSvc:    initSvc,
		logger:     logger,
	}
}

// CreateTenantRequest holds the request body for creating a tenant.
type CreateTenantRequest struct {
	Name           string  `json:"name" binding:"required,max=100"`
	Code           string  `json:"code" binding:"required,max=50"`
	Industry       *string `json:"industry" binding:"omitempty,max=50"`
	ContactName    string  `json:"contact_name" binding:"required,max=50"`
	ContactPhone   string  `json:"contact_phone" binding:"required,max=20"`
	ContactEmail   *string `json:"contact_email" binding:"omitempty,max=100,email"`
	PlanType       string  `json:"plan_type" binding:"required,oneof=basic standard enterprise"`
	Domain         *string `json:"domain" binding:"omitempty,max=200"`
	EffectiveFrom  string  `json:"effective_from" binding:"required"`
	EffectiveUntil *string `json:"effective_until"`
}

// StatusChangeRequest holds the request body for changing tenant status.
type StatusChangeRequest struct {
	Action string `json:"action" binding:"required,oneof=activate suspend cancel"`
	Reason string `json:"reason" binding:"required"`
}

// Create creates a new tenant and triggers async initialization.
func (s *TenantLifecycleService) Create(req CreateTenantRequest, operatorID int64) (*model.Tenant, error) {
	// Check code uniqueness
	if existing, _ := s.tenantRepo.FindByCode(req.Code); existing != nil {
		return nil, fmt.Errorf("tenant code %s already exists", req.Code)
	}

	// Check domain uniqueness if provided
	if req.Domain != nil && *req.Domain != "" {
		if existing, _ := s.tenantRepo.FindByDomain(*req.Domain); existing != nil {
			return nil, fmt.Errorf("domain %s already in use", *req.Domain)
		}
	}

	// Parse dates
	effectiveFrom, err := time.Parse("2006-01-02", req.EffectiveFrom)
	if err != nil {
		return nil, fmt.Errorf("invalid effective_from date: %w", err)
	}

	var effectiveUntil *time.Time
	if req.EffectiveUntil != nil {
		t, err := time.Parse("2006-01-02", *req.EffectiveUntil)
		if err != nil {
			return nil, fmt.Errorf("invalid effective_until date: %w", err)
		}
		effectiveUntil = &t
	}

	tenant := &model.Tenant{
		Name:           req.Name,
		Code:           req.Code,
		Industry:       req.Industry,
		ContactName:    req.ContactName,
		ContactPhone:   req.ContactPhone,
		ContactEmail:   req.ContactEmail,
		PlanType:       req.PlanType,
		Domain:         req.Domain,
		EffectiveFrom:  effectiveFrom,
		EffectiveUntil: effectiveUntil,
		Status:         model.TenantStatusInitializing,
		DBMode:         model.TenantDBModeShared,
	}

	if err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.tenantRepo.CreateWithTx(tx, tenant); err != nil {
			return fmt.Errorf("create tenant: %w", err)
		}
		// Create default quotas
		if err := s.quotaRepo.CreateDefaultQuotasWithTx(tx, tenant.ID, tenant.PlanType); err != nil {
			s.logger.Error("failed to create default quotas", zap.Int64("tenant_id", tenant.ID), zap.Error(err))
		}
		// Audit log as part of the transaction
		if err := s.auditSvc.LogWithTx(tx, tenant.ID, model.AuditActionCreate, "tenant", &tenant.ID, nil, tenant, operatorID, nil, nil); err != nil {
			return fmt.Errorf("audit log: %w", err)
		}
		return nil
	}); err != nil {
		return nil, err
	}

	// Trigger async initialization (5-minute SLA). Recover from panics to avoid
	// leaking goroutines, and mark the tenant as failed on any error.
	go func() {
		defer func() {
			if r := recover(); r != nil {
				s.logger.Error("tenant initialization panic recovered",
					zap.Int64("tenant_id", tenant.ID),
					zap.Any("panic", r),
				)
				if err := s.tenantRepo.UpdateStatus(tenant.ID, model.TenantStatusFailed); err != nil {
					s.logger.Error("failed to set tenant status after panic", zap.Int64("tenant_id", tenant.ID), zap.Error(err))
				}
			}
		}()

		if err := s.initSvc.Initialize(tenant); err != nil {
			s.logger.Error("tenant initialization failed", zap.Int64("tenant_id", tenant.ID), zap.Error(err))
			if updateErr := s.tenantRepo.UpdateStatus(tenant.ID, model.TenantStatusFailed); updateErr != nil {
				s.logger.Error("failed to set tenant status to failed", zap.Int64("tenant_id", tenant.ID), zap.Error(updateErr))
			}
		}
	}()

	return tenant, nil
}

// ChangeStatus changes the status of a tenant with validation and appeal period logic.
func (s *TenantLifecycleService) ChangeStatus(tenantID int64, req StatusChangeRequest, operatorID int64) error {
	tenant, err := s.tenantRepo.FindByID(tenantID)
	if err != nil {
		return fmt.Errorf("tenant not found: %w", err)
	}

	var targetStatus string
	switch req.Action {
	case "activate":
		targetStatus = model.TenantStatusActive
	case "suspend":
		targetStatus = model.TenantStatusSuspended
	case "cancel":
		targetStatus = model.TenantStatusCancelled
	default:
		return fmt.Errorf("invalid action: %s", req.Action)
	}

	// Validate transition
	if !model.IsValidStatusTransition(tenant.Status, targetStatus) {
		return fmt.Errorf("invalid status transition: %s → %s", tenant.Status, targetStatus)
	}

	// Check appeal period requirement
	if model.RequiresAppealPeriod(tenant.Status, targetStatus) {
		s.logger.Info("status change requires appeal period",
			zap.Int64("tenant_id", tenantID),
			zap.String("from", tenant.Status),
			zap.String("to", targetStatus),
		)
		// In production, this would schedule a delayed task
		// For now, we log the appeal period requirement
	}

	beforeState := tenant.Status

	// Apply status change
	if targetStatus == model.TenantStatusCancelled {
		now := time.Now()
		freezeUntil := now.Add(model.FreezeDuration)
		tenant.CancelledAt = &now
		tenant.FreezeUntil = &freezeUntil
	}
	tenant.Status = targetStatus

	reason := req.Reason
	if err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.tenantRepo.UpdateWithTx(tx, tenant); err != nil {
			return fmt.Errorf("update tenant status: %w", err)
		}
		// Audit log as part of the transaction
		if err := s.auditSvc.LogWithTx(tx, tenantID, model.AuditActionStatusChange, "tenant", &tenant.ID,
			beforeState, targetStatus, operatorID, nil, &reason); err != nil {
			return fmt.Errorf("audit log: %w", err)
		}
		return nil
	}); err != nil {
		return err
	}

	return nil
}

// GetByID returns a tenant by ID.
func (s *TenantLifecycleService) GetByID(id int64) (*model.Tenant, error) {
	return s.tenantRepo.FindByID(id)
}

// RetryInit re-runs initialization for a tenant that previously failed.
// It fetches the latest tenant state and delegates to the init service retry.
func (s *TenantLifecycleService) RetryInit(tenantID int64) (*model.Tenant, error) {
	tenant, err := s.tenantRepo.FindByID(tenantID)
	if err != nil {
		return nil, fmt.Errorf("tenant not found: %w", err)
	}
	if err := s.initSvc.Retry(tenant); err != nil {
		return nil, fmt.Errorf("retry tenant initialization: %w", err)
	}
	// Refresh state after retry.
	return s.tenantRepo.FindByID(tenantID)
}

// List returns a paginated list of tenants.
func (s *TenantLifecycleService) List(filter repository.TenantFilter) ([]model.Tenant, int64, error) {
	return s.tenantRepo.List(filter)
}

// Update updates tenant basic information.
func (s *TenantLifecycleService) Update(tenantID int64, updates map[string]interface{}, operatorID int64) error {
	tenant, err := s.tenantRepo.FindByID(tenantID)
	if err != nil {
		return fmt.Errorf("tenant not found: %w", err)
	}

	beforeState := map[string]interface{}{
		"name": tenant.Name, "industry": tenant.Industry,
		"contact_name": tenant.ContactName, "contact_phone": tenant.ContactPhone,
	}

	if v, ok := updates["name"].(string); ok {
		tenant.Name = v
	}
	if v, ok := updates["industry"].(string); ok {
		tenant.Industry = &v
	}
	if v, ok := updates["contact_name"].(string); ok {
		tenant.ContactName = v
	}
	if v, ok := updates["contact_phone"].(string); ok {
		tenant.ContactPhone = v
	}
	if v, ok := updates["contact_email"].(string); ok {
		tenant.ContactEmail = &v
	}

	if err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.tenantRepo.UpdateWithTx(tx, tenant); err != nil {
			return fmt.Errorf("update tenant: %w", err)
		}
		if err := s.auditSvc.LogWithTx(tx, tenantID, model.AuditActionUpdate, "tenant", &tenant.ID, beforeState, tenant, operatorID, nil, nil); err != nil {
			return fmt.Errorf("audit log: %w", err)
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

// Renew extends the tenant's effective period and optionally changes plan.
func (s *TenantLifecycleService) Renew(tenantID int64, effectiveUntil string, planType *string, operatorID int64) error {
	tenant, err := s.tenantRepo.FindByID(tenantID)
	if err != nil {
		return fmt.Errorf("tenant not found: %w", err)
	}

	until, err := time.Parse("2006-01-02", effectiveUntil)
	if err != nil {
		return fmt.Errorf("invalid effective_until date: %w", err)
	}

	beforeState := map[string]interface{}{
		"effective_until": tenant.EffectiveUntil, "plan_type": tenant.PlanType,
	}

	tenant.EffectiveUntil = &until
	if planType != nil && *planType != "" {
		tenant.PlanType = *planType
	}
	// Reactivate if expired
	if tenant.Status == model.TenantStatusExpired {
		tenant.Status = model.TenantStatusActive
	}

	if err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.tenantRepo.UpdateWithTx(tx, tenant); err != nil {
			return fmt.Errorf("renew tenant: %w", err)
		}
		if err := s.auditSvc.LogWithTx(tx, tenantID, model.AuditActionUpdate, "tenant", &tenant.ID, beforeState, tenant, operatorID, nil, nil); err != nil {
			return fmt.Errorf("audit log: %w", err)
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}
