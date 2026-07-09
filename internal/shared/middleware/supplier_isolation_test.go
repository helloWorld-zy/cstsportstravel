package middleware

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	adminmodel "github.com/travel-booking/server/internal/admin/model"
	"github.com/travel-booking/server/internal/supplier/model"
)

func setupSupplierIsolationTestDB(t *testing.T) *gorm.DB {
	dsn := fmt.Sprintf("file:supplier-isolation-test-%s-%d?mode=memory&cache=shared", t.Name(), time.Now().UnixNano())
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
CREATE TABLE admin_user (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    real_name TEXT NOT NULL,
    phone TEXT,
    phone_hash TEXT,
    email TEXT,
    supplier_id INTEGER,
    status TEXT NOT NULL DEFAULT 'active',
    must_change_password INTEGER NOT NULL DEFAULT 1,
    totp_secret TEXT,
    mfa_enabled INTEGER NOT NULL DEFAULT 0,
    mfa_verified_at DATETIME,
    password_changed_at DATETIME,
    login_fail_count INTEGER NOT NULL DEFAULT 0,
    locked_until DATETIME,
    last_login_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	require.NoError(t, db.Exec(schema).Error)
	return db
}

func newIsolationContext(tenantID, userID int64, headers map[string]string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/supplier/products", nil)
	if tenantID != 0 {
		c.Set(ContextKeyTenantID, tenantID)
	}
	if userID != 0 {
		c.Set(ContextKeyUserID, userID)
	}
	for k, v := range headers {
		c.Request.Header.Set(k, v)
	}
	return c, w
}

// TestSupplierDataIsolation_ResolvesFromAdminUser verifies N007: supplier identity
// is derived server-side from admin_user.supplier_id, not from client headers.
func TestSupplierDataIsolation_ResolvesFromAdminUser(t *testing.T) {
	db := setupSupplierIsolationTestDB(t)

	supplier := &model.Supplier{
		ID:                       100,
		TenantID:                 1,
		SupplierNo:               "SUP-001",
		CompanyName:              "Test Supplier",
		UnifiedSocialCreditCode:  "91110000MA12345678",
		RegisteredAddress:        "Beijing",
		BusinessLicenseURL:       "https://example.com/license",
		LegalPersonName:          "Alice",
		LegalPersonIDCard:        "encrypted",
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

	supplierID := int64(100)
	adminUser := &adminmodel.AdminUser{
		ID:           7,
		Username:     "supplier_user",
		PasswordHash: "hash",
		RealName:     "Supplier User",
		SupplierID:   &supplierID,
		Status:       "active",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	require.NoError(t, db.Create(adminUser).Error)

	mw := SupplierDataIsolation(db)
	c, w := newIsolationContext(1, 7, map[string]string{
		"X-Supplier-ID": "999", // must be ignored
	})
	mw(c)

	assert.Equal(t, http.StatusOK, w.Code)
	sid, exists := c.Get(ContextKeySupplierID)
	assert.True(t, exists)
	assert.Equal(t, int64(100), sid)
}

// TestSupplierDataIsolation_IgnoresXSupplierID verifies N007: a request with only
// X-Supplier-ID header (no matching admin_user) is rejected.
func TestSupplierDataIsolation_IgnoresXSupplierID(t *testing.T) {
	db := setupSupplierIsolationTestDB(t)

	mw := SupplierDataIsolation(db)
	c, w := newIsolationContext(1, 7, map[string]string{
		"X-Supplier-ID": "999",
	})
	mw(c)

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), "supplier context required")
	_, exists := c.Get(ContextKeySupplierID)
	assert.False(t, exists)
}

// TestSupplierDataIsolation_WrongTenant verifies cross-tenant admin_user mapping
// does not grant access.
func TestSupplierDataIsolation_WrongTenant(t *testing.T) {
	db := setupSupplierIsolationTestDB(t)

	supplier := &model.Supplier{
		ID:                       100,
		TenantID:                 2,
		SupplierNo:               "SUP-002",
		CompanyName:              "Other Supplier",
		UnifiedSocialCreditCode:  "91110000MA87654321",
		RegisteredAddress:        "Shanghai",
		BusinessLicenseURL:       "https://example.com/license",
		LegalPersonName:          "Alice",
		LegalPersonIDCard:        "encrypted",
		BusinessScope:            "travel",
		ContactName:              "Bob",
		ContactPhone:             "13800000000",
		Status:                   model.SupplierStatusActive,
		ApplicationNo:            "APP-002",
		AppliedAt:                time.Now(),
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}
	require.NoError(t, db.Create(supplier).Error)

	supplierID := int64(100)
	adminUser := &adminmodel.AdminUser{
		ID:           7,
		Username:     "supplier_user",
		PasswordHash: "hash",
		RealName:     "Supplier User",
		SupplierID:   &supplierID,
		Status:       "active",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	require.NoError(t, db.Create(adminUser).Error)

	mw := SupplierDataIsolation(db)
	c, w := newIsolationContext(1, 7, nil)
	mw(c)

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), "supplier context required")
}

func TestSupplierDataIsolation_InactiveSupplier(t *testing.T) {
	db := setupSupplierIsolationTestDB(t)

	supplier := &model.Supplier{
		ID:                       100,
		TenantID:                 1,
		SupplierNo:               "SUP-003",
		CompanyName:              "Suspended Supplier",
		UnifiedSocialCreditCode:  "91110000MA00000000",
		RegisteredAddress:        "Beijing",
		BusinessLicenseURL:       "https://example.com/license",
		LegalPersonName:          "Alice",
		LegalPersonIDCard:        "encrypted",
		BusinessScope:            "travel",
		ContactName:              "Bob",
		ContactPhone:             "13800000000",
		Status:                   model.SupplierStatusSuspended,
		ApplicationNo:            "APP-003",
		AppliedAt:                time.Now(),
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}
	require.NoError(t, db.Create(supplier).Error)

	supplierID := int64(100)
	adminUser := &adminmodel.AdminUser{
		ID:           7,
		Username:     "supplier_user",
		PasswordHash: "hash",
		RealName:     "Supplier User",
		SupplierID:   &supplierID,
		Status:       "active",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	require.NoError(t, db.Create(adminUser).Error)

	mw := SupplierDataIsolation(db)
	c, w := newIsolationContext(1, 7, nil)
	mw(c)

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), "supplier account is not active")
}
