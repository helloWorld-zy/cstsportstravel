package task

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/supplier/repository"
)

func setupSupplierSLATestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:mem-supplier-sla-%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	schema := `
CREATE TABLE settlement_statement (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    settlement_no TEXT NOT NULL,
    supplier_id INTEGER NOT NULL,
    period_start DATE NOT NULL,
    period_end DATE NOT NULL,
    order_count INTEGER NOT NULL DEFAULT 0,
    order_total_amount INTEGER NOT NULL DEFAULT 0,
    refund_amount INTEGER NOT NULL DEFAULT 0,
    platform_commission INTEGER NOT NULL DEFAULT 0,
    refund_commission_deduct INTEGER NOT NULL DEFAULT 0,
    payable_amount INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'pending',
    review_deadline DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE supplier_withdrawal (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    supplier_id INTEGER NOT NULL,
    withdrawal_no TEXT NOT NULL,
    amount INTEGER NOT NULL,
    bank_account_id INTEGER NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    review_deadline DATETIME,
    applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    approved_at DATETIME,
    paid_at DATETIME,
    reject_reason TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	require.NoError(t, db.Exec(schema).Error)
	return db
}

func TestSLAAlertTask_HandleAsynq(t *testing.T) {
	db := setupSupplierSLATestDB(t)
	settlementRepo := repository.NewSettlementRepository(db)
	withdrawalRepo := repository.NewWithdrawalRepository(db)

	now := time.Now()
	deadline := now.Add(-1 * time.Hour)
	require.NoError(t, db.Exec(
		"INSERT INTO settlement_statement (tenant_id, settlement_no, supplier_id, period_start, period_end, status, review_deadline) VALUES (?, ?, ?, ?, ?, ?, ?)",
		1, "SET-001", 100, now, now, "pending", deadline,
	).Error)
	require.NoError(t, db.Exec(
		"INSERT INTO supplier_withdrawal (tenant_id, supplier_id, withdrawal_no, amount, bank_account_id, status, review_deadline) VALUES (?, ?, ?, ?, ?, ?, ?)",
		1, 100, "WDR-001", 10000, 1, "pending", deadline,
	).Error)

	obs, logs := observer.New(zap.WarnLevel)
	logger := zap.New(obs)
	task := NewSLAAlertTask(settlementRepo, withdrawalRepo, 24*time.Hour, logger)

	err := task.HandleAsynq(context.Background(), asynq.NewTask(TaskTypeSLAAlert, nil))
	require.NoError(t, err)

	warnCount := 0
	for _, entry := range logs.All() {
		if entry.Level == zap.WarnLevel {
			warnCount++
		}
	}
	assert.Equal(t, 2, warnCount)
}

func TestSLAAlertTask_HandleAsynq_NoDeadlines(t *testing.T) {
	db := setupSupplierSLATestDB(t)
	settlementRepo := repository.NewSettlementRepository(db)
	withdrawalRepo := repository.NewWithdrawalRepository(db)

	obs, logs := observer.New(zap.WarnLevel)
	logger := zap.New(obs)
	task := NewSLAAlertTask(settlementRepo, withdrawalRepo, 24*time.Hour, logger)

	err := task.HandleAsynq(context.Background(), asynq.NewTask(TaskTypeSLAAlert, nil))
	require.NoError(t, err)

	warnCount := 0
	for _, entry := range logs.All() {
		if entry.Level == zap.WarnLevel {
			warnCount++
		}
	}
	assert.Equal(t, 0, warnCount)
}
