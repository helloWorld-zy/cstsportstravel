package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/supplier/model"
	"github.com/travel-booking/server/internal/supplier/repository"
	"github.com/travel-booking/server/internal/supplier/service"
)

func setupWithdrawalIntegrationTestDB(t *testing.T) *gorm.DB {
	dsn := fmt.Sprintf("file:withdrawal-integration-test-%s-%d?mode=memory&cache=shared", t.Name(), time.Now().UnixNano())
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
CREATE TABLE supplier_balance (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    supplier_id INTEGER NOT NULL,
    available_amount INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE supplier_withdrawal (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    supplier_id INTEGER NOT NULL,
    bank_account_id INTEGER NOT NULL,
    withdrawal_no TEXT NOT NULL,
    amount INTEGER NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    review_deadline DATETIME,
    applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    approved_at DATETIME,
    paid_at DATETIME,
    reject_reason TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	require.NoError(t, db.Exec(schema).Error)
	return db
}

func TestWithdrawalHandler_ApplyWithdrawal_Integration(t *testing.T) {
	db := setupWithdrawalIntegrationTestDB(t)

	supplier := &model.Supplier{
		ID:                       100,
		TenantID:                 1,
		SupplierNo:               "SUP-001",
		CompanyName:              "Test Supplier",
		UnifiedSocialCreditCode:  "91110000MA12345678",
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
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}
	require.NoError(t, db.Create(supplier).Error)
	require.NoError(t, db.Create(&model.SupplierBalance{
		TenantID:        1,
		SupplierID:      100,
		AvailableAmount: 20000,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}).Error)

	balanceRepo := repository.NewBalanceRepository(db)
	withdrawalRepo := repository.NewWithdrawalRepository(db)
	withdrawalSvc := service.NewWithdrawalService(db, balanceRepo, withdrawalRepo)
	handler := NewWithdrawalHandler(repository.NewSupplierRepository(db), withdrawalSvc, zap.NewNop())

	body, _ := json.Marshal(map[string]interface{}{
		"amount":        50.0,
		"bankAccountId": 1,
	})
	c, w := newWithdrawalTestContext(1, 100)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/supplier/withdrawals", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	handler.ApplyWithdrawal(c)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "withdrawal_no")

	balance, err := balanceRepo.GetBySupplierID(1, 100)
	require.NoError(t, err)
	assert.Equal(t, int64(15000), balance.AvailableAmount)
}

func TestWithdrawalHandler_ApplyWithdrawal_Integration_InsufficientBalance(t *testing.T) {
	db := setupWithdrawalIntegrationTestDB(t)

	supplier := &model.Supplier{
		ID:                       100,
		TenantID:                 1,
		SupplierNo:               "SUP-001",
		CompanyName:              "Test Supplier",
		UnifiedSocialCreditCode:  "91110000MA12345678",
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
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}
	require.NoError(t, db.Create(supplier).Error)
	require.NoError(t, db.Create(&model.SupplierBalance{
		TenantID:        1,
		SupplierID:      100,
		AvailableAmount: 1000,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}).Error)

	balanceRepo := repository.NewBalanceRepository(db)
	withdrawalRepo := repository.NewWithdrawalRepository(db)
	withdrawalSvc := service.NewWithdrawalService(db, balanceRepo, withdrawalRepo)
	handler := NewWithdrawalHandler(repository.NewSupplierRepository(db), withdrawalSvc, zap.NewNop())

	body, _ := json.Marshal(map[string]interface{}{
		"amount":        50.0,
		"bankAccountId": 1,
	})
	c, w := newWithdrawalTestContext(1, 100)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/supplier/withdrawals", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	handler.ApplyWithdrawal(c)

	// Business errors are returned as HTTP 200 with a non-zero code.
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "insufficient")

	balance, err := balanceRepo.GetBySupplierID(1, 100)
	require.NoError(t, err)
	assert.Equal(t, int64(1000), balance.AvailableAmount)
}
