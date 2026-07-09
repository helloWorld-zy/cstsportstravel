package repository

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/distribution/domain"
)

func setupDistributorRepoTestDB(t *testing.T) *gorm.DB {
	dsn := fmt.Sprintf("file:distributor-repo-test-%s-%d?mode=memory&cache=shared", t.Name(), time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	schema := `
CREATE TABLE distributor (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL DEFAULT 1,
    user_id INTEGER NOT NULL,
    distributor_no TEXT NOT NULL,
    distributor_type TEXT NOT NULL DEFAULT 'personal',
    level INTEGER NOT NULL DEFAULT 1,
    grade TEXT NOT NULL DEFAULT 'normal',
    status TEXT NOT NULL DEFAULT 'pending',
    audit_deadline DATETIME,
    real_name TEXT,
    id_card_number TEXT,
    id_card_front_url TEXT,
    id_card_back_url TEXT,
    enterprise_name TEXT,
    credit_code TEXT,
    business_license_url TEXT,
    bank_name TEXT,
    bank_account_name TEXT,
    bank_account_number TEXT,
    phone TEXT NOT NULL,
    email TEXT,
    promotion_channel TEXT,
    invite_code TEXT,
    agreement_signed_at DATETIME,
    agreement_signed_ip TEXT,
    agreement_deadline DATETIME,
    grade_valid_until DATETIME,
    frozen_reason TEXT,
    frozen_until DATETIME,
    total_commission INTEGER NOT NULL DEFAULT 0,
    withdrawable_amount INTEGER NOT NULL DEFAULT 0,
    frozen_amount INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE commission_detail (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    order_id INTEGER NOT NULL,
    distributor_id INTEGER NOT NULL,
    commission_level INTEGER NOT NULL,
    order_actual_amount INTEGER NOT NULL DEFAULT 0,
    commission_rate REAL NOT NULL DEFAULT 0,
    commission_amount INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'pending',
    frozen_until DATETIME,
    settled_at DATETIME,
    withdrawn_at DATETIME,
    recovered_amount INTEGER,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	require.NoError(t, db.Exec(schema).Error)
	return db
}

func newDistributor(t *testing.T, db *gorm.DB, tenantID, userID int64, status string) *domain.Distributor {
	d := &domain.Distributor{
		TenantID:        tenantID,
		UserID:          userID,
		DistributorNo:   fmt.Sprintf("D%03d%03d", tenantID, userID),
		DistributorType: domain.DistributorTypePersonal,
		Level:           domain.DistributorLevel1,
		Grade:           domain.DistributorGradeNormal,
		Status:          status,
		Phone:           "13800000000",
		RealName:        "Test",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	require.NoError(t, db.Create(d).Error)
	return d
}

func TestDistributorRepository_CreateAndFindByID(t *testing.T) {
	db := setupDistributorRepoTestDB(t)
	repo := NewDistributorRepository(db)

	d := newDistributor(t, db, 1, 1, domain.DistributorStatusActive)

	found, err := repo.FindByID(1, d.ID)
	require.NoError(t, err)
	assert.Equal(t, d.ID, found.ID)
	assert.Equal(t, d.DistributorNo, found.DistributorNo)
}

func TestDistributorRepository_FindByID_TenantIsolation(t *testing.T) {
	db := setupDistributorRepoTestDB(t)
	repo := NewDistributorRepository(db)

	newDistributor(t, db, 1, 1, domain.DistributorStatusActive)

	_, err := repo.FindByID(2, 1)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestDistributorRepository_FindByUserID(t *testing.T) {
	db := setupDistributorRepoTestDB(t)
	repo := NewDistributorRepository(db)

	d := newDistributor(t, db, 1, 42, domain.DistributorStatusActive)

	found, err := repo.FindByUserID(1, 42)
	require.NoError(t, err)
	assert.Equal(t, d.ID, found.ID)
}

func TestDistributorRepository_UpdateStatus(t *testing.T) {
	db := setupDistributorRepoTestDB(t)
	repo := NewDistributorRepository(db)

	d := newDistributor(t, db, 1, 1, domain.DistributorStatusPendingActivation)

	require.NoError(t, repo.UpdateStatus(1, d.ID, domain.DistributorStatusActive))

	updated, err := repo.FindByID(1, d.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.DistributorStatusActive, updated.Status)
}

func TestDistributorRepository_ListByStatus_TenantIsolation(t *testing.T) {
	db := setupDistributorRepoTestDB(t)
	repo := NewDistributorRepository(db)

	newDistributor(t, db, 1, 1, domain.DistributorStatusActive)
	newDistributor(t, db, 1, 2, domain.DistributorStatusActive)
	newDistributor(t, db, 2, 3, domain.DistributorStatusActive)

	distributors, total, err := repo.ListByStatus(1, "all", 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, distributors, 2)
}

func TestDistributorRepository_UpdateCommissionTotals(t *testing.T) {
	db := setupDistributorRepoTestDB(t)
	repo := NewDistributorRepository(db)

	d := newDistributor(t, db, 1, 1, domain.DistributorStatusActive)

	now := time.Now()
	require.NoError(t, db.Create(&domain.CommissionDetail{
		TenantID:          1,
		OrderID:           1,
		DistributorID:     d.ID,
		CommissionLevel:   domain.DistributorLevel1,
		OrderActualAmount: 10000,
		CommissionRate:    5,
		CommissionAmount:  500,
		Status:            domain.CommissionStatusWithdrawable,
		FrozenUntil:       &now,
	}).Error)
	require.NoError(t, db.Create(&domain.CommissionDetail{
		TenantID:          1,
		OrderID:           2,
		DistributorID:     d.ID,
		CommissionLevel:   domain.DistributorLevel1,
		OrderActualAmount: 10000,
		CommissionRate:    3,
		CommissionAmount:  300,
		Status:            domain.CommissionStatusFrozen,
		FrozenUntil:       &now,
	}).Error)

	require.NoError(t, repo.UpdateCommissionTotals(1, d.ID))

	updated, err := repo.FindByID(1, d.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(800), updated.TotalCommission)
	assert.Equal(t, int64(500), updated.WithdrawableAmount)
	assert.Equal(t, int64(300), updated.FrozenAmount)
}
