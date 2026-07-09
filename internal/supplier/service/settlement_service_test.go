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

	ordermodel "github.com/travel-booking/server/internal/order/model"
	orderrepo "github.com/travel-booking/server/internal/order/repository"
	paymentmodel "github.com/travel-booking/server/internal/payment/model"
	paymentrepo "github.com/travel-booking/server/internal/payment/repository"
	"github.com/travel-booking/server/internal/supplier/model"
	"github.com/travel-booking/server/internal/supplier/repository"
)

func setupSettlementTestDB(t *testing.T) *gorm.DB {
	dsn := fmt.Sprintf("file:mem-%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	schema := `
CREATE TABLE supplier (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    supplier_no TEXT NOT NULL,
    company_name TEXT NOT NULL,
    unified_social_credit_code TEXT NOT NULL,
    registered_address TEXT NOT NULL,
    registered_capital REAL,
    establishment_date DATETIME,
    business_license_url TEXT NOT NULL,
    legal_person_name TEXT NOT NULL,
    legal_person_id_card TEXT NOT NULL,
    business_scope TEXT NOT NULL,
    travel_license_no TEXT,
    travel_license_url TEXT,
    contact_name TEXT NOT NULL,
    contact_phone TEXT NOT NULL,
    contact_email TEXT,
    finance_contact_name TEXT,
    finance_contact_phone TEXT,
    bank_name TEXT,
    bank_account_name TEXT,
    bank_account_number TEXT,
    commission_rate REAL,
    settlement_cycle TEXT NOT NULL DEFAULT 'monthly',
    settlement_day INTEGER,
    rating_score REAL,
    status TEXT NOT NULL DEFAULT 'pending',
    application_no TEXT NOT NULL,
    applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    audit_deadline DATETIME,
    approved_at DATETIME,
    contract_deadline DATETIME,
    contract_signed_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE main_order (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    order_no TEXT NOT NULL,
    user_id INTEGER NOT NULL,
    product_id INTEGER NOT NULL,
    departure_id INTEGER NOT NULL,
    cruise_sailing_id INTEGER,
    cruise_cabin_category_id INTEGER,
    order_status TEXT NOT NULL DEFAULT 'pending_pay',
    payment_status TEXT NOT NULL DEFAULT 'unpaid',
    total_amount INTEGER NOT NULL DEFAULT 0,
    discount_amount INTEGER NOT NULL DEFAULT 0,
    payable_amount INTEGER NOT NULL DEFAULT 0,
    adult_count INTEGER NOT NULL DEFAULT 1,
    child_count INTEGER NOT NULL DEFAULT 0,
    infant_count INTEGER NOT NULL DEFAULT 0,
    single_supplement_amount INTEGER NOT NULL DEFAULT 0,
    addon_amount INTEGER NOT NULL DEFAULT 0,
    contact_name TEXT NOT NULL DEFAULT '',
    contact_phone TEXT NOT NULL DEFAULT '',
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

CREATE TABLE sub_order (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    main_order_id INTEGER NOT NULL,
    sub_order_no TEXT NOT NULL,
    resource_type TEXT NOT NULL,
    resource_id INTEGER,
    resource_name TEXT NOT NULL,
    supplier_id INTEGER,
    status TEXT NOT NULL DEFAULT 'pending',
    amount INTEGER NOT NULL DEFAULT 0,
    commission_rate REAL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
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

CREATE TABLE order_traveller (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    order_id INTEGER NOT NULL,
    real_name TEXT NOT NULL,
    id_card_no TEXT NOT NULL,
    phone TEXT,
    birth_date DATETIME,
    gender TEXT,
    is_child INTEGER NOT NULL DEFAULT 0,
    is_infant INTEGER NOT NULL DEFAULT 0,
    linked_adult_id INTEGER,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE refund_record (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL DEFAULT 1,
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

CREATE TABLE settlement_statement (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    settlement_no TEXT NOT NULL,
    supplier_id INTEGER NOT NULL,
    period_start DATE NOT NULL,
    period_end DATE NOT NULL,
    order_count INTEGER NOT NULL DEFAULT 0,
    order_total_amount INTEGER NOT NULL DEFAULT 0,
    refund_amount INTEGER NOT NULL DEFAULT 0,
    platform_commission INTEGER NOT NULL DEFAULT 0,
    refund_commission_deduct INTEGER NOT NULL DEFAULT 0,
    payable_amount INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'pending',
    review_deadline DATETIME,
    supplier_confirmed_at DATETIME,
    dispute_reason TEXT,
    approved_by INTEGER,
    approved_at DATETIME,
    paid_at DATETIME,
    payment_voucher_url TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	require.NoError(t, db.Exec(schema).Error)
	return db
}

func newSettlementService(db *gorm.DB) *SettlementService {
	return NewSettlementService(
		repository.NewSettlementRepository(db),
		repository.NewSupplierRepository(db),
		orderrepo.NewOrderRepository(db),
		paymentrepo.NewPaymentRepository(db),
		db,
		zap.NewNop(),
	)
}

func ptrFloat64(v float64) *float64 { return &v }

func seedSupplier(t *testing.T, db *gorm.DB, commissionRate float64) int64 {
	supplier := &model.Supplier{
		TenantID:                1,
		SupplierNo:              "SUP-001",
		CompanyName:             "Test Supplier",
		UnifiedSocialCreditCode: "91110000MA12345678",
		RegisteredAddress:       "Beijing",
		BusinessLicenseURL:      "https://example.com/license",
		LegalPersonName:         "Alice",
		LegalPersonIDCard:       "id",
		BusinessScope:           "travel",
		ContactName:             "Bob",
		ContactPhone:            "13800000000",
		Status:                  model.SupplierStatusActive,
		ApplicationNo:           "APP-001",
		AppliedAt:               time.Now(),
		CommissionRate:          ptrFloat64(commissionRate),
	}
	require.NoError(t, db.Create(supplier).Error)
	return supplier.ID
}

func seedPaidOrderWithSubOrder(t *testing.T, db *gorm.DB, supplierID int64, amount int64, createdAt time.Time) int64 {
	order := &ordermodel.MainOrder{
		TenantID:      1,
		OrderNo:       fmt.Sprintf("ORD-%d", time.Now().UnixNano()),
		UserID:        1,
		ProductID:     1,
		DepartureID:   1,
		OrderStatus:   ordermodel.OrderStatusPaidFull,
		PaymentStatus: ordermodel.PaymentStatusPaid,
		TotalAmount:   amount,
		PayableAmount: amount,
		AdultCount:    1,
		ContactName:   "C",
		ContactPhone:  "13800000000",
		CreatedAt:     createdAt,
	}
	require.NoError(t, db.Create(order).Error)

	subOrder := &ordermodel.SubOrder{
		TenantID:     1,
		MainOrderID:  order.ID,
		SubOrderNo:   fmt.Sprintf("SUB-%d", time.Now().UnixNano()),
		ResourceType: "service",
		ResourceName: "Insurance",
		SupplierID:   &supplierID,
		Status:       "paid",
		Amount:       amount,
		CreatedAt:    createdAt,
	}
	require.NoError(t, db.Create(subOrder).Error)
	return order.ID
}

func seedRefund(t *testing.T, db *gorm.DB, orderID int64, amount int64, createdAt time.Time) {
	refund := &paymentmodel.RefundRecord{
		TenantID:      1,
		OrderID:       orderID,
		PaymentID:     1,
		RefundNo:      fmt.Sprintf("REF-%d", time.Now().UnixNano()),
		RefundAmount:  amount,
		RefundReason:  "user request",
		RefundType:    paymentmodel.RefundTypePartial,
		Status:        paymentmodel.RefundStatusSuccess,
		ApprovalLevel: "operator",
		CreatedAt:     createdAt,
	}
	require.NoError(t, db.Create(refund).Error)
}

func TestSettlementService_GenerateSettlement_AggregatesRealData(t *testing.T) {
	db := setupSettlementTestDB(t)
	svc := newSettlementService(db)

	supplierID := seedSupplier(t, db, 10.0)
	now := time.Now()
	orderID := seedPaidOrderWithSubOrder(t, db, supplierID, 100000, now)
	seedRefund(t, db, orderID, 20000, now)

	periodStart := now.Add(-24 * time.Hour)
	periodEnd := now.Add(24 * time.Hour)
	res, err := svc.GenerateSettlement(GenerateSettlementRequest{
		TenantID:    1,
		SupplierID:  supplierID,
		PeriodStart: periodStart,
		PeriodEnd:   periodEnd,
	})
	require.NoError(t, err)
	require.NotNil(t, res)
	assert.NotEmpty(t, res.SettlementNo)
	assert.Equal(t, 1, res.OrderCount)
	assert.Equal(t, int64(100000), res.TotalAmount)
	assert.Equal(t, int64(72000), res.PayableAmount)

	settlementRepo := repository.NewSettlementRepository(db)
	settlement, err := settlementRepo.FindBySettlementNo(res.SettlementNo)
	require.NoError(t, err)
	assert.Equal(t, 1, settlement.OrderCount)
	assert.Equal(t, int64(100000), settlement.OrderTotalAmount)
	assert.Equal(t, int64(20000), settlement.RefundAmount)
	assert.Equal(t, int64(10000), settlement.PlatformCommission)
	assert.Equal(t, int64(2000), settlement.RefundCommissionDeduct)
	assert.Equal(t, int64(72000), settlement.PayableAmount)
	assert.Equal(t, model.SettlementStatusPending, settlement.Status)
}

func TestSettlementService_GenerateSettlement_NoOrders(t *testing.T) {
	db := setupSettlementTestDB(t)
	svc := newSettlementService(db)

	supplierID := seedSupplier(t, db, 10.0)
	now := time.Now()
	res, err := svc.GenerateSettlement(GenerateSettlementRequest{
		TenantID:    1,
		SupplierID:  supplierID,
		PeriodStart: now.Add(-24 * time.Hour),
		PeriodEnd:   now.Add(24 * time.Hour),
	})
	require.NoError(t, err)
	require.NotNil(t, res)
	assert.Equal(t, 0, res.OrderCount)
	assert.Equal(t, int64(0), res.TotalAmount)
	assert.Equal(t, int64(0), res.PayableAmount)
}

func TestSettlementService_GenerateSettlement_SetsReviewDeadline(t *testing.T) {
	db := setupSettlementTestDB(t)
	svc := newSettlementService(db)

	supplierID := seedSupplier(t, db, 0.0)
	now := time.Now()
	seedPaidOrderWithSubOrder(t, db, supplierID, 100000, now)

	res, err := svc.GenerateSettlement(GenerateSettlementRequest{
		TenantID:    1,
		SupplierID:  supplierID,
		PeriodStart: now.Add(-24 * time.Hour),
		PeriodEnd:   now.Add(24 * time.Hour),
	})
	require.NoError(t, err)

	settlementRepo := repository.NewSettlementRepository(db)
	settlement, err := settlementRepo.FindBySettlementNo(res.SettlementNo)
	require.NoError(t, err)
	assert.NotNil(t, settlement.ReviewDeadline)
	assert.WithinDuration(t, time.Now().Add(7*24*time.Hour), *settlement.ReviewDeadline, 5*time.Second)
}

func TestSettlementService_ApprovePayment_TieredApproval(t *testing.T) {
	db := setupSettlementTestDB(t)
	svc := newSettlementService(db)
	settlementRepo := repository.NewSettlementRepository(db)

	now := time.Now()
	periodStart := now.Add(-24 * time.Hour)
	periodEnd := now.Add(24 * time.Hour)

	// Helper to generate a settlement with a specific order amount.
	makeSettlement := func(amount int64) int64 {
		supplierID := seedSupplier(t, db, 0.0)
		seedPaidOrderWithSubOrder(t, db, supplierID, amount, now)
		res, err := svc.GenerateSettlement(GenerateSettlementRequest{
			TenantID: 1, SupplierID: supplierID, PeriodStart: periodStart, PeriodEnd: periodEnd,
		})
		require.NoError(t, err)
		var s model.SettlementStatement
		require.NoError(t, db.Where("settlement_no = ?", res.SettlementNo).First(&s).Error)
		require.NoError(t, settlementRepo.UpdateStatus(1, s.ID, model.SettlementStatusConfirmed))
		return s.ID
	}

	idLow := makeSettlement(500000)   // 5000 yuan
	idMid := makeSettlement(1500000)  // 15000 yuan
	idHigh := makeSettlement(6000000) // 60000 yuan

	// Low amount: any role approves.
	require.NoError(t, svc.ApprovePayment(1, idLow, 1, "operator"))

	// Mid amount: operator should be rejected.
	err := svc.ApprovePayment(1, idMid, 2, "operator")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "finance")
	require.NoError(t, svc.ApprovePayment(1, idMid, 2, ApproverRoleFinance))
	// Director can also approve a fresh mid settlement.
	idMidDirector := makeSettlement(1500000)
	require.NoError(t, svc.ApprovePayment(1, idMidDirector, 3, ApproverRoleDirector))

	// High amount: finance should be rejected.
	err = svc.ApprovePayment(1, idHigh, 4, ApproverRoleFinance)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "director")
	require.NoError(t, svc.ApprovePayment(1, idHigh, 5, ApproverRoleDirector))
}

func TestSettlementService_ExecutePayment_RequiresApproval(t *testing.T) {
	db := setupSettlementTestDB(t)
	svc := newSettlementService(db)
	settlementRepo := repository.NewSettlementRepository(db)

	supplierID := seedSupplier(t, db, 0.0)
	now := time.Now()
	seedPaidOrderWithSubOrder(t, db, supplierID, 100000, now)
	res, err := svc.GenerateSettlement(GenerateSettlementRequest{
		TenantID: 1, SupplierID: supplierID,
		PeriodStart: now.Add(-24 * time.Hour), PeriodEnd: now.Add(24 * time.Hour),
	})
	require.NoError(t, err)
	var s model.SettlementStatement
	require.NoError(t, db.Where("settlement_no = ?", res.SettlementNo).First(&s).Error)
	require.NoError(t, settlementRepo.UpdateStatus(1, s.ID, model.SettlementStatusConfirmed))

	// Cannot execute without approval.
	err = svc.ExecutePayment(1, s.ID, "https://voucher.example.com/1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "approved")
}

func TestSettlementService_ExecutePayment_Success(t *testing.T) {
	db := setupSettlementTestDB(t)
	svc := newSettlementService(db)
	settlementRepo := repository.NewSettlementRepository(db)

	supplierID := seedSupplier(t, db, 0.0)
	now := time.Now()
	seedPaidOrderWithSubOrder(t, db, supplierID, 100000, now)
	res, err := svc.GenerateSettlement(GenerateSettlementRequest{
		TenantID: 1, SupplierID: supplierID,
		PeriodStart: now.Add(-24 * time.Hour), PeriodEnd: now.Add(24 * time.Hour),
	})
	require.NoError(t, err)
	var s model.SettlementStatement
	require.NoError(t, db.Where("settlement_no = ?", res.SettlementNo).First(&s).Error)
	require.NoError(t, settlementRepo.UpdateStatus(1, s.ID, model.SettlementStatusConfirmed))

	require.NoError(t, svc.ApprovePayment(1, s.ID, 1, ApproverRoleFinance))
	require.NoError(t, svc.ExecutePayment(1, s.ID, "https://voucher.example.com/1"))

	updated, err := settlementRepo.FindByID(1, s.ID)
	require.NoError(t, err)
	assert.Equal(t, model.SettlementStatusPaid, updated.Status)
	assert.NotNil(t, updated.PaidAt)
	assert.Equal(t, "https://voucher.example.com/1", updated.PaymentVoucherURL)
}

func TestSettlementService_ArchiveSettlement(t *testing.T) {
	db := setupSettlementTestDB(t)
	svc := newSettlementService(db)
	settlementRepo := repository.NewSettlementRepository(db)

	supplierID := seedSupplier(t, db, 0.0)
	now := time.Now()
	seedPaidOrderWithSubOrder(t, db, supplierID, 100000, now)
	res, err := svc.GenerateSettlement(GenerateSettlementRequest{
		TenantID: 1, SupplierID: supplierID,
		PeriodStart: now.Add(-24 * time.Hour), PeriodEnd: now.Add(24 * time.Hour),
	})
	require.NoError(t, err)
	var s model.SettlementStatement
	require.NoError(t, db.Where("settlement_no = ?", res.SettlementNo).First(&s).Error)
	require.NoError(t, settlementRepo.UpdateStatus(1, s.ID, model.SettlementStatusConfirmed))

	require.NoError(t, svc.ApprovePayment(1, s.ID, 1, ApproverRoleFinance))
	require.NoError(t, svc.ExecutePayment(1, s.ID, "https://voucher.example.com/1"))
	require.NoError(t, svc.ArchiveSettlement(1, s.ID))

	updated, err := settlementRepo.FindByID(1, s.ID)
	require.NoError(t, err)
	assert.Equal(t, model.SettlementStatusArchived, updated.Status)
}
