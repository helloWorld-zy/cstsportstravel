package repository

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/supplier/model"
)

func setupSupplierRepoTestDB(t *testing.T) *gorm.DB {
	dsn := fmt.Sprintf("file:supplier-repo-test-%s-%d?mode=memory&cache=shared", t.Name(), time.Now().UnixNano())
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

func newSupplier(t *testing.T, db *gorm.DB, tenantID, id int64, status string) *model.Supplier {
	s := &model.Supplier{
		ID:                       id,
		TenantID:                 tenantID,
		SupplierNo:               fmt.Sprintf("SUP-%d-%d", tenantID, id),
		CompanyName:              "Test Supplier",
		UnifiedSocialCreditCode:  fmt.Sprintf("91110000MA%d%06d", tenantID, id),
		RegisteredAddress:        "Beijing",
		BusinessLicenseURL:       "https://example.com/license",
		LegalPersonName:          "Alice",
		LegalPersonIDCard:        "encrypted",
		BusinessScope:            "travel",
		ContactName:              "Bob",
		ContactPhone:             "13800000000",
		Status:                   status,
		ApplicationNo:            fmt.Sprintf("APP-%d-%d", tenantID, id),
		AppliedAt:                time.Now(),
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}
	require.NoError(t, db.Create(s).Error)
	return s
}

func TestSupplierRepository_CreateAndFindByID(t *testing.T) {
	db := setupSupplierRepoTestDB(t)
	repo := NewSupplierRepository(db)

	s := newSupplier(t, db, 1, 10, model.SupplierStatusActive)

	found, err := repo.FindByID(1, s.ID)
	require.NoError(t, err)
	assert.Equal(t, s.ID, found.ID)
	assert.Equal(t, s.CompanyName, found.CompanyName)
}

func TestSupplierRepository_FindByID_TenantIsolation(t *testing.T) {
	db := setupSupplierRepoTestDB(t)
	repo := NewSupplierRepository(db)

	newSupplier(t, db, 1, 10, model.SupplierStatusActive)

	_, err := repo.FindByID(2, 10)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestSupplierRepository_FindByApplicationNo(t *testing.T) {
	db := setupSupplierRepoTestDB(t)
	repo := NewSupplierRepository(db)

	s := newSupplier(t, db, 1, 10, model.SupplierStatusActive)

	found, err := repo.FindByApplicationNo(s.ApplicationNo)
	require.NoError(t, err)
	assert.Equal(t, s.ID, found.ID)
}

func TestSupplierRepository_UpdateStatus(t *testing.T) {
	db := setupSupplierRepoTestDB(t)
	repo := NewSupplierRepository(db)

	s := newSupplier(t, db, 1, 10, model.SupplierStatusPending)

	require.NoError(t, repo.UpdateStatus(1, s.ID, model.SupplierStatusReviewing))

	updated, err := repo.FindByID(1, s.ID)
	require.NoError(t, err)
	assert.Equal(t, model.SupplierStatusReviewing, updated.Status)
}

func TestSupplierRepository_ListByStatus_TenantIsolation(t *testing.T) {
	db := setupSupplierRepoTestDB(t)
	repo := NewSupplierRepository(db)

	newSupplier(t, db, 1, 10, model.SupplierStatusActive)
	newSupplier(t, db, 1, 11, model.SupplierStatusActive)
	newSupplier(t, db, 2, 12, model.SupplierStatusActive)

	suppliers, total, err := repo.ListByStatus(1, "all", 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, suppliers, 2)
}

func TestSupplierRepository_GenerateApplicationNo(t *testing.T) {
	db := setupSupplierRepoTestDB(t)
	repo := NewSupplierRepository(db)

	no1, err := repo.GenerateApplicationNo()
	require.NoError(t, err)
	assert.Contains(t, no1, "APP-")

	require.NoError(t, db.Create(&model.Supplier{
		ID:                       999,
		TenantID:                 1,
		SupplierNo:               "SUP-999",
		CompanyName:              "Seeded",
		UnifiedSocialCreditCode:  "91110000MA00000999",
		RegisteredAddress:        "Beijing",
		BusinessLicenseURL:       "https://example.com/license",
		LegalPersonName:          "Alice",
		LegalPersonIDCard:        "encrypted",
		BusinessScope:            "travel",
		ContactName:              "Bob",
		ContactPhone:             "13800000000",
		Status:                   model.SupplierStatusActive,
		ApplicationNo:            no1,
		AppliedAt:                time.Now(),
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}).Error)

	no2, err := repo.GenerateApplicationNo()
	require.NoError(t, err)
	assert.NotEqual(t, no1, no2)
}
