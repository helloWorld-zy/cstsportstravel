package handler

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/admin/model"
	"github.com/travel-booking/server/internal/admin/service"
	"github.com/travel-booking/server/internal/common/response"
	ordermodel "github.com/travel-booking/server/internal/order/model"
	orderrepo "github.com/travel-booking/server/internal/order/repository"
	paymentmodel "github.com/travel-booking/server/internal/payment/model"
	productmodel "github.com/travel-booking/server/internal/product/model"
)

func newAdminOrderTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	uniq := make([]byte, 8)
	_, err := rand.Read(uniq)
	require.NoError(t, err)

	dsn := fmt.Sprintf("file:mem-order-%s-%d?mode=memory&cache=shared",
		hex.EncodeToString(uniq), time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	schema := `
CREATE TABLE product (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL DEFAULT 1,
    product_no TEXT NOT NULL,
    product_name TEXT NOT NULL,
    category_id INTEGER NOT NULL DEFAULT 1,
    product_type TEXT NOT NULL DEFAULT 'group_tour',
    destination_country_id INTEGER,
    visa_info TEXT,
    international_flight_info TEXT,
    insurance_requirements TEXT,
    pre_trip_services TEXT,
    origin_city TEXT NOT NULL DEFAULT '',
    destination_cities TEXT NOT NULL DEFAULT '',
    destination_tags TEXT,
    days INTEGER NOT NULL DEFAULT 1,
    nights INTEGER NOT NULL DEFAULT 1,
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
    status TEXT NOT NULL DEFAULT 'approved',
    reject_reason TEXT,
    supplier_id INTEGER,
    commission_rate REAL DEFAULT 0,
    view_count INTEGER NOT NULL DEFAULT 0,
    order_count INTEGER NOT NULL DEFAULT 0,
    satisfaction_rate REAL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE main_order (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL DEFAULT 1,
    order_no TEXT NOT NULL UNIQUE,
    user_id INTEGER NOT NULL,
    product_id INTEGER NOT NULL,
    departure_id INTEGER NOT NULL DEFAULT 0,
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
CREATE TABLE refund_record (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL DEFAULT 1,
    order_id INTEGER NOT NULL,
    payment_id INTEGER NOT NULL DEFAULT 1,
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
CREATE TABLE audit_log (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    operator_id INTEGER,
    operator_type TEXT NOT NULL,
    action TEXT NOT NULL,
    target_type TEXT NOT NULL,
    target_id INTEGER,
    detail TEXT,
    ip_address TEXT,
    user_agent TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	sqlDB, err := db.DB()
	require.NoError(t, err)
	_, err = sqlDB.Exec(schema)
	require.NoError(t, err)
	return db
}

func TestAdminOrderHandler_ListOrders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newAdminOrderTestDB(t)

	// Seed product and order
	product := &productmodel.Product{
		ProductNo:         "P001",
		ProductName:       "云南5日游",
		CategoryID:        1,
		ProductType:       "group_tour",
		OriginCity:        "上海",
		DestinationCities: []byte(`["丽江"]`),
		Days:              5,
		Nights:            4,
		Status:            productmodel.ProductStatusApproved,
	}
	require.NoError(t, db.Create(product).Error)

	order := &ordermodel.MainOrder{
		OrderNo:       "O001",
		UserID:        1,
		ProductID:     product.ID,
		OrderStatus:   ordermodel.OrderStatusPaidFull,
		PaymentStatus: ordermodel.PaymentStatusPaid,
		TotalAmount:   100000,
		PayableAmount: 100000,
		AdultCount:    2,
		ContactName:   "张三",
		ContactPhone:  "13800138000",
		Channel:       "web",
	}
	require.NoError(t, db.Create(order).Error)

	orderSvc := service.NewAdminOrderService(db, zap.NewNop())
	refundSvc := service.NewAdminRefundReviewService(db, orderrepo.NewOrderRepository(db), zap.NewNop())
	handler := NewAdminOrderHandler(orderSvc, refundSvc, nil, zap.NewNop())

	router := gin.New()
	router.GET("/api/v1/admin/orders", func(c *gin.Context) {
		c.Set("roles", []string{"admin"})
		handler.ListOrders(c)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/orders?page=1&page_size=10", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp struct {
		Code int `json:"code"`
		Data struct {
			Items []struct {
				OrderNo     string `json:"order_no"`
				ProductName string `json:"product_name"`
			} `json:"items"`
			Total int64 `json:"total"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 0, resp.Code)
	assert.Equal(t, int64(1), resp.Data.Total)
	assert.Len(t, resp.Data.Items, 1)
	assert.Equal(t, "O001", resp.Data.Items[0].OrderNo)
	assert.Equal(t, "云南5日游", resp.Data.Items[0].ProductName)
}

