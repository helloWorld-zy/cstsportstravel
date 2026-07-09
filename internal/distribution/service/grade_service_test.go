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

	"github.com/travel-booking/server/internal/distribution/domain"
	"github.com/travel-booking/server/internal/distribution/repository"
)

func setupGradeTestDB(t *testing.T) *gorm.DB {
	dsn := fmt.Sprintf("file:grade-test-%s-%d?mode=memory&cache=shared", t.Name(), time.Now().UnixNano())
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
    status TEXT NOT NULL DEFAULT 'active',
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
CREATE TABLE distributor_violation_record (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL DEFAULT 1,
    distributor_id INTEGER NOT NULL,
    violation_type TEXT NOT NULL,
    punishment TEXT NOT NULL,
    evidence TEXT,
    punished_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	require.NoError(t, db.Exec(schema).Error)
	return db
}

func TestGradeService_CheckGrade_ShouldUpgrade(t *testing.T) {
	db := setupGradeTestDB(t)
	distRepo := repository.NewDistributorRepository(db)
	svc := NewGradeService(distRepo, db, zap.NewNop())

	tenantID := int64(1)
	distributor := &domain.Distributor{
		TenantID:        tenantID,
		UserID:          1,
		DistributorNo:   "G001",
		DistributorType: domain.DistributorTypePersonal,
		Status:          domain.DistributorStatusActive,
		Grade:           domain.DistributorGradeNormal,
		Phone:           "13800001001",
		RealName:        "Normal",
	}
	require.NoError(t, distRepo.Create(distributor))

	now := time.Now()
	for i := 0; i < 50; i++ {
		require.NoError(t, db.Create(&domain.CommissionDetail{
			TenantID:          tenantID,
			OrderID:           int64(i + 1),
			DistributorID:     distributor.ID,
			CommissionLevel:   1,
			OrderActualAmount: 300000, // 50 * 300000 fen = 150000 yuan >= 100000 yuan
			CreatedAt:         now,
		}).Error)
	}

	result, err := svc.CheckGrade(tenantID, distributor.ID)
	require.NoError(t, err)
	assert.True(t, result.ShouldUpgrade)
	assert.False(t, result.ShouldDowngrade)
	assert.False(t, result.HasViolations)
}

func TestGradeService_CheckGrade_BlockedByViolations(t *testing.T) {
	db := setupGradeTestDB(t)
	distRepo := repository.NewDistributorRepository(db)
	svc := NewGradeService(distRepo, db, zap.NewNop())

	tenantID := int64(1)
	distributor := &domain.Distributor{
		TenantID:        tenantID,
		UserID:          2,
		DistributorNo:   "G002",
		DistributorType: domain.DistributorTypePersonal,
		Status:          domain.DistributorStatusActive,
		Grade:           domain.DistributorGradeNormal,
		Phone:           "13800001002",
		RealName:        "Blocked",
	}
	require.NoError(t, distRepo.Create(distributor))

	now := time.Now()
	for i := 0; i < 50; i++ {
		require.NoError(t, db.Create(&domain.CommissionDetail{
			TenantID:          tenantID,
			OrderID:           int64(i + 1),
			DistributorID:     distributor.ID,
			CommissionLevel:   1,
			OrderActualAmount: 300000,
			CreatedAt:         now,
		}).Error)
	}
	require.NoError(t, db.Create(&domain.DistributorViolationRecord{
		TenantID:      tenantID,
		DistributorID: distributor.ID,
		ViolationType: ViolationIPAbuse,
		Punishment:    PunishmentWarning,
		PunishedAt:    now,
		CreatedAt:     now,
	}).Error)

	result, err := svc.CheckGrade(tenantID, distributor.ID)
	require.NoError(t, err)
	assert.False(t, result.ShouldUpgrade)
	assert.True(t, result.HasViolations)
}

func TestGradeService_AutoReviewGrades(t *testing.T) {
	db := setupGradeTestDB(t)
	distRepo := repository.NewDistributorRepository(db)
	svc := NewGradeService(distRepo, db, zap.NewNop())

	tenantID := int64(1)
	distributor := &domain.Distributor{
		TenantID:        tenantID,
		UserID:          3,
		DistributorNo:   "G003",
		DistributorType: domain.DistributorTypePersonal,
		Status:          domain.DistributorStatusActive,
		Grade:           domain.DistributorGradeNormal,
		Phone:           "13800001003",
		RealName:        "Auto",
	}
	require.NoError(t, distRepo.Create(distributor))

	now := time.Now()
	for i := 0; i < 50; i++ {
		require.NoError(t, db.Create(&domain.CommissionDetail{
			TenantID:          tenantID,
			OrderID:           int64(i + 1),
			DistributorID:     distributor.ID,
			CommissionLevel:   1,
			OrderActualAmount: 300000,
			CreatedAt:         now,
		}).Error)
	}

	upgraded, downgraded, err := svc.AutoReviewGrades(tenantID)
	require.NoError(t, err)
	assert.Equal(t, 1, upgraded)
	assert.Equal(t, 0, downgraded)

	updated, err := distRepo.FindByID(tenantID, distributor.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.DistributorGradeSenior, updated.Grade)
	assert.NotNil(t, updated.GradeValidUntil)
}
