package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/admin/model"
)

func TestAuditLogService_Log(t *testing.T) {
	db := newAuditTestDB(t)
	svc := NewAuditLogService(db, zap.NewNop())

	targetID := int64(42)
	svc.Log(nil, 7, model.OperatorTypeAdmin, "test_action", "test_target", &targetID, map[string]interface{}{
		"reason": "unit test",
	})

	var logs []model.AuditLog
	require.NoError(t, db.Where("target_type = ? AND target_id = ?", "test_target", targetID).Find(&logs).Error)
	require.Len(t, logs, 1)
	assert.Equal(t, int64(7), *logs[0].OperatorID)
	assert.Equal(t, "test_action", logs[0].Action)
	assert.Equal(t, model.OperatorTypeAdmin, logs[0].OperatorType)
	assert.JSONEq(t, `{"reason":"unit test"}`, string(logs[0].Detail))
}

func TestAuditLogService_Log_ZeroOperatorID(t *testing.T) {
	db := newAuditTestDB(t)
	svc := NewAuditLogService(db, zap.NewNop())

	targetID := int64(99)
	svc.Log(nil, 0, model.OperatorTypeSystem, "system_action", "test_target", &targetID, nil)

	var logs []model.AuditLog
	require.NoError(t, db.Where("target_type = ? AND target_id = ?", "test_target", targetID).Find(&logs).Error)
	require.Len(t, logs, 1)
	assert.Nil(t, logs[0].OperatorID)
	assert.Equal(t, model.OperatorTypeSystem, logs[0].OperatorType)
}
