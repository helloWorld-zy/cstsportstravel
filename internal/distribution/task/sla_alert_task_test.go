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

	"github.com/travel-booking/server/internal/distribution/repository"
)

// fakeTenantLister is a stub TenantLister for tests.
type fakeTenantLister struct {
	ids []int64
}

func (f fakeTenantLister) ListIDs(status string) ([]int64, error) {
	return f.ids, nil
}

func setupDistributionSLATestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:mem-dist-sla-%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	schema := `
CREATE TABLE withdrawal_record (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    withdrawal_no TEXT NOT NULL,
    distributor_id INTEGER NOT NULL,
    amount REAL NOT NULL,
    bank_name TEXT NOT NULL,
    bank_account_name TEXT NOT NULL,
    bank_account_number TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    review_deadline DATETIME,
    reviewed_by INTEGER,
    reviewed_at DATETIME,
    reject_reason TEXT,
    paid_at DATETIME,
    payment_voucher_url TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE distributor (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    distributor_no TEXT NOT NULL,
    distributor_type TEXT NOT NULL,
    level INTEGER NOT NULL DEFAULT 1,
    grade TEXT NOT NULL DEFAULT 'normal',
    status TEXT NOT NULL DEFAULT 'pending',
    audit_deadline DATETIME,
    real_name TEXT,
    id_card_number TEXT,
    id_card_front_url TEXT,
    id_card_back_url TEXT,
    enterprise_name TEXT,
    credit_code TEXT,
    business_license_url TEXT,
    bank_name TEXT,
    bank_account_name TEXT,
    bank_account_number TEXT,
    phone TEXT NOT NULL,
    email TEXT,
    promotion_channel TEXT,
    invite_code TEXT,
    agreement_signed_at DATETIME,
    agreement_signed_ip TEXT,
    agreement_deadline DATETIME,
    grade_valid_until DATETIME,
    frozen_reason TEXT,
    frozen_until DATETIME,
    total_commission INTEGER NOT NULL DEFAULT 0,
    withdrawable_amount INTEGER NOT NULL DEFAULT 0,
    frozen_amount INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	require.NoError(t, db.Exec(schema).Error)
	return db
}

func TestSLAAlertTask_HandleAsynq(t *testing.T) {
	db := setupDistributionSLATestDB(t)
	withdrawalRepo := repository.NewWithdrawalRepository(db)
	distributorRepo := repository.NewDistributorRepository(db)

	now := time.Now()
	deadline := now.Add(-1 * time.Hour)
	require.NoError(t, db.Exec(
		"INSERT INTO withdrawal_record (tenant_id, withdrawal_no, distributor_id, amount, bank_name, bank_account_name, bank_account_number, status, review_deadline) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		1, "WD-001", 100, 100, "Test Bank", "Test", "encrypted", "pending", deadline,
	).Error)
	require.NoError(t, db.Exec(
		"INSERT INTO distributor (tenant_id, user_id, distributor_no, distributor_type, grade, status, audit_deadline, phone) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		1, 1, "DIST-001", "personal", "normal", "pending", deadline, "13800000000",
	).Error)

	obs, logs := observer.New(zap.WarnLevel)
	logger := zap.New(obs)
	task := NewSLAAlertTask(withdrawalRepo, distributorRepo, fakeTenantLister{ids: []int64{1}}, 24*time.Hour, logger)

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
	db := setupDistributionSLATestDB(t)
	withdrawalRepo := repository.NewWithdrawalRepository(db)
	distributorRepo := repository.NewDistributorRepository(db)

	obs, logs := observer.New(zap.WarnLevel)
	logger := zap.New(obs)
	task := NewSLAAlertTask(withdrawalRepo, distributorRepo, fakeTenantLister{ids: []int64{1}}, 24*time.Hour, logger)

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
