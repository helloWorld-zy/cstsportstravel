// Package service provides business logic for the Tenant domain.
package service

import (
	"encoding/json"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/tenant/model"
	"github.com/travel-booking/server/internal/tenant/repository"
)

// AuditLogService provides audit logging for tenant operations.
type AuditLogService struct {
	repo   *repository.AuditLogRepository
	logger *zap.Logger
}

// NewAuditLogService creates a new AuditLogService.
func NewAuditLogService(repo *repository.AuditLogRepository, logger *zap.Logger) *AuditLogService {
	return &AuditLogService{repo: repo, logger: logger}
}

// Log records an audit trail entry outside of a business transaction.
func (s *AuditLogService) Log(tenantID int64, actionType, resourceType string, resourceID *int64, before, after interface{}, operatorID int64, operatorName *string, reason *string) {
	entry := s.buildEntry(tenantID, actionType, resourceType, resourceID, before, after, operatorID, operatorName, reason)
	if err := s.repo.Create(entry); err != nil {
		s.logger.Error("failed to create audit log",
			zap.Int64("tenant_id", tenantID),
			zap.String("action", actionType),
			zap.Error(err),
		)
	}
}

// LogWithTx records an audit trail entry as part of an existing transaction.
// If the insert fails, the transaction should be rolled back by the caller.
func (s *AuditLogService) LogWithTx(tx *gorm.DB, tenantID int64, actionType, resourceType string, resourceID *int64, before, after interface{}, operatorID int64, operatorName *string, reason *string) error {
	entry := s.buildEntry(tenantID, actionType, resourceType, resourceID, before, after, operatorID, operatorName, reason)
	return s.repo.CreateWithTx(tx, entry)
}

func (s *AuditLogService) buildEntry(tenantID int64, actionType, resourceType string, resourceID *int64, before, after interface{}, operatorID int64, operatorName *string, reason *string) *model.AuditLog {
	var beforeJSON, afterJSON *string

	if before != nil {
		data, err := json.Marshal(before)
		if err == nil {
			str := string(data)
			beforeJSON = &str
		}
	}
	if after != nil {
		data, err := json.Marshal(after)
		if err == nil {
			str := string(data)
			afterJSON = &str
		}
	}

	return &model.AuditLog{
		TenantID:     tenantID,
		ActionType:   actionType,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		BeforeState:  beforeJSON,
		AfterState:   afterJSON,
		OperatorID:   operatorID,
		OperatorName: operatorName,
		Reason:       reason,
	}
}

// ListByTenant returns paginated audit logs for a tenant.
func (s *AuditLogService) ListByTenant(tenantID int64, filter repository.AuditLogFilter) ([]model.AuditLog, int64, error) {
	return s.repo.ListByTenant(tenantID, filter)
}
