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

	"github.com/travel-booking/server/internal/order/domain"
	ordermodel "github.com/travel-booking/server/internal/order/model"
	orderrepo "github.com/travel-booking/server/internal/order/repository"
)

func setupDepositTestDB(t *testing.T) (*gorm.DB, *orderrepo.OrderRepository) {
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

// --- T113: Deposit Payment Flow Tests ---

func TestDepositService_CalculateDeposit(t *testing.T) {
	_, orderRepo := setupDepositTestDB(t)
	svc := NewDepositService(0.30, 30, 24, orderRepo, zap.NewNop())

	tests := []struct {
		name        string
		totalAmount int64
		ratio       float64
		wantDeposit int64
		wantBalance int64
	}{
		{"30% default", 100000, 0.30, 30000, 70000},
		{"10% minimum", 100000, 0.10, 10000, 90000},
		{"50% maximum", 100000, 0.50, 50000, 50000},
		{"auto clamp low", 100000, 0.05, 10000, 90000},
		{"auto clamp high", 100000, 0.60, 50000, 50000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deposit, balance := svc.CalculateDeposit(tt.totalAmount, tt.ratio)
			assert.Equal(t, tt.wantDeposit, deposit)
			assert.Equal(t, tt.wantBalance, balance)
		})
	}
}

func TestDepositService_CreateDepositPayment(t *testing.T) {
	_, orderRepo := setupDepositTestDB(t)
	svc := NewDepositService(0.30, 30, 24, orderRepo, zap.NewNop())

	order := &ordermodel.MainOrder{
		ID:            1,
		OrderNo:       "ORD-20260701-0001",
		TotalAmount:   100000,
		PayableAmount: 100000,
		OrderStatus:   ordermodel.OrderStatusPendingPay,
		PaymentMode:   ordermodel.PaymentModeDeposit,
	}

	input := CreateDepositPaymentInput{
		OrderID:      order.ID,
		Channel:      "alipay",
		Method:       "pc",
		DepositRatio: 0.30,
	}

	result, err := svc.CreateDepositPayment(order, input)
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, int64(30000), result.DepositAmount)
	assert.Equal(t, int64(70000), result.BalanceAmount)
	assert.NotEmpty(t, result.PaymentNo)
}

func TestDepositService_CreateDepositPayment_AlreadyPaid(t *testing.T) {
	_, orderRepo := setupDepositTestDB(t)
	svc := NewDepositService(0.30, 30, 24, orderRepo, zap.NewNop())

	order := &ordermodel.MainOrder{
		ID:          1,
		OrderNo:     "ORD-20260701-0001",
		TotalAmount: 100000,
		OrderStatus: ordermodel.OrderStatusPaidDeposit,
	}

	input := CreateDepositPaymentInput{
		OrderID:      order.ID,
		Channel:      "alipay",
		Method:       "pc",
		DepositRatio: 0.30,
	}

	_, err := svc.CreateDepositPayment(order, input)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not in pending_pay")
}

func TestDepositService_OnDepositSuccess(t *testing.T) {
	_, orderRepo := setupDepositTestDB(t)
	svc := NewDepositService(0.30, 30, 24, orderRepo, zap.NewNop())

	// Persist order so repository update can find it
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
		OrderStatus:   ordermodel.OrderStatusPendingPay,
		PaymentMode:   ordermodel.PaymentModeDeposit,
	}
	require.NoError(t, orderRepo.Create(order, nil, nil))

	now := time.Now()
	err := svc.OnDepositSuccess(context.Background(), 1, order, 30000, now)
	require.NoError(t, err)
	assert.Equal(t, ordermodel.OrderStatusPaidDeposit, order.OrderStatus)
	assert.NotNil(t, order.DepositPaidAt)
	assert.Equal(t, int64(30000), order.DepositAmount)
	assert.Equal(t, int64(70000), order.BalanceAmount)
	assert.NotNil(t, order.BalanceDeadline)
}

func TestDepositService_OnDepositSuccess_WithCoupon(t *testing.T) {
	_, orderRepo := setupDepositTestDB(t)
	svc := NewDepositService(0.30, 30, 24, orderRepo, zap.NewNop())

	order := &ordermodel.MainOrder{
		ID:             1,
		OrderNo:        "ORD-20260701-0001",
		TenantID:       1,
		UserID:         1,
		ProductID:      1,
		DepartureID:    1,
		ContactName:    "Test",
		ContactPhone:   "13800138000",
		TotalAmount:    100000,
		PayableAmount:  100000,
		CouponDiscount: 5000, // 50 yuan coupon
		OrderStatus:    ordermodel.OrderStatusPendingPay,
		PaymentMode:    ordermodel.PaymentModeDeposit,
	}
	require.NoError(t, orderRepo.Create(order, nil, nil))

	now := time.Now()
	err := svc.OnDepositSuccess(context.Background(), 1, order, 25000, now) // 30000 - 5000 coupon
	require.NoError(t, err)
	assert.Equal(t, ordermodel.OrderStatusPaidDeposit, order.OrderStatus)
}

func TestDepositService_GetDepositRatio_DefaultConfig(t *testing.T) {
	_, orderRepo := setupDepositTestDB(t)
	svc := NewDepositService(0.30, 30, 24, orderRepo, zap.NewNop())

	ratio := svc.GetDepositRatio(0)
	assert.Equal(t, 0.30, ratio)
}

func TestDepositService_GetDepositRatio_CustomRatio(t *testing.T) {
	_, orderRepo := setupDepositTestDB(t)
	svc := NewDepositService(0.30, 30, 24, orderRepo, zap.NewNop())

	ratio := svc.GetDepositRatio(0.20)
	assert.Equal(t, 0.20, ratio)
}

func TestDepositService_GetDepositRatio_Clamped(t *testing.T) {
	_, orderRepo := setupDepositTestDB(t)
	svc := NewDepositService(0.30, 30, 24, orderRepo, zap.NewNop())

	ratio := svc.GetDepositRatio(0.05)
	assert.Equal(t, domain.MinDepositRatio, ratio)

	ratio = svc.GetDepositRatio(0.60)
	assert.Equal(t, domain.MaxDepositRatio, ratio)
}
