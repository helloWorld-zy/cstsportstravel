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

func setupBalanceTestDB(t *testing.T) (*gorm.DB, *orderrepo.OrderRepository) {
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

func TestBalanceService_OnBalanceSuccess_PersistsOrder(t *testing.T) {
	db, orderRepo := setupBalanceTestDB(t)
	svc := NewBalanceService(3, orderRepo, zap.NewNop())

	order := &ordermodel.MainOrder{
		ID:            1,
		OrderNo:       "ORD-20260701-0001",
		TenantID:      1,
		UserID:        1,
		ProductID:     1,
		DepartureID:   1,
		ContactName:   "Test",
		ContactPhone:  "13800138000",
		TotalAmount:   100000,
		PayableAmount: 100000,
		OrderStatus:   ordermodel.OrderStatusPendingBalance,
		PaymentStatus: ordermodel.PaymentStatusPartial,
		BalanceAmount: 70000,
	}
	require.NoError(t, orderRepo.Create(order, nil, nil))

	now := time.Now()
	err := svc.OnBalanceSuccess(context.Background(), 1, order, now)
	require.NoError(t, err)

	assert.Equal(t, ordermodel.OrderStatusPaidFull, order.OrderStatus)
	assert.Equal(t, ordermodel.PaymentStatusPaid, order.PaymentStatus)
	assert.NotNil(t, order.BalancePaidAt)
	assert.NotNil(t, order.PaidAt)

	// Verify persisted
	var updated ordermodel.MainOrder
	require.NoError(t, db.First(&updated, order.ID).Error)
	assert.Equal(t, ordermodel.OrderStatusPaidFull, updated.OrderStatus)
	assert.Equal(t, ordermodel.PaymentStatusPaid, updated.PaymentStatus)
}
