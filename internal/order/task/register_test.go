package task

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	ordermodel "github.com/travel-booking/server/internal/order/model"
	orderrepo "github.com/travel-booking/server/internal/order/repository"
	paymentmodel "github.com/travel-booking/server/internal/payment/model"
	paymentrepo "github.com/travel-booking/server/internal/payment/repository"
	orderservice "github.com/travel-booking/server/internal/order/service"
	usermodel "github.com/travel-booking/server/internal/user/model"
)

// fakeRefundGateway is a test double for orderservice.RefundGateway.
type fakeRefundGateway struct {
	channelRefundNo string
	err             error
}

func (f *fakeRefundGateway) Refund(ctx context.Context, channel, paymentNo, channelTradeNo, refundNo string, amountCents, totalAmountCents int64, reason string) (string, error) {
	return f.channelRefundNo, f.err
}

func setupRefundTaskTestDB(t *testing.T) *gorm.DB {
	dsn := fmt.Sprintf("file:mem-%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	schema := `
CREATE TABLE user_account (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    phone TEXT NOT NULL,
    phone_hash TEXT,
    password_hash TEXT,
    nickname TEXT NOT NULL,
    avatar_url TEXT,
    real_name TEXT,
    id_card_no TEXT,
    id_card_hash TEXT,
    real_name_status TEXT NOT NULL DEFAULT 'unverified',
    member_level INTEGER NOT NULL DEFAULT 1,
    status TEXT NOT NULL DEFAULT 'active',
    wechat_openid TEXT,
    wechat_unionid TEXT,
    sms_code TEXT,
    sms_code_expires_at DATETIME,
    sms_send_count_today INTEGER NOT NULL DEFAULT 0,
    last_login_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE main_order (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    order_no TEXT NOT NULL UNIQUE,
    user_id INTEGER NOT NULL,
    product_id INTEGER,
    departure_id INTEGER,
    cruise_sailing_id INTEGER,
    cruise_cabin_category_id INTEGER,
    order_status TEXT NOT NULL DEFAULT 'pending_pay',
    payment_status TEXT NOT NULL DEFAULT 'unpaid',
    total_amount INTEGER NOT NULL,
    discount_amount INTEGER NOT NULL DEFAULT 0,
    payable_amount INTEGER NOT NULL,
    adult_count INTEGER NOT NULL,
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
    deposit_amount INTEGER DEFAULT 0,
    balance_amount INTEGER DEFAULT 0,
    balance_deadline DATETIME,
    deposit_paid_at DATETIME,
    balance_paid_at DATETIME,
    distributor_id_l1 INTEGER,
    distributor_id_l2 INTEGER,
    promotion_code TEXT,
    coupon_claim_id INTEGER,
    coupon_discount INTEGER DEFAULT 0,
    activity_id INTEGER,
    activity_discount INTEGER DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE order_status_log (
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

CREATE TABLE payment_transaction (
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

CREATE TABLE refund_record (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL DEFAULT 1,
    order_id INTEGER NOT NULL,
    payment_id INTEGER NOT NULL,
    refund_no TEXT NOT NULL UNIQUE,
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

func seedApprovedRefund(t *testing.T, db *gorm.DB) (tenantID, refundID int64) {
	user := &usermodel.UserAccount{Phone: "13800000000", PhoneHash: "h1", Nickname: "u1", RealNameStatus: "verified"}
	require.NoError(t, db.Create(user).Error)

	order := &ordermodel.MainOrder{
		TenantID:      1,
		OrderNo:       "ORD-R128",
		UserID:        user.ID,
		OrderStatus:   ordermodel.OrderStatusRefunding,
		PaymentStatus: ordermodel.PaymentStatusPaid,
		TotalAmount:   100000,
		PayableAmount: 100000,
		AdultCount:    1,
		ContactName:   "c",
		ContactPhone:  "13800000000",
	}
	require.NoError(t, db.Create(order).Error)

	payment := &paymentmodel.PaymentTransaction{
		TenantID:  1,
		OrderID:   order.ID,
		PaymentNo: "PAY-R128",
		Channel:   "alipay",
		Method:    "pc",
		Amount:    100000,
		Status:    paymentmodel.PaymentTxnStatusPaid,
		NotifyURL: "http://localhost/notify",
		ExpireAt:  time.Now().Add(time.Hour),
	}
	require.NoError(t, db.Create(payment).Error)

	refund := &paymentmodel.RefundRecord{
		TenantID:            1,
		OrderID:             order.ID,
		PaymentID:           payment.ID,
		RefundNo:            "RFD-R128",
		RefundAmount:        100000,
		RefundReason:        "integration test",
		RefundType:          paymentmodel.RefundTypeFull,
		Status:              paymentmodel.RefundStatusApproved,
		ApprovalLevel:       "auto",
		PreviousOrderStatus: ordermodel.OrderStatusPaidFull,
	}
	require.NoError(t, db.Create(refund).Error)

	return 1, refund.ID
}

func TestRegisterAsynqHandlers(t *testing.T) {
	mux := asynq.NewServeMux()
	// Registration only; nil refund service is safe because handlers are not executed.
	RegisterAsynqHandlers(mux, nil, zap.NewNop())
	assert.NotNil(t, mux)
}

// TestRefundExecutionTask_HandleAsynq_EndToEnd verifies the Asynq refund execution
// task handler processes an approved refund record end-to-end (R128).
func TestRefundExecutionTask_HandleAsynq_EndToEnd(t *testing.T) {
	db := setupRefundTaskTestDB(t)
	tenantID, refundID := seedApprovedRefund(t, db)

	orderRepo := orderrepo.NewOrderRepository(db)
	payRepo := paymentrepo.NewPaymentRepository(db)
	gw := &fakeRefundGateway{channelRefundNo: "UP-R128"}
	refundSvc := orderservice.NewRefundService(orderRepo, payRepo, nil, gw, zap.NewNop())

	task := NewRefundExecutionTask(refundSvc, zap.NewNop())

	payload := orderservice.RefundExecutionPayload{
		TenantID: tenantID,
		RefundID: refundID,
	}
	data, err := json.Marshal(payload)
	require.NoError(t, err)

	asynqTask := asynq.NewTask(orderservice.RefundExecutionTaskType, data)
	require.NoError(t, task.HandleAsynq(context.Background(), asynqTask))

	record, err := payRepo.FindRefundByID(context.Background(), tenantID, refundID)
	require.NoError(t, err)
	assert.Equal(t, paymentmodel.RefundStatusSuccess, record.Status)
	assert.Equal(t, "UP-R128", record.ChannelRefundNo)

	order, err := orderRepo.FindByIDBasic(context.Background(), tenantID, record.OrderID)
	require.NoError(t, err)
	assert.Equal(t, ordermodel.OrderStatusRefunded, order.OrderStatus)
}
