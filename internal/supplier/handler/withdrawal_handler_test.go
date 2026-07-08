package handler

import (
	"bytes"
	"context"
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

	"github.com/travel-booking/server/internal/shared/middleware"
	"github.com/travel-booking/server/internal/supplier/model"
	"github.com/travel-booking/server/internal/supplier/repository"
)

func setupSupplierTestDB(t *testing.T) *gorm.DB {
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
    registered_capital DECIMAL(15,2),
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
    commission_rate DECIMAL(5,2),
    settlement_cycle TEXT NOT NULL DEFAULT 'monthly',
    settlement_day INTEGER,
    rating_score DECIMAL(3,1),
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
`
	require.NoError(t, db.Exec(schema).Error)
	return db
}

func seedActiveSupplier(t *testing.T, db *gorm.DB, tenantID, supplierID int64) {
	supplier := &model.Supplier{
		ID:                       supplierID,
		TenantID:                 tenantID,
		SupplierNo:               "SUP-001",
		CompanyName:              "Test Supplier",
		UnifiedSocialCreditCode: "91110000MA12345678",
		RegisteredAddress:        "Beijing",
		BusinessLicenseURL:       "https://example.com/license",
		LegalPersonName:          "Alice",
		LegalPersonIDCard:        "id",
		BusinessScope:            "travel",
		ContactName:              "Bob",
		ContactPhone:             "13800000000",
		Status:                   model.SupplierStatusActive,
		ApplicationNo:            "APP-001",
		AppliedAt:                time.Now(),
	}
	require.NoError(t, db.Create(supplier).Error)
}

type mockWithdrawalService struct {
	applyResult *model.SupplierWithdrawal
	applyErr    error
	listItems   []model.SupplierWithdrawal
	listTotal   int64
	listErr     error
}

func (m *mockWithdrawalService) ApplyWithdrawal(ctx context.Context, tenantID, supplierID, bankAccountID, amountCents int64) (*model.SupplierWithdrawal, error) {
	return m.applyResult, m.applyErr
}

func (m *mockWithdrawalService) ListWithdrawals(tenantID, supplierID int64, status string, page, pageSize int) ([]model.SupplierWithdrawal, int64, error) {
	return m.listItems, m.listTotal, m.listErr
}

func newWithdrawalTestContext(tenantID, supplierID int64) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/supplier/withdrawals", nil)
	c.Set(middleware.ContextKeyTenantID, tenantID)
	c.Set(middleware.ContextKeySupplierID, supplierID)
	c.Set("trace_id", "test-trace")
	return c, w
}

func TestWithdrawalHandler_ApplyWithdrawal_Success(t *testing.T) {
	db := setupSupplierTestDB(t)
	seedActiveSupplier(t, db, 1, 100)

	svc := &mockWithdrawalService{
		applyResult: &model.SupplierWithdrawal{
			WithdrawalNo: "WDR-20260708-0001",
			Amount:     5000,
			Status:     model.WithdrawalStatusPending,
		},
	}
	handler := NewWithdrawalHandler(repository.NewSupplierRepository(db), svc, zap.NewNop())

	body, _ := json.Marshal(map[string]interface{}{
		"amount":        50.0,
		"bankAccountId": 1,
	})
	c, w := newWithdrawalTestContext(1, 100)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/supplier/withdrawals", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	handler.ApplyWithdrawal(c)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "WDR-20260708-0001")
}

func TestWithdrawalHandler_ApplyWithdrawal_InactiveSupplier(t *testing.T) {
	db := setupSupplierTestDB(t)
	require.NoError(t, db.Create(&model.Supplier{
		ID:                       101,
		TenantID:                 1,
		SupplierNo:               "SUP-002",
		CompanyName:              "Inactive Supplier",
		UnifiedSocialCreditCode: "91110000MA12345679",
		RegisteredAddress:        "Beijing",
		BusinessLicenseURL:       "https://example.com/license",
		LegalPersonName:          "Alice",
		LegalPersonIDCard:        "id",
		BusinessScope:            "travel",
		ContactName:              "Bob",
		ContactPhone:             "13800000000",
		Status:                   model.SupplierStatusPending,
		ApplicationNo:            "APP-002",
		AppliedAt:                time.Now(),
	}).Error)

	svc := &mockWithdrawalService{}
	handler := NewWithdrawalHandler(repository.NewSupplierRepository(db), svc, zap.NewNop())

	body, _ := json.Marshal(map[string]interface{}{
		"amount":        50.0,
		"bankAccountId": 1,
	})
	c, w := newWithdrawalTestContext(1, 101)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/supplier/withdrawals", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	handler.ApplyWithdrawal(c)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "supplier account is not active")
}

func TestWithdrawalHandler_ListWithdrawals(t *testing.T) {
	db := setupSupplierTestDB(t)
	seedActiveSupplier(t, db, 1, 100)

	svc := &mockWithdrawalService{
		listItems: []model.SupplierWithdrawal{{WithdrawalNo: "WDR-001", Amount: 1000}},
		listTotal: 1,
	}
	handler := NewWithdrawalHandler(repository.NewSupplierRepository(db), svc, zap.NewNop())

	c, w := newWithdrawalTestContext(1, 100)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/supplier/withdrawals", nil)

	handler.ListWithdrawals(c)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "WDR-001")
}
