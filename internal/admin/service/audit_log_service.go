// Package service provides business logic for the Admin domain.
package service

import (
	"encoding/json"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/admin/model"
)

// AuditLogService writes structured, business-meaningful audit records to the
// audit_log table. It is intended to be injected into admin domain services so
// that sensitive administrative actions are recorded explicitly, in addition to
// the raw HTTP-level audit trail produced by the global AuditMiddleware.
type AuditLogService struct {
	db     *gorm.DB
	logger *zap.Logger
}

// NewAuditLogService creates a new AuditLogService.
func NewAuditLogService(db *gorm.DB, logger *zap.Logger) *AuditLogService {
	return &AuditLogService{db: db, logger: logger}
}

// Log inserts a structured audit record. When tx is provided, the record is
// written using that transaction; otherwise the service's default database
// connection is used. Audit log failures are logged but do not abort the
// calling business operation.
func (s *AuditLogService) Log(tx *gorm.DB, operatorID int64, operatorType, action, targetType string, targetID *int64, detail interface{}) {
	db := tx
	if db == nil {
		db = s.db
	}

	var detailJSON json.RawMessage
	if detail != nil {
		var err error
		detailJSON, err = json.Marshal(detail)
		if err != nil {
			s.logger.Warn("failed to marshal audit log detail", zap.Error(err))
			return
		}
	}

	opID := &operatorID
	if operatorID == 0 {
		opID = nil
	}

	log := &model.AuditLog{
		OperatorID:   opID,
		OperatorType: operatorType,
		Action:       action,
		TargetType:   targetType,
		TargetID:     targetID,
		Detail:       detailJSON,
		CreatedAt:    time.Now(),
	}
	if err := db.Create(log).Error; err != nil {
		s.logger.Warn("failed to create audit log",
			zap.String("action", action),
			zap.Int64("target_id", int64Value(targetID)),
			zap.Error(err))
	}
}
