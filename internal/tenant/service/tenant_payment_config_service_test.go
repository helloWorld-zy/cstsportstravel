package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/travel-booking/server/internal/shared/encryption"
	"github.com/travel-booking/server/internal/tenant/repository"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTenantPaymentTestDB(t *testing.T) (*gorm.DB, *repository.TenantPaymentConfigRepository, *encryption.Encryptor, *AuditLogService) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.Exec(`CREATE TABLE tenant_payment_config (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		tenant_id INTEGER NOT NULL,
		channel TEXT NOT NULL,
		is_enabled INTEGER NOT NULL DEFAULT 0,
		merchant_id TEXT,
		api_key_encrypted TEXT,
		app_id TEXT,
		certificate_url TEXT,
		settlement_account TEXT,
		review_status TEXT NOT NULL DEFAULT 'pending',
		reviewed_by INTEGER,
		reviewed_at DATETIME,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`).Error
	require.NoError(t, err)
	err = db.Exec(`CREATE TABLE tenant_audit_log (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		tenant_id INTEGER NOT NULL,
		action_type TEXT NOT NULL,
		resource_type TEXT NOT NULL,
		resource_id INTEGER,
		before_state TEXT,
		after_state TEXT,
		operator_id INTEGER NOT NULL,
		operator_name TEXT,
		reason TEXT,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`).Error
	require.NoError(t, err)
	paymentRepo := repository.NewTenantPaymentConfigRepository(db)
	auditRepo := repository.NewAuditLogRepository(db)
	auditSvc := NewAuditLogService(auditRepo, zap.NewNop())
	key, err := encryption.GenerateKey()
	require.NoError(t, err)
	enc, err := encryption.NewEncryptor(key)
	require.NoError(t, err)
	return db, paymentRepo, enc, auditSvc
}

func TestTenantPaymentConfigService_MaskDecryptsAPIKey(t *testing.T) {
	db, paymentRepo, enc, auditSvc := setupTenantPaymentTestDB(t)
	svc := NewTenantPaymentConfigService(db, paymentRepo, auditSvc, enc, zap.NewNop())

	apiKey := "sk-12345678901234567890"
	require.NoError(t, svc.Update(1, "alipay", UpdatePaymentConfigRequest{
		APIKey: &apiKey,
	}, 100))

	configs, err := svc.GetByTenant(1)
	require.NoError(t, err)
	require.Len(t, configs, 1)
	assert.NotNil(t, configs[0].APIKeyMasked)
	assert.Equal(t, "sk-1***************7890", *configs[0].APIKeyMasked)
}
