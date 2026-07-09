package service

import (
	"context"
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

	ordermodel "github.com/travel-booking/server/internal/order/model"
	orderrepo "github.com/travel-booking/server/internal/order/repository"
	orderservice "github.com/travel-booking/server/internal/order/service"
	paymentmodel "github.com/travel-booking/server/internal/payment/model"
	paymentrepo "github.com/travel-booking/server/internal/payment/repository"
	productmodel "github.com/travel-booking/server/internal/product/model"
	productrepo "github.com/travel-booking/server/internal/product/repository"
	usermodel "github.com/travel-booking/server/internal/user/model"
)

func setupPartialRefundTestDB(t *testing.T) *gorm.DB {
	dbPath := fmt.Sprintf("%s%cpartial_refund_test_%d_%d.db", os.TempDir(), os.PathSeparator, time.Now().UnixNano(), rand.Int())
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
CREATE TABLE product (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL DEFAULT 1,
    product_no TEXT NOT NULL,
    product_name TEXT NOT NULL,
    category_id INTEGER NOT NULL,
    product_type TEXT NOT NULL DEFAULT 'group_tour',
    destination_country_id INTEGER,
    visa_info TEXT,
    international_flight_info TEXT,
    insurance_requirements TEXT,
    pre_trip_services TEXT,
    origin_city TEXT NOT NULL,
    destination_cities TEXT NOT NULL,
    destination_tags TEXT,
    days INTEGER NOT NULL,
    nights INTEGER NOT NULL,
    transport_mode TEXT,
    min_group_size INTEGER NOT NULL DEFAULT 2,
    max_group_size INTEGER NOT NULL DEFAULT 50,
    product_grade TEXT,
    cover_image TEXT,
    images TEXT,
    summary TEXT,
    description TEXT,
    fee_included TEXT,
    fee_excluded TEXT,
    booking_notes TEXT,
    status TEXT NOT NULL DEFAULT 'draft',
    reject_reason TEXT,
    supplier_id INTEGER,
    commission_rate REAL DEFAULT 0,
    view_count INTEGER NOT NULL DEFAULT 0,
    order_count INTEGER NOT NULL DEFAULT 0,
    satisfaction_rate REAL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE category (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL DEFAULT 1,
    code TEXT NOT NULL DEFAULT '',
    name TEXT NOT NULL,
    parent_id INTEGER,
    icon_url TEXT,
    sort_order INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'active',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE country (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name_cn TEXT,
    name_en TEXT,
    continent TEXT,
    visa_type TEXT,
    passport_validity_months INTEGER,
    status TEXT NOT NULL DEFAULT 'active',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE itinerary (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    product_id INTEGER NOT NULL,
    day_no INTEGER NOT NULL,
    title TEXT NOT NULL,
    description TEXT,
    meals TEXT,
    hotel TEXT,
    transport TEXT,
    spots TEXT,
    images TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE departure_date (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    product_id INTEGER NOT NULL,
    departure_date DATETIME NOT NULL,
    return_date DATETIME NOT NULL,
    adult_price INTEGER NOT NULL,
    child_price INTEGER NOT NULL DEFAULT 0,
    infant_price INTEGER NOT NULL DEFAULT 0,
    single_supplement INTEGER NOT NULL DEFAULT 0,
    total_stock INTEGER NOT NULL,
    sold_count INTEGER NOT NULL DEFAULT 0,
    locked_count INTEGER NOT NULL DEFAULT 0,
    cutoff_days INTEGER NOT NULL DEFAULT 1,
    status TEXT NOT NULL DEFAULT 'open',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE main_order (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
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

func seedPartialRefundOrder(t *testing.T, db *gorm.DB) (orderNo string, userID int64) {
	user := &usermodel.UserAccount{Phone: "13800000000", PhoneHash: "h1", Nickname: "u1", RealNameStatus: usermodel.RNStatusVerified}
	require.NoError(t, db.Create(user).Error)
	userID = user.ID

	category := &productmodel.Category{Name: "Tour"}
	require.NoError(t, db.Create(category).Error)

	product := &productmodel.Product{TenantID: 1, ProductNo: "P1", ProductName: "Test", CategoryID: category.ID, ProductType: productmodel.ProductTypeGroupTour, OriginCity: "BJ", DestinationCities: []byte("[]"), Days: 5, Nights: 4}
	require.NoError(t, db.Create(product).Error)

	departure := &productmodel.DepartureDate{ProductID: product.ID, DepartureDate: time.Now().Add(30 * 24 * time.Hour), ReturnDate: time.Now().Add(35 * 24 * time.Hour), AdultPrice: 100000, TotalStock: 10}
	require.NoError(t, db.Create(departure).Error)

	order := &ordermodel.MainOrder{TenantID: 1, OrderNo: "ORD-002", UserID: userID, ProductID: product.ID, DepartureID: departure.ID, OrderStatus: ordermodel.OrderStatusPaidFull, PaymentStatus: ordermodel.PaymentStatusPaid, TotalAmount: 100000, PayableAmount: 100000, AdultCount: 1, ContactName: "c", ContactPhone: "13800000000"}
	require.NoError(t, db.Create(order).Error)

	payment := &paymentmodel.PaymentTransaction{TenantID: 1, OrderID: order.ID, PaymentNo: "PAY-002", Channel: "alipay", Method: "pc", Amount: 100000, Status: paymentmodel.PaymentTxnStatusPaid, NotifyURL: "http://localhost/notify", ExpireAt: time.Now().Add(time.Hour)}
	require.NoError(t, db.Create(payment).Error)

	return order.OrderNo, userID
}

func TestPartialRefundService_CreatePartialRefund_Success(t *testing.T) {
	db := setupPartialRefundTestDB(t)
	orderNo, userID := seedPartialRefundOrder(t, db)

	orderRepo := orderrepo.NewOrderRepository(db)
	payRepo := paymentrepo.NewPaymentRepository(db)
	prodRepo := productrepo.NewProductRepository(db)
	refundSvc := orderservice.NewRefundService(orderRepo, payRepo, prodRepo, nil, zap.NewNop())
	svc := NewPartialRefundService(orderRepo, payRepo, refundSvc, zap.NewNop())

	res, err := svc.CreatePartialRefund(context.Background(), 1, userID, orderNo, 5000, "partial refund", "user_request", nil)
	require.NoError(t, err)
	assert.Equal(t, int64(5000), res.RefundAmount)
	assert.Equal(t, int64(95000), res.RemainingPaid)
	assert.Equal(t, paymentmodel.RefundStatusPending, res.Status)

	order, err := orderRepo.FindByOrderNo(context.Background(), 1, orderNo)
	require.NoError(t, err)
	assert.Equal(t, ordermodel.OrderStatusRefunding, order.OrderStatus)
}

func TestPartialRefundService_CreatePartialRefund_ExceedsLimit(t *testing.T) {
	db := setupPartialRefundTestDB(t)
	orderNo, userID := seedPartialRefundOrder(t, db)

	orderRepo := orderrepo.NewOrderRepository(db)
	payRepo := paymentrepo.NewPaymentRepository(db)
	prodRepo := productrepo.NewProductRepository(db)
	refundSvc := orderservice.NewRefundService(orderRepo, payRepo, prodRepo, nil, zap.NewNop())
	svc := NewPartialRefundService(orderRepo, payRepo, refundSvc, zap.NewNop())

	_, err := svc.CreatePartialRefund(context.Background(), 1, userID, orderNo, 100001, "too much", "user_request", nil)
	require.ErrorIs(t, err, ErrPartialRefundLimitExceeded)
}

func TestPartialRefundService_GetRefundPreview(t *testing.T) {
	db := setupPartialRefundTestDB(t)
	orderNo, userID := seedPartialRefundOrder(t, db)

	orderRepo := orderrepo.NewOrderRepository(db)
	payRepo := paymentrepo.NewPaymentRepository(db)
	prodRepo := productrepo.NewProductRepository(db)
	refundSvc := orderservice.NewRefundService(orderRepo, payRepo, prodRepo, nil, zap.NewNop())
	svc := NewPartialRefundService(orderRepo, payRepo, refundSvc, zap.NewNop())

	preview, err := svc.GetRefundPreview(context.Background(), 1, userID, orderNo)
	require.NoError(t, err)
	assert.Equal(t, int64(100000), preview.TotalPaid)
	assert.Equal(t, int64(100000), preview.MaxRefundable)
}
