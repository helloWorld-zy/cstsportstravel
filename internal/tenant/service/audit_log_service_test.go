package service

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/tenant/model"
	"github.com/travel-booking/server/internal/tenant/repository"
)

func TestAuditLogService_LogWithTx(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.Exec(`
CREATE TABLE tenant_audit_log (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	tenant_id INTEGER NOT NULL,
	action_type TEXT NOT NULL,
	resource_type TEXT NOT NULL,
	resource_id INTEGER,
	before_state TEXT,
	after_state TEXT,
	operator_id INTEGER NOT NULL,
	operator_name TEXT,
	reason TEXT,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_audit_log_tenant ON tenant_audit_log(tenant_id);
`).Error)

	repo := repository.NewAuditLogRepository(db)
	svc := NewAuditLogService(repo, zap.NewNop())

	err = db.Transaction(func(tx *gorm.DB) error {
		resourceID := int64(42)
		before := map[string]string{"status": "old"}
		after := map[string]string{"status": "new"}
		return svc.LogWithTx(tx, 1, "UPDATE", "product", &resourceID, before, after, 100, nil, nil)
	})
	require.NoError(t, err)

	var logs []model.AuditLog
	require.NoError(t, db.Where("tenant_id = ?", 1).Find(&logs).Error)
	require.Len(t, logs, 1)
	require.Equal(t, "UPDATE", logs[0].ActionType)
	require.NotNil(t, logs[0].BeforeState)
	require.NotNil(t, logs[0].AfterState)
}
