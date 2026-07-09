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
	paymentmodel "github.com/travel-booking/server/internal/payment/model"
	paymentrepo "github.com/travel-booking/server/internal/payment/repository"
)

type fakeChannelQuerier struct {
	status string
}

func (q *fakeChannelQuerier) QueryOrder(paymentNo string) (string, error) {
	return q.status, nil
}

func setupProactiveQueryTestDB(t *testing.T) (*gorm.DB, *paymentrepo.PaymentRepository, *orderrepo.OrderRepository) {
	t.Helper()
	dsn := fmt.Sprintf("file:mem-%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	schema := `
CREATE TABLE IF NOT EXISTS payment_transaction (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    order_id INTEGER NOT NULL,
    payment_no TEXT NOT NULL UNIQUE,
    channel TEXT NOT NULL,
    method TEXT NOT NULL,
    amount INTEGER NOT NULL,
    status TEXT NOT NULL DEFAULT 'created',
    channel_trade_no TEXT,
    paid_at DATETIME,
    expire_at DATETIME NOT NULL,
    notify_url TEXT NOT NULL,
    extra_params TEXT,
    payment_type TEXT DEFAULT 'full',
    unionpay_trade_no TEXT,
    unionpay_query_id TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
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
CREATE TABLE IF NOT EXISTS order_status_log (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    order_id INTEGER NOT NULL,
    from_status TEXT NOT NULL,
    to_status TEXT NOT NULL,
    operator_type TEXT NOT NULL,
    operator_id INTEGER,
    reason TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	require.NoError(t, db.Exec(schema).Error)

	return db, paymentrepo.NewPaymentRepository(db, zap.NewNop()), orderrepo.NewOrderRepository(db, zap.NewNop())
}

func TestProactiveQueryService_QueryAndApply_Paid(t *testing.T) {
	db, paymentRepo, orderRepo := setupProactiveQueryTestDB(t)
	svc := NewProactiveQueryService(paymentRepo, orderRepo, &fakeChannelQuerier{status: "TRADE_SUCCESS"}, &fakeChannelQuerier{status: "TRADE_SUCCESS"}, &fakeChannelQuerier{status: "00"}, zap.NewNop())

	order := &ordermodel.MainOrder{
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
		PaymentStatus: ordermodel.PaymentStatusUnpaid,
	}
	require.NoError(t, orderRepo.Create(order, nil, nil))

	ptx := &paymentmodel.PaymentTransaction{
		TenantID:  1,
		OrderID:   order.ID,
		PaymentNo: "PAY-20260701-0001",
		Channel:   paymentmodel.ChannelAlipay,
		Method:    paymentmodel.MethodH5,
		Amount:    100000,
		Status:    paymentmodel.PaymentTxnStatusPaying,
		ExpireAt:  time.Now().Add(30 * time.Minute),
		NotifyURL: "https://localhost/notify/alipay",
	}
	require.NoError(t, paymentRepo.Create(ptx))

	result, err := svc.QueryAndApply(context.Background(), 1, ptx)
	require.NoError(t, err)
	assert.Equal(t, paymentmodel.PaymentTxnStatusPaid, result.Status)

	var updatedPayment paymentmodel.PaymentTransaction
	require.NoError(t, db.First(&updatedPayment, ptx.ID).Error)
	assert.Equal(t, paymentmodel.PaymentTxnStatusPaid, updatedPayment.Status)
	assert.NotNil(t, updatedPayment.PaidAt)

	var updatedOrder ordermodel.MainOrder
	require.NoError(t, db.First(&updatedOrder, order.ID).Error)
	assert.Equal(t, ordermodel.OrderStatusPaidFull, updatedOrder.OrderStatus)
}

func TestProactiveQueryService_QueryAndApply_Failed(t *testing.T) {
	_, paymentRepo, orderRepo := setupProactiveQueryTestDB(t)
	svc := NewProactiveQueryService(paymentRepo, orderRepo, &fakeChannelQuerier{status: "PAYERROR"}, &fakeChannelQuerier{status: "PAYERROR"}, &fakeChannelQuerier{status: "99"}, zap.NewNop())

	order := &ordermodel.MainOrder{
		OrderNo:       "ORD-20260701-0002",
		TenantID:      1,
		UserID:        1,
		ProductID:     1,
		DepartureID:   1,
		ContactName:   "Test",
		ContactPhone:  "13800138000",
		TotalAmount:   100000,
		PayableAmount: 100000,
		OrderStatus:   ordermodel.OrderStatusPendingPay,
	}
	require.NoError(t, orderRepo.Create(order, nil, nil))

	ptx := &paymentmodel.PaymentTransaction{
		TenantID:  1,
		OrderID:   order.ID,
		PaymentNo: "PAY-20260701-0002",
		Channel:   paymentmodel.ChannelWechat,
		Method:    paymentmodel.MethodNative,
		Amount:    100000,
		Status:    paymentmodel.PaymentTxnStatusPaying,
		ExpireAt:  time.Now().Add(30 * time.Minute),
		NotifyURL: "https://localhost/notify/wechat",
	}
	require.NoError(t, paymentRepo.Create(ptx))

	_, err := svc.QueryAndApply(context.Background(), 1, ptx)
	require.NoError(t, err)

	var updatedPayment paymentmodel.PaymentTransaction
	require.NoError(t, paymentRepo.DB().First(&updatedPayment, ptx.ID).Error)
	assert.Equal(t, paymentmodel.PaymentTxnStatusFailed, updatedPayment.Status)
}
