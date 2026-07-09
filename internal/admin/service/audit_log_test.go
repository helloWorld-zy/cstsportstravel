package service

import (
	"fmt"
	"math/rand"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/admin/model"
)

func newAuditTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dbPath := fmt.Sprintf("%s%cadmin_audit_test_%d_%d.db", os.TempDir(), os.PathSeparator, time.Now().UnixNano(), rand.Int())
	_ = os.Remove(dbPath)
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = sqlDB.Close()
		_ = os.Remove(dbPath)
	})

	schema := `
CREATE TABLE audit_log (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    operator_id INTEGER,
    operator_type TEXT NOT NULL,
    action TEXT NOT NULL,
    target_type TEXT NOT NULL,
    target_id INTEGER,
    detail TEXT,
    ip_address TEXT,
    user_agent TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	_, err = sqlDB.Exec(schema)
	require.NoError(t, err)
	return db
}

func TestCreateAuditLog(t *testing.T) {
	db := newAuditTestDB(t)
	logger := zap.NewNop()

	targetID := int64(42)
	detail := map[string]interface{}{"reason": "test"}

	createAuditLog(db, logger, 7, model.OperatorTypeAdmin, "test_action", "test_target", &targetID, detail, "", "")

	var logs []model.AuditLog
	require.NoError(t, db.Where("target_type = ? AND target_id = ?", "test_target", targetID).Find(&logs).Error)
	require.Len(t, logs, 1)
	assert.Equal(t, int64(7), *logs[0].OperatorID)
	assert.Equal(t, "test_action", logs[0].Action)
	assert.JSONEq(t, `{"reason":"test"}`, string(logs[0].Detail))
}

func TestCreateAuditLog_InvalidDetail(t *testing.T) {
	db := newAuditTestDB(t)
	logger := zap.NewNop()

	// A channel cannot be marshaled, so this should log and return without inserting.
	badDetail := map[string]interface{}{"ch": make(chan int)}
	createAuditLog(db, logger, 1, model.OperatorTypeAdmin, "bad", "test_target", nil, badDetail, "", "")

	var count int64
	require.NoError(t, db.Model(&model.AuditLog{}).Count(&count).Error)
	assert.Equal(t, int64(0), count)
}
