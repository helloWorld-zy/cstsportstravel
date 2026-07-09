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

func setupAntiFraudTestDB(t *testing.T) *gorm.DB {
	dsn := fmt.Sprintf("file:anti-fraud-test-%s-%d?mode=memory&cache=shared", t.Name(), time.Now().UnixNano())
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
CREATE TABLE distributor_relation (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL DEFAULT 1,
    distributor_id INTEGER NOT NULL,
    parent_id INTEGER,
    level INTEGER NOT NULL,
    bind_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    status TEXT NOT NULL DEFAULT 'active',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE promotion_click (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL DEFAULT 1,
    promotion_link_id INTEGER NOT NULL,
    distributor_id INTEGER NOT NULL,
    visitor_id TEXT,
    ip_address TEXT NOT NULL,
    user_agent TEXT,
    device_fingerprint TEXT,
    source TEXT NOT NULL DEFAULT 'link',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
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

func TestAntiFraudService_CheckIPFrequency_Boundary(t *testing.T) {
	db := setupAntiFraudTestDB(t)
	svc := NewAntiFraudService(
		repository.NewDistributorRepository(db),
		repository.NewPromotionClickRepository(db),
		repository.NewPromotionLinkRepository(db),
		db,
		zap.NewNop(),
	)

	linkID := int64(1)
	ip := "192.168.1.1"
	now := time.Now()

	for i := 0; i < 10; i++ {
		require.NoError(t, db.Create(&domain.PromotionClick{
			TenantID:        1,
			PromotionLinkID: linkID,
			DistributorID:   1,
			IPAddress:       ip,
			CreatedAt:       now,
		}).Error)
	}
	blocked, err := svc.CheckIPFrequency(1, ip, linkID)
	require.NoError(t, err)
	assert.False(t, blocked, "exactly 10 clicks should not trigger IP block")

	require.NoError(t, db.Create(&domain.PromotionClick{
		TenantID:        1,
		PromotionLinkID: linkID,
		DistributorID:   1,
		IPAddress:       ip,
		CreatedAt:       now,
	}).Error)
	blocked, err = svc.CheckIPFrequency(1, ip, linkID)
	require.NoError(t, err)
	assert.True(t, blocked, "11 clicks should trigger IP block")
}

func TestAntiFraudService_CheckDeviceAssociation_ExcludesSelf(t *testing.T) {
	db := setupAntiFraudTestDB(t)
	distRepo := repository.NewDistributorRepository(db)
	svc := NewAntiFraudService(
		distRepo,
		repository.NewPromotionClickRepository(db),
		repository.NewPromotionLinkRepository(db),
		db,
		zap.NewNop(),
	)

	distributor := &domain.Distributor{
		TenantID:        1,
		UserID:          1,
		DistributorNo:   "D001",
		DistributorType: domain.DistributorTypePersonal,
		Status:          domain.DistributorStatusActive,
		Phone:           "13800000001",
		RealName:        "D1",
	}
	require.NoError(t, distRepo.Create(distributor))

	device := "device-abc"
	now := time.Now()

	require.NoError(t, db.Create(&domain.PromotionClick{
		TenantID:          1,
		PromotionLinkID:   1,
		DistributorID:     distributor.ID,
		DeviceFingerprint: device,
		IPAddress:         "10.0.0.1",
		CreatedAt:         now,
	}).Error)
	blocked, err := svc.CheckDeviceAssociation(1, device, distributor.ID)
	require.NoError(t, err)
	assert.False(t, blocked, "device used only by the same distributor should not flag")

	other := &domain.Distributor{
		TenantID:        1,
		UserID:          2,
		DistributorNo:   "D002",
		DistributorType: domain.DistributorTypePersonal,
		Status:          domain.DistributorStatusActive,
		Phone:           "13800000002",
		RealName:        "D2",
	}
	require.NoError(t, distRepo.Create(other))
	require.NoError(t, db.Create(&domain.PromotionClick{
		TenantID:          1,
		PromotionLinkID:   2,
		DistributorID:     other.ID,
		DeviceFingerprint: device,
		IPAddress:         "10.0.0.2",
		CreatedAt:         now,
	}).Error)
	blocked, err = svc.CheckDeviceAssociation(1, device, distributor.ID)
	require.NoError(t, err)
	assert.True(t, blocked, "device used by another distributor should flag")
}

func TestAntiFraudService_ApplyPunishment_Ladder(t *testing.T) {
	db := setupAntiFraudTestDB(t)
	distRepo := repository.NewDistributorRepository(db)
	svc := NewAntiFraudService(
		distRepo,
		repository.NewPromotionClickRepository(db),
		repository.NewPromotionLinkRepository(db),
		db,
		zap.NewNop(),
	)

	tenantID := int64(1)
	distributor := &domain.Distributor{
		TenantID:        tenantID,
		UserID:          1,
		DistributorNo:   "D100",
		DistributorType: domain.DistributorTypePersonal,
		Status:          domain.DistributorStatusActive,
		Phone:           "13800000100",
		RealName:        "Active",
	}
	require.NoError(t, distRepo.Create(distributor))

	cases := []struct {
		violationType string
		wantStatus    string
		wantPunish    string
	}{
		{ViolationIPAbuse, domain.DistributorStatusActive, PunishmentWarning},     // count 1, low severity
		{ViolationIPAbuse, domain.DistributorStatusActive, PunishmentWarning},     // count 2, low severity
		{ViolationIPAbuse, domain.DistributorStatusFrozen, PunishmentDeductComm},  // count 3, low severity
		{ViolationIPAbuse, domain.DistributorStatusFrozen, PunishmentFreeze},    // count 4, low severity
		{ViolationIPAbuse, domain.DistributorStatusDeactivated, PunishmentDeactivate}, // count 5, low severity
	}

	for i, tc := range cases {
		punishment, err := svc.ApplyPunishment(tenantID, distributor.ID, tc.violationType, fmt.Sprintf("evidence-%d", i))
		require.NoError(t, err)
		assert.Equal(t, tc.wantPunish, punishment, "case %d punishment", i)

		updated, err := distRepo.FindByID(tenantID, distributor.ID)
		require.NoError(t, err)
		assert.Equal(t, tc.wantStatus, updated.Status, "case %d status", i)
	}
}

func TestAntiFraudService_ApplyPunishment_SeverityEscalation(t *testing.T) {
	db := setupAntiFraudTestDB(t)
	distRepo := repository.NewDistributorRepository(db)
	svc := NewAntiFraudService(
		distRepo,
		repository.NewPromotionClickRepository(db),
		repository.NewPromotionLinkRepository(db),
		db,
		zap.NewNop(),
	)

	tenantID := int64(1)
	distributor := &domain.Distributor{
		TenantID:        tenantID,
		UserID:          2,
		DistributorNo:   "D200",
		DistributorType: domain.DistributorTypePersonal,
		Status:          domain.DistributorStatusActive,
		Phone:           "13800000200",
		RealName:        "High",
	}
	require.NoError(t, distRepo.Create(distributor))

	// High severity first violation should go straight to commission_deduct.
	punishment, err := svc.ApplyPunishment(tenantID, distributor.ID, ViolationSelfPurchase, "self purchase")
	require.NoError(t, err)
	assert.Equal(t, PunishmentDeductComm, punishment)

	updated, err := distRepo.FindByID(tenantID, distributor.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.DistributorStatusFrozen, updated.Status)
	assert.NotNil(t, updated.FrozenUntil)
	assert.Equal(t, "auto punishment: commission_deduct for self_purchase", updated.FrozenReason)
}

func TestAntiFraudService_ApplyPunishmentForResult(t *testing.T) {
	db := setupAntiFraudTestDB(t)
	distRepo := repository.NewDistributorRepository(db)
	svc := NewAntiFraudService(
		distRepo,
		repository.NewPromotionClickRepository(db),
		repository.NewPromotionLinkRepository(db),
		db,
		zap.NewNop(),
	)

	tenantID := int64(1)
	distributor := &domain.Distributor{
		TenantID:        tenantID,
		UserID:          3,
		DistributorNo:   "D300",
		DistributorType: domain.DistributorTypePersonal,
		Status:          domain.DistributorStatusActive,
		Phone:           "13800000300",
		RealName:        "Result",
	}
	require.NoError(t, distRepo.Create(distributor))

	result := &FraudCheckResult{
		IsSelfPurchase:    true,
		IsIdentityViolate: true,
		ShouldBlock:       true,
	}
	err := svc.ApplyPunishmentForResult(tenantID, distributor.ID, result, "test result")
	require.NoError(t, err)

	var count int64
	require.NoError(t, db.Model(&domain.DistributorViolationRecord{}).Where("tenant_id = ? AND distributor_id = ?", tenantID, distributor.ID).Count(&count).Error)
	assert.Equal(t, int64(2), count)

	updated, err := distRepo.FindByID(tenantID, distributor.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.DistributorStatusFrozen, updated.Status)
}

func TestAntiFraudService_ApplyPunishment_DeactivatedDistributor(t *testing.T) {
	db := setupAntiFraudTestDB(t)
	distRepo := repository.NewDistributorRepository(db)
	svc := NewAntiFraudService(
		distRepo,
		repository.NewPromotionClickRepository(db),
		repository.NewPromotionLinkRepository(db),
		db,
		zap.NewNop(),
	)

	tenantID := int64(1)
	distributor := &domain.Distributor{
		TenantID:        tenantID,
		UserID:          5,
		DistributorNo:   "D500",
		DistributorType: domain.DistributorTypePersonal,
		Status:          domain.DistributorStatusDeactivated,
		Phone:           "13800000500",
		RealName:        "Deactivated",
	}
	require.NoError(t, distRepo.Create(distributor))

	punishment, err := svc.ApplyPunishment(tenantID, distributor.ID, ViolationIPAbuse, "violation on deactivated account")
	require.NoError(t, err)
	assert.Equal(t, PunishmentWarning, punishment)

	updated, err := distRepo.FindByID(tenantID, distributor.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.DistributorStatusDeactivated, updated.Status)
}

func TestAntiFraudService_CheckSelfPurchase(t *testing.T) {
	db := setupAntiFraudTestDB(t)
	distRepo := repository.NewDistributorRepository(db)
	svc := NewAntiFraudService(
		distRepo,
		repository.NewPromotionClickRepository(db),
		repository.NewPromotionLinkRepository(db),
		db,
		zap.NewNop(),
	)

	distributor := &domain.Distributor{
		TenantID:        1,
		UserID:          4,
		DistributorNo:   "D004",
		DistributorType: domain.DistributorTypePersonal,
		Status:          domain.DistributorStatusActive,
		Phone:           "13800000004",
		RealName:        "D4",
	}
	require.NoError(t, distRepo.Create(distributor))

	blocked, err := svc.CheckSelfPurchase(1, distributor.ID, distributor.UserID)
	require.NoError(t, err)
	assert.True(t, blocked, "buyer is the same distributor")

	blocked, err = svc.CheckSelfPurchase(1, distributor.ID, 999)
	require.NoError(t, err)
	assert.False(t, blocked, "buyer is not a distributor")
}

