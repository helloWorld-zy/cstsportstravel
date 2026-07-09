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

type fakeStatementProvider struct {
	content string
}

func (p *fakeStatementProvider) FetchStatement(channel, date string) (string, error) {
	return p.content, nil
}

func setupReconciliationTestDB(t *testing.T) (*gorm.DB, *paymentrepo.PaymentRepository, *orderrepo.OrderRepository) {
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
CREATE TABLE IF NOT EXISTS reconciliation_record (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    recon_date TEXT NOT NULL,
    channel TEXT NOT NULL,
    total_orders INTEGER NOT NULL DEFAULT 0,
    matched_count INTEGER NOT NULL DEFAULT 0,
    mismatched_count INTEGER NOT NULL DEFAULT 0,
    channel_only_count INTEGER NOT NULL DEFAULT 0,
    local_only_count INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'pending',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS reconciliation_difference (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    record_id INTEGER NOT NULL,
    order_no TEXT NOT NULL,
    channel TEXT NOT NULL,
    diff_type TEXT NOT NULL,
    local_amount INTEGER NOT NULL DEFAULT 0,
    channel_amount INTEGER NOT NULL DEFAULT 0,
    local_status TEXT NOT NULL DEFAULT '',
    channel_status TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'pending',
    resolution TEXT NOT NULL DEFAULT '',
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

func createPaidPayment(t *testing.T, paymentRepo *paymentrepo.PaymentRepository, orderRepo *orderrepo.OrderRepository, orderNo, paymentNo string, amount int64, paidAt time.Time) *paymentmodel.PaymentTransaction {
	t.Helper()
	order := &ordermodel.MainOrder{
		OrderNo:       orderNo,
		TenantID:      1,
		UserID:        1,
		ProductID:     1,
		DepartureID:   1,
		ContactName:   "Test",
		ContactPhone:  "13800138000",
		TotalAmount:   amount,
		PayableAmount: amount,
		OrderStatus:   ordermodel.OrderStatusPaidFull,
		PaymentStatus: ordermodel.PaymentStatusPaid,
	}
	require.NoError(t, orderRepo.Create(order, nil, nil))

	ptx := &paymentmodel.PaymentTransaction{
		TenantID:  1,
		OrderID:   order.ID,
		PaymentNo: paymentNo,
		Channel:   paymentmodel.ChannelUnionPay,
		Method:    paymentmodel.MethodGateway,
		Amount:    amount,
		Status:    paymentmodel.PaymentTxnStatusPaid,
		PaidAt:    &paidAt,
		ExpireAt:  time.Now().Add(30 * time.Minute),
		NotifyURL: "https://localhost/notify/unionpay",
	}
	require.NoError(t, paymentRepo.Create(ptx))
	return ptx
}

func TestReconciliationService_ParseUnionPayStatement(t *testing.T) {
	db, paymentRepo, _ := setupReconciliationTestDB(t)
	svc := NewReconciliationService(zap.NewNop(), paymentRepo, nil)
	content := "order_no,amount,status,transaction_time,channel_trade_no\nPAY-20260101-001,10000,success,2026-01-01 10:00:00,T20260101001\nPAY-20260101-002,20000,refund,2026-01-01 11:00:00,T20260101002"

	records, err := svc.ParseUnionPayStatement(content)
	require.NoError(t, err)
	require.Len(t, records, 2)
	assert.Equal(t, "PAY-20260101-001", records[0].OrderNo)
	assert.Equal(t, int64(10000), records[0].Amount)
	assert.Equal(t, "success", records[0].Status)
	assert.Equal(t, "T20260101001", records[0].ChannelTradeNo)

	_ = db
}

func TestReconciliationService_RunReconciliation_Matched(t *testing.T) {
	date := time.Now().Format("2006-01-02")
	paidAt := time.Now()

	_, paymentRepo, orderRepo := setupReconciliationTestDB(t)
	ptx := createPaidPayment(t, paymentRepo, orderRepo, "ORD-20260101-0001", "PAY-20260101-0001", 10000, paidAt)

	provider := &fakeStatementProvider{
		content: fmt.Sprintf("%s,%d,success,%s,TRADE001", ptx.PaymentNo, ptx.Amount, paidAt.Format("2006-01-02 15:04:05")),
	}

	svc := NewReconciliationService(zap.NewNop(), paymentRepo, provider)
	result, err := svc.RunReconciliation(context.Background(), 1, ReconcileInput{Date: date, Channel: paymentmodel.ChannelUnionPay})
	require.NoError(t, err)

	assert.Equal(t, date, result.Date)
	assert.Equal(t, 1, result.Summary.TotalOrders)
	assert.Equal(t, 1, result.Summary.MatchedCount)
	assert.Equal(t, 0, result.Summary.MismatchedCount)
	assert.Empty(t, result.Differences)
}

func TestReconciliationService_RunReconciliation_AmountMismatchAndLocalOnly(t *testing.T) {
	date := time.Now().Format("2006-01-02")
	paidAt := time.Now()

	_, paymentRepo, orderRepo := setupReconciliationTestDB(t)
	ptx := createPaidPayment(t, paymentRepo, orderRepo, "ORD-20260101-0002", "PAY-20260101-0002", 10000, paidAt)
	_ = createPaidPayment(t, paymentRepo, orderRepo, "ORD-20260101-0003", "PAY-20260101-0003", 5000, paidAt)

	provider := &fakeStatementProvider{
		content: fmt.Sprintf("%s,%d,success,%s,TRADE002", ptx.PaymentNo, ptx.Amount+200, paidAt.Format("2006-01-02 15:04:05")),
	}

	svc := NewReconciliationService(zap.NewNop(), paymentRepo, provider)
	result, err := svc.RunReconciliation(context.Background(), 1, ReconcileInput{Date: date, Channel: paymentmodel.ChannelUnionPay})
	require.NoError(t, err)

	assert.Equal(t, 1, result.Summary.TotalOrders)
	assert.Equal(t, 0, result.Summary.MatchedCount)
	assert.Equal(t, 1, result.Summary.MismatchedCount)
	assert.Equal(t, 1, result.Summary.LocalOnlyCount)
	require.Len(t, result.Differences, 2)

	var amountDiff, localOnly bool
	for _, d := range result.Differences {
		if d.DiffType == "amount_mismatch" {
			amountDiff = true
			assert.Equal(t, int64(10000), d.LocalAmount)
			assert.Equal(t, int64(10200), d.ChannelAmount)
		}
		if d.DiffType == "local_only" {
			localOnly = true
			assert.Equal(t, "PAY-20260101-0003", d.OrderNo)
		}
	}
	assert.True(t, amountDiff)
	assert.True(t, localOnly)
}

func TestReconciliationService_RunReconciliation_AutoResolve(t *testing.T) {
	date := time.Now().Format("2006-01-02")
	paidAt := time.Now()

	_, paymentRepo, orderRepo := setupReconciliationTestDB(t)
	ptx := createPaidPayment(t, paymentRepo, orderRepo, "ORD-20260101-0004", "PAY-20260101-0004", 10000, paidAt)

	provider := &fakeStatementProvider{
		content: fmt.Sprintf("%s,%d,success,%s,TRADE004", ptx.PaymentNo, ptx.Amount-1, paidAt.Format("2006-01-02 15:04:05")),
	}

	svc := NewReconciliationService(zap.NewNop(), paymentRepo, provider)
	result, err := svc.RunReconciliation(context.Background(), 1, ReconcileInput{Date: date, Channel: paymentmodel.ChannelUnionPay})
	require.NoError(t, err)

	assert.Equal(t, 1, result.Summary.TotalOrders)
	assert.Equal(t, 1, result.Summary.MatchedCount)
	assert.Equal(t, 0, result.Summary.MismatchedCount)
	assert.Empty(t, result.Differences)
}
