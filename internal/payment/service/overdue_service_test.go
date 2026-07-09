package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	ordermodel "github.com/travel-booking/server/internal/order/model"
	orderrepo "github.com/travel-booking/server/internal/order/repository"
)

func setupOverdueTestDB(t *testing.T) (*gorm.DB, *orderrepo.OrderRepository) {
	t.Helper()
	dsn := fmt.Sprintf("file:mem-%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	schema := `
CREATE TABLE IF NOT EXISTS main_order (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL DEFAULT 1,
    order_no TEXT NOT NULL UNIQUE,
    user_id INTEGER NOT NULL,
    product_id INTEGER NOT NULL,
    departure_id INTEGER NOT NULL,
    cruise_sailing_id INTEGER,
    cruise_cabin_category_id INTEGER,
    order_status TEXT NOT NULL DEFAULT 'pending_pay',
    payment_status TEXT NOT NULL DEFAULT 'unpaid',
    total_amount INTEGER NOT NULL,
    discount_amount INTEGER NOT NULL DEFAULT 0,
    payable_amount INTEGER NOT NULL,
    adult_count INTEGER NOT NULL DEFAULT 0,
    child_count INTEGER NOT NULL DEFAULT 0,
    infant_count INTEGER NOT NULL DEFAULT 0,
    single_supplement_amount INTEGER NOT NULL DEFAULT 0,
    addon_amount INTEGER NOT NULL DEFAULT 0,
    contact_name TEXT NOT NULL,
    contact_phone TEXT NOT NULL,
    channel TEXT NOT NULL DEFAULT 'web',
    remark TEXT,
    paid_at DATETIME,
    departed_at DATETIME,
    completed_at DATETIME,
    check_in_completed_at DATETIME,
    cancelled_at DATETIME,
    cancel_reason TEXT,
    payment_mode TEXT DEFAULT 'full',
    deposit_amount INTEGER,
    balance_amount INTEGER,
    balance_deadline DATETIME,
    deposit_paid_at DATETIME,
    balance_paid_at DATETIME,
    distributor_id_l1 INTEGER,
    distributor_id_l2 INTEGER,
    promotion_code TEXT,
    coupon_claim_id INTEGER,
    coupon_discount INTEGER,
    activity_id INTEGER,
    activity_discount INTEGER,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	require.NoError(t, db.Exec(schema).Error)

	return db, orderrepo.NewOrderRepository(db, zap.NewNop())
}

func TestOverdueService_ProcessOverdue_CancelsAndPersists(t *testing.T) {
	db, orderRepo := setupOverdueTestDB(t)
	svc := NewOverdueService(24, orderRepo, zap.NewNop())

	deadline := time.Now().Add(-48 * time.Hour)
	order := &ordermodel.MainOrder{
		ID:              1,
		OrderNo:         "ORD-20260701-0001",
		TenantID:        1,
		UserID:          1,
		ProductID:       1,
		DepartureID:     1,
		ContactName:     "Test",
		ContactPhone:    "13800138000",
		TotalAmount:     100000,
		PayableAmount:   100000,
		DepositAmount:   30000,
		OrderStatus:     ordermodel.OrderStatusPendingBalance,
		PaymentStatus:   ordermodel.PaymentStatusPartial,
		BalanceDeadline: &deadline,
	}
	require.NoError(t, orderRepo.Create(order, nil, nil))

	result, err := svc.ProcessOverdue(context.Background(), 1, order)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "cancel", result.Action)
	assert.Equal(t, int64(30000), result.DepositRefund)
	assert.True(t, result.InventoryReleased)

	var updated ordermodel.MainOrder
	require.NoError(t, db.First(&updated, order.ID).Error)
	assert.Equal(t, ordermodel.OrderStatusCancelled, updated.OrderStatus)
	assert.Equal(t, "balance payment overdue after grace period", updated.CancelReason)
	assert.NotNil(t, updated.CancelledAt)
}

func TestOverdueService_ProcessOverdue_NotPendingBalance(t *testing.T) {
	_, orderRepo := setupOverdueTestDB(t)
	svc := NewOverdueService(24, orderRepo, zap.NewNop())

	order := &ordermodel.MainOrder{
		ID:            1,
		OrderNo:       "ORD-20260701-0002",
		OrderStatus:   ordermodel.OrderStatusPaidFull,
		PayableAmount: 100000,
	}

	_, err := svc.ProcessOverdue(context.Background(), 1, order)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not in pending_balance")
}