func TestAdminOrderHandler_ApproveRefund(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newAdminOrderTestDB(t)

	order := &ordermodel.MainOrder{
		OrderNo:       "O002",
		UserID:        1,
		ProductID:     1,
		OrderStatus:   ordermodel.OrderStatusRefunding,
		PaymentStatus: ordermodel.PaymentStatusPaid,
		TotalAmount:   50000,
		PayableAmount: 50000,
		AdultCount:    1,
		ContactName:   "李四",
		ContactPhone:  "13900139000",
		Channel:       "web",
	}
	require.NoError(t, db.Create(order).Error)

	refund := &paymentmodel.RefundRecord{
		OrderID:       order.ID,
		PaymentID:     1,
		RefundNo:      "R001",
		RefundAmount:  50000,
		RefundReason:  "customer request",
		RefundType:    paymentmodel.RefundTypeFull,
		Status:        paymentmodel.RefundStatusPending,
		ApprovalLevel: paymentmodel.ApprovalLevelOperator,
	}
	require.NoError(t, db.Create(refund).Error)

	orderSvc := service.NewAdminOrderService(db, zap.NewNop())
	refundSvc := service.NewAdminRefundReviewService(db, orderrepo.NewOrderRepository(db), zap.NewNop())
	handler := NewAdminOrderHandler(orderSvc, refundSvc, nil, zap.NewNop())

	router := gin.New()
	router.PUT("/api/v1/admin/refunds/:id/approve", func(c *gin.Context) {
		c.Set("user_id", int64(1))
		c.Set("roles", []string{"admin"})
		c.Set("supplier_id", int64(0))
		handler.ApproveRefund(c)
	})

	reqBody, err := json.Marshal(service.ApproveRefundRequest{Note: "approved"})
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/admin/refunds/%d/approve", refund.ID), bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	var resp struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 0, resp.Code)
	assert.Equal(t, "refund approved", resp.Message)
}

func TestAdminOrderHandler_ApproveRefund_AuditLogCreated(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newAdminOrderTestDB(t)

	order := &ordermodel.MainOrder{
		OrderNo:       "O003",
		UserID:        1,
		ProductID:     1,
		OrderStatus:   ordermodel.OrderStatusRefunding,
		PaymentStatus: ordermodel.PaymentStatusPaid,
		TotalAmount:   30000,
		PayableAmount: 30000,
		AdultCount:    1,
		ContactName:   "王五",
		ContactPhone:  "13700137000",
		Channel:       "web",
	}
	require.NoError(t, db.Create(order).Error)

	refund := &paymentmodel.RefundRecord{
		OrderID:       order.ID,
		PaymentID:     1,
		RefundNo:      "R002",
		RefundAmount:  30000,
		RefundReason:  "test",
		RefundType:    paymentmodel.RefundTypeFull,
		Status:        paymentmodel.RefundStatusPending,
		ApprovalLevel: paymentmodel.ApprovalLevelOperator,
	}
	require.NoError(t, db.Create(refund).Error)

	orderSvc := service.NewAdminOrderService(db, zap.NewNop())
	refundSvc := service.NewAdminRefundReviewService(db, orderrepo.NewOrderRepository(db), zap.NewNop())
	handler := NewAdminOrderHandler(orderSvc, refundSvc, nil, zap.NewNop())

	router := gin.New()
	router.PUT("/api/v1/admin/refunds/:id/approve", func(c *gin.Context) {
		c.Set("user_id", int64(2))
		c.Set("roles", []string{"admin"})
		c.Set("supplier_id", int64(0))
		handler.ApproveRefund(c)
	})

	req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/admin/refunds/%d/approve", refund.ID), bytes.NewReader([]byte("{}")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	var logs []model.AuditLog
	require.NoError(t, db.Where("target_type = ? AND target_id = ?", "refund", refund.ID).Find(&logs).Error)
	require.Len(t, logs, 1)
	assert.Equal(t, "refund_approved", logs[0].Action)
	assert.Equal(t, int64(2), *logs[0].OperatorID)
}

