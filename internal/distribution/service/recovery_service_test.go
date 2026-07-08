package service

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/distribution/domain"
	"github.com/travel-booking/server/internal/distribution/repository"
	paymentmodel "github.com/travel-booking/server/internal/payment/model"
	paymentrepo "github.com/travel-booking/server/internal/payment/repository"
)

func setupRecoveryTestDB(t *testing.T) *gorm.DB {
	dsn := fmt.Sprintf("file:recovery-test-%s-%d?mode=memory&cache=shared", t.Name(), time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	schema := `
CREATE TABLE distributor (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL DEFAULT 1,
    user_id INTEGER NOT NULL,
    distributor_no TEXT NOT NULL,
    distributor_type TEXT NOT NULL DEFAULT 'personal',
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
    total_commission REAL NOT NULL DEFAULT 0,
    withdrawable_amount REAL NOT NULL DEFAULT 0,
    frozen_amount REAL NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE commission_detail (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    order_id INTEGER NOT NULL,
    distributor_id INTEGER NOT NULL,
    commission_level INTEGER NOT NULL,
    order_actual_amount INTEGER NOT NULL DEFAULT 0,
    commission_rate REAL NOT NULL DEFAULT 0,
    commission_amount INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'pending',
    frozen_until DATETIME,
    settled_at DATETIME,
    withdrawn_at DATETIME,
    recovered_amount INTEGER,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE refund_record (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    order_id INTEGER NOT NULL,
    payment_id INTEGER NOT NULL,
    refund_no TEXT NOT NULL,
    refund_amount INTEGER NOT NULL,
    refund_reason TEXT NOT NULL,
    refund_type TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    approval_level TEXT NOT NULL,
    approved_by INTEGER,
    approved_at DATETIME,
    channel_refund_no TEXT,
    completed_at DATETIME,
    previous_order_status TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	require.NoError(t, db.Exec(schema).Error)
	return db
}

func createRecoveryTestDistributor(t *testing.T, db *gorm.DB, userID int64) *domain.Distributor {
	d := &domain.Distributor{
		TenantID:        1,
		UserID:          userID,
		DistributorNo:   fmt.Sprintf("D%03d", userID),
		DistributorType: domain.DistributorTypePersonal,
		Grade:           domain.DistributorGradeNormal,
		Status:          domain.DistributorStatusActive,
		Phone:           "13800000000",
		RealName:        "Test",
	}
	require.NoError(t, db.Create(d).Error)
	return d
}

func createRecoveryTestCommission(t *testing.T, db *gorm.DB, distributorID, orderID int64, amountFen int64, status string) *domain.CommissionDetail {
	c := &domain.CommissionDetail{
		TenantID:          1,
		OrderID:           orderID,
		DistributorID:     distributorID,
		CommissionLevel:   domain.DistributorLevel1,
		OrderActualAmount: 10000,
		CommissionRate:    10,
		CommissionAmount:  amountFen,
		Status:            status,
	}
	require.NoError(t, db.Create(c).Error)
	return c
}

func newRecoveryService(db *gorm.DB) *RecoveryService {
	return NewRecoveryService(
		repository.NewCommissionRepository(db),
		repository.NewDistributorRepository(db),
		paymentrepo.NewPaymentRepository(db, zap.NewNop()),
		db,
		zap.NewNop(),
	)
}

func TestRecoveryService_ProcessRefundRecovery_FullRefund(t *testing.T) {
	db := setupRecoveryTestDB(t)
	dist := createRecoveryTestDistributor(t, db, 1)
	comm := createRecoveryTestCommission(t, db, dist.ID, 1, 10000, domain.CommissionStatusPending)

	svc := newRecoveryService(db)
	result, err := svc.ProcessRefundRecovery(RecoveryInput{
		TenantID:        1,
		OrderID:         1,
		RefundAmount:    1000,
		OrderPaidAmount: 1000,
	})

	require.NoError(t, err)
	assert.InDelta(t, 100.0, result.TotalRecovered, 0.001)
	assert.Len(t, result.RecoveredCommissions, 1)

	commRepo := repository.NewCommissionRepository(db)
	updated, err := commRepo.FindByID(1, comm.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.CommissionStatusRecovered, updated.Status)
	require.NotNil(t, updated.RecoveredAmount)
	assert.Equal(t, int64(10000), *updated.RecoveredAmount)
}

func TestRecoveryService_ProcessRefundRecovery_IncrementalPartialRefunds(t *testing.T) {
	db := setupRecoveryTestDB(t)
	dist := createRecoveryTestDistributor(t, db, 2)
	comm := createRecoveryTestCommission(t, db, dist.ID, 2, 10000, domain.CommissionStatusPending)
	commRepo := repository.NewCommissionRepository(db)
	svc := newRecoveryService(db)

	// First partial refund: 30% of paid amount -> recover 30% of commission.
	result1, err := svc.ProcessRefundRecovery(RecoveryInput{
		TenantID:        1,
		OrderID:         2,
		RefundAmount:    300,
		OrderPaidAmount: 1000,
	})
	require.NoError(t, err)
	assert.InDelta(t, 30.0, result1.TotalRecovered, 0.001)

	first, err := commRepo.FindByID(1, comm.ID)
	require.NoError(t, err)
	require.NotNil(t, first.RecoveredAmount)
	assert.Equal(t, int64(3000), *first.RecoveredAmount)
	assert.Equal(t, domain.CommissionStatusPending, first.Status)

	// Persist the first refund as successful history.
	require.NoError(t, db.Create(&paymentmodel.RefundRecord{
		TenantID:     1,
		OrderID:      2,
		PaymentID:    1,
		RefundNo:     "R-2-1",
		RefundAmount: 30000,
		RefundReason: "test",
		RefundType:   paymentmodel.RefundTypePartial,
		Status:       paymentmodel.RefundStatusSuccess,
	}).Error)

	// Second partial refund: cumulative refund becomes 50%, so recover 50 - 30 = 20.
	result2, err := svc.ProcessRefundRecovery(RecoveryInput{
		TenantID:        1,
		OrderID:         2,
		RefundAmount:    200,
		OrderPaidAmount: 1000,
	})
	require.NoError(t, err)
	assert.InDelta(t, 20.0, result2.TotalRecovered, 0.001)

	second, err := commRepo.FindByID(1, comm.ID)
	require.NoError(t, err)
	require.NotNil(t, second.RecoveredAmount)
	assert.Equal(t, int64(5000), *second.RecoveredAmount)
	assert.Equal(t, domain.CommissionStatusPending, second.Status)
}

func TestRecoveryService_ProcessRefundRecovery_CumulativeRefundFromHistory(t *testing.T) {
	db := setupRecoveryTestDB(t)
	dist := createRecoveryTestDistributor(t, db, 3)
	comm := createRecoveryTestCommission(t, db, dist.ID, 3, 10000, domain.CommissionStatusPending)

	// Pre-existing successful refund: 40000 cents = 400 yuan.
	require.NoError(t, db.Create(&paymentmodel.RefundRecord{
		TenantID:     1,
		OrderID:      3,
		PaymentID:    1,
		RefundNo:     "R001",
		RefundAmount: 40000,
		RefundReason: "test",
		RefundType:   paymentmodel.RefundTypePartial,
		Status:       paymentmodel.RefundStatusSuccess,
	}).Error)

	svc := newRecoveryService(db)
	result, err := svc.ProcessRefundRecovery(RecoveryInput{
		TenantID:        1,
		OrderID:         3,
		RefundAmount:    100,
		OrderPaidAmount: 1000,
	})
	require.NoError(t, err)
	// Cumulative refund = 500; total recoverable = 50; incremental = 50.
	assert.InDelta(t, 50.0, result.TotalRecovered, 0.001)

	commRepo := repository.NewCommissionRepository(db)
	updated, err := commRepo.FindByID(1, comm.ID)
	require.NoError(t, err)
	require.NotNil(t, updated.RecoveredAmount)
	assert.Equal(t, int64(5000), *updated.RecoveredAmount)
}

func TestRecoveryService_ProcessRefundRecovery_DeductsWithdrawableBalance(t *testing.T) {
	db := setupRecoveryTestDB(t)
	dist := createRecoveryTestDistributor(t, db, 4)
	// Set withdrawable balance to cover the recovery.
	require.NoError(t, db.Model(&domain.Distributor{}).
		Where("id = ?", dist.ID).
		Update("withdrawable_amount", 100).Error)

	comm := createRecoveryTestCommission(t, db, dist.ID, 4, 10000, domain.CommissionStatusWithdrawable)

	svc := newRecoveryService(db)
	result, err := svc.ProcessRefundRecovery(RecoveryInput{
		TenantID:        1,
		OrderID:         4,
		RefundAmount:    1000,
		OrderPaidAmount: 1000,
	})
	require.NoError(t, err)
	assert.InDelta(t, 100.0, result.TotalRecovered, 0.001)

	commRepo := repository.NewCommissionRepository(db)
	updated, err := commRepo.FindByID(1, comm.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.CommissionStatusRecovered, updated.Status)

	distRepo := repository.NewDistributorRepository(db)
	refreshed, err := distRepo.FindByID(1, dist.ID)
	require.NoError(t, err)
	assert.InDelta(t, 0.0, refreshed.WithdrawableAmount, 0.001)
}

func TestRecoveryService_ProcessRefundRecovery_NoCommission(t *testing.T) {
	db := setupRecoveryTestDB(t)
	svc := newRecoveryService(db)

	result, err := svc.ProcessRefundRecovery(RecoveryInput{
		TenantID:        1,
		OrderID:         999,
		RefundAmount:    100,
		OrderPaidAmount: 1000,
	})
	require.NoError(t, err)
	assert.Empty(t, result.RecoveredCommissions)
	assert.InDelta(t, 0.0, result.TotalRecovered, 0.001)
}

func TestRecoveryService_ProcessRefundRecovery_FullRefundCap(t *testing.T) {
	db := setupRecoveryTestDB(t)
	dist := createRecoveryTestDistributor(t, db, 5)
	comm := createRecoveryTestCommission(t, db, dist.ID, 5, 10000, domain.CommissionStatusPending)

	// First refund 800, then second refund 300 (over-refund capped at paid amount).
	svc := newRecoveryService(db)
	_, err := svc.ProcessRefundRecovery(RecoveryInput{
		TenantID:        1,
		OrderID:         5,
		RefundAmount:    800,
		OrderPaidAmount: 1000,
	})
	require.NoError(t, err)

	require.NoError(t, db.Create(&paymentmodel.RefundRecord{
		TenantID:     1,
		OrderID:      5,
		PaymentID:    1,
		RefundNo:     "R-5-1",
		RefundAmount: 80000,
		RefundReason: "test",
		RefundType:   paymentmodel.RefundTypePartial,
		Status:       paymentmodel.RefundStatusSuccess,
	}).Error)

	result, err := svc.ProcessRefundRecovery(RecoveryInput{
		TenantID:        1,
		OrderID:         5,
		RefundAmount:    300,
		OrderPaidAmount: 1000,
	})
	require.NoError(t, err)
	assert.InDelta(t, 20.0, result.TotalRecovered, 0.001)

	commRepo := repository.NewCommissionRepository(db)
	updated, err := commRepo.FindByID(1, comm.ID)
	require.NoError(t, err)
	require.NotNil(t, updated.RecoveredAmount)
	assert.Equal(t, int64(10000), *updated.RecoveredAmount)
	assert.Equal(t, domain.CommissionStatusRecovered, updated.Status)
}
