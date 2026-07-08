// Package service provides business logic for the Admin domain.
package service

import (
	"encoding/json"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/admin/model"
)

// createAuditLog inserts a structured audit record for an administrative action.
// It is a package helper used by admin services; failures are logged but do not
// abort the calling business operation, so a transient audit-log outage cannot
// block all admin writes.
func createAuditLog(db *gorm.DB, logger *zap.Logger, operatorID int64, operatorType, action, targetType string, targetID *int64, detail interface{}, ipAddress, userAgent string) {
	var detailJSON json.RawMessage
	if detail != nil {
		var err error
		detailJSON, err = json.Marshal(detail)
		if err != nil {
			logger.Warn("failed to marshal audit log detail", zap.Error(err))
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
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		CreatedAt:    time.Now(),
	}
	if err := db.Create(log).Error; err != nil {
		logger.Warn("failed to create audit log",
			zap.String("action", action),
			zap.Int64("target_id", int64Value(targetID)),
			zap.Error(err))
	}
}

func int64Value(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}
