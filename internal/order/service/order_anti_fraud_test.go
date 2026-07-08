// Package service provides business logic for the Order domain.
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
	distributionservice "github.com/travel-booking/server/internal/distribution/service"
)

func setupOrderAntiFraudTestDB(t *testing.T) *gorm.DB {
	dsn := fmt.Sprintf("file:order-anti-fraud-test-%s-%d?mode=memory&cache=shared", t.Name(), time.Now().UnixNano())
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
    total_commission REAL NOT NULL DEFAULT 0,
    withdrawable_amount REAL NOT NULL DEFAULT 0,
    frozen_amount REAL NOT NULL DEFAULT 0,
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
CREATE TABLE promotion_link (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL DEFAULT 1,
    distributor_id INTEGER NOT NULL,
    product_id INTEGER NOT NULL,
    short_link TEXT NOT NULL,
    qr_code_url TEXT,
    click_pv INTEGER NOT NULL DEFAULT 0,
    click_uv INTEGER NOT NULL DEFAULT 0,
    order_count INTEGER NOT NULL DEFAULT 0,
    order_amount REAL NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'active',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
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

func TestOrderService_runAntiFraudChecks_NoPromotionCode(t *testing.T) {
	db := setupOrderAntiFraudTestDB(t)
	antiFraudSvc := distributionservice.NewAntiFraudService(
		repository.NewDistributorRepository(db),
		repository.NewPromotionClickRepository(db),
		repository.NewPromotionLinkRepository(db),
		db,
		zap.NewNop(),
	)
	svc := &OrderService{
		antiFraudSvc:      antiFraudSvc,
		promotionLinkRepo: repository.NewPromotionLinkRepository(db),
		logger:            zap.NewNop(),
	}

	err := svc.runAntiFraudChecks(1, 1, CreateOrderRequest{})
	require.NoError(t, err)
}

func TestOrderService_runAntiFraudChecks_SelfPurchaseBlocked(t *testing.T) {
	db := setupOrderAntiFraudTestDB(t)
	distRepo := repository.NewDistributorRepository(db)
	promotionLinkRepo := repository.NewPromotionLinkRepository(db)
	antiFraudSvc := distributionservice.NewAntiFraudService(
		distRepo,
		repository.NewPromotionClickRepository(db),
		promotionLinkRepo,
		db,
		zap.NewNop(),
	)
	svc := &OrderService{
		antiFraudSvc:      antiFraudSvc,
		promotionLinkRepo: promotionLinkRepo,
		logger:            zap.NewNop(),
	}

	tenantID := int64(1)
	distributor := &domain.Distributor{
		TenantID:        tenantID,
		UserID:          1,
		DistributorNo:   "O001",
		DistributorType: domain.DistributorTypePersonal,
		Status:          domain.DistributorStatusActive,
		Phone:           "13800011001",
		RealName:        "Owner",
	}
	require.NoError(t, distRepo.Create(distributor))

	link := &domain.PromotionLink{
		TenantID:      tenantID,
		DistributorID: distributor.ID,
		ProductID:     1,
		ShortLink:     "o001",
	}
	require.NoError(t, promotionLinkRepo.Create(link))

	req := CreateOrderRequest{
		PromotionCode: "o001",
		IPAddress:     "192.168.1.1",
	}
	err := svc.runAntiFraudChecks(tenantID, distributor.UserID, req)
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrOrderBlocked)

	var count int64
	require.NoError(t, db.Model(&domain.DistributorViolationRecord{}).
		Where("tenant_id = ? AND distributor_id = ? AND violation_type = ?", tenantID, distributor.ID, distributionservice.ViolationSelfPurchase).
		Count(&count).Error)
	assert.Equal(t, int64(1), count)

	updated, err := distRepo.FindByID(tenantID, distributor.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.DistributorStatusFrozen, updated.Status)
}

func TestOrderService_runAntiFraudChecks_Allowed(t *testing.T) {
	db := setupOrderAntiFraudTestDB(t)
	distRepo := repository.NewDistributorRepository(db)
	promotionLinkRepo := repository.NewPromotionLinkRepository(db)
	antiFraudSvc := distributionservice.NewAntiFraudService(
		distRepo,
		repository.NewPromotionClickRepository(db),
		promotionLinkRepo,
		db,
		zap.NewNop(),
	)
	svc := &OrderService{
		antiFraudSvc:      antiFraudSvc,
		promotionLinkRepo: promotionLinkRepo,
		logger:            zap.NewNop(),
	}

	tenantID := int64(1)
	distributor := &domain.Distributor{
		TenantID:        tenantID,
		UserID:          2,
		DistributorNo:   "O002",
		DistributorType: domain.DistributorTypePersonal,
		Status:          domain.DistributorStatusActive,
		Phone:           "13800011002",
		RealName:        "Owner2",
	}
	require.NoError(t, distRepo.Create(distributor))

	link := &domain.PromotionLink{
		TenantID:      tenantID,
		DistributorID: distributor.ID,
		ProductID:     1,
		ShortLink:     "o002",
	}
	require.NoError(t, promotionLinkRepo.Create(link))

	req := CreateOrderRequest{
		PromotionCode: "o002",
		IPAddress:     "192.168.1.2",
	}
	err := svc.runAntiFraudChecks(tenantID, 999, req)
	require.NoError(t, err)

	var count int64
	require.NoError(t, db.Model(&domain.DistributorViolationRecord{}).
		Where("tenant_id = ? AND distributor_id = ?", tenantID, distributor.ID).
		Count(&count).Error)
	assert.Equal(t, int64(0), count)
}