func TestAdminOrderHandler_ApproveRefund_MalformedBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newAdminOrderTestDB(t)

	order := &ordermodel.MainOrder{
		OrderNo:       "O004",
		UserID:        1,
		ProductID:     1,
		OrderStatus:   ordermodel.OrderStatusRefunding,
		PaymentStatus: ordermodel.PaymentStatusPaid,
		TotalAmount:   10000,
		PayableAmount: 10000,
		AdultCount:    1,
		ContactName:   "赵六",
		ContactPhone:  "13600136000",
		Channel:       "web",
	}
	require.NoError(t, db.Create(order).Error)

	refund := &paymentmodel.RefundRecord{
		OrderID:       order.ID,
		PaymentID:     1,
		RefundNo:      "R003",
		RefundAmount:  10000,
		RefundReason:  "test",
		RefundType:    paymentmodel.RefundTypeFull,
		Status:        paymentmodel.RefundStatusPending,
		ApprovalLevel: paymentmodel.ApprovalLevelOperator,
	}
	require.NoError(t, db.Create(refund).Error)

	orderSvc := service.NewAdminOrderService(db, zap.NewNop())
	refundSvc := service.NewAdminRefundReviewService(db, orderrepo.NewOrderRepository(db), zap.NewNop())
	handler := NewAdminOrderHandler(orderSvc, refundSvc, nil, zap.NewNop())

	router := gin.New()
	router.PUT("/api/v1/admin/refunds/:id/approve", func(c *gin.Context) {
		c.Set("user_id", int64(1))
		c.Set("roles", []string{"admin"})
		c.Set("supplier_id", int64(0))
		handler.ApproveRefund(c)
	})

	req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/admin/refunds/%d/approve", refund.ID), bytes.NewReader([]byte("{not json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusBadRequest, w.Code)

	var resp struct {
		Code int `json:"code"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, response.CodeBadRequest, resp.Code)
}

func TestAdminOrderHandler_ListOrders_ProductTypeFilter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newAdminOrderTestDB(t)

	product := &productmodel.Product{
		ProductNo:         "P002",
		ProductName:       "出境7日游",
		CategoryID:        2,
		ProductType:       "outbound",
		OriginCity:        "北京",
		DestinationCities: []byte(`["曼谷"]`),
		Days:              7,
		Nights:            6,
		Status:            productmodel.ProductStatusApproved,
	}
	require.NoError(t, db.Create(product).Error)

	order := &ordermodel.MainOrder{
		OrderNo:       "O005",
		UserID:        1,
		ProductID:     product.ID,
		OrderStatus:   ordermodel.OrderStatusPaidFull,
		PaymentStatus: ordermodel.PaymentStatusPaid,
		TotalAmount:   200000,
		PayableAmount: 200000,
		AdultCount:    2,
		ContactName:   "孙七",
		ContactPhone:  "13500135000",
		Channel:       "web",
	}
	require.NoError(t, db.Create(order).Error)

	orderSvc := service.NewAdminOrderService(db, zap.NewNop())
	refundSvc := service.NewAdminRefundReviewService(db, orderrepo.NewOrderRepository(db), zap.NewNop())
	handler := NewAdminOrderHandler(orderSvc, refundSvc, nil, zap.NewNop())

	router := gin.New()
	router.GET("/api/v1/admin/orders", func(c *gin.Context) {
		c.Set("roles", []string{"admin"})
		handler.ListOrders(c)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/orders?product_type=outbound&page=1&page_size=10", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	var resp struct {
		Code int `json:"code"`
		Data struct {
			Items []struct {
				OrderNo     string `json:"order_no"`
				ProductName string `json:"product_name"`
			} `json:"items"`
			Total int64 `json:"total"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 0, resp.Code)
	assert.Equal(t, int64(1), resp.Data.Total)
	assert.Len(t, resp.Data.Items, 1)
	assert.Equal(t, "O005", resp.Data.Items[0].OrderNo)
	assert.Equal(t, "出境7日游", resp.Data.Items[0].ProductName)
}

