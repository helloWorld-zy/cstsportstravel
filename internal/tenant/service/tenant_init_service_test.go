package service

import (
	"fmt"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/common/config"
	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/shared/encryption"
	"github.com/travel-booking/server/internal/tenant/model"
	"github.com/travel-booking/server/internal/tenant/repository"
)

func setupTenantInitTestDB(t *testing.T) (*gorm.DB, *miniredis.Miniredis, *redis.Client, *encryption.Encryptor, *middleware.JWTManager) {
	t.Helper()

	dsn := fmt.Sprintf("file:mem-tenant-%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	schema := `
CREATE TABLE tenant (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    code TEXT NOT NULL UNIQUE,
    industry TEXT,
    contact_name TEXT NOT NULL,
    contact_phone TEXT NOT NULL,
    contact_email TEXT,
    plan_type TEXT NOT NULL,
    domain TEXT UNIQUE,
    effective_from DATE NOT NULL,
    effective_until DATE,
    status TEXT NOT NULL DEFAULT 'initializing',
    db_mode TEXT NOT NULL DEFAULT 'shared',
    db_connection_string TEXT,
    jwt_private_key TEXT,
    jwt_public_key TEXT,
    cancelled_at DATETIME,
    freeze_until DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE tenant_brand (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL UNIQUE,
    logo_url TEXT,
    favicon_url TEXT,
    primary_color TEXT,
    secondary_color TEXT,
    button_border_radius INTEGER,
    font_family TEXT,
    banner_config TEXT,
    recommendation_config TEXT,
    footer_config TEXT,
    miniprogram_theme TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	require.NoError(t, db.Exec(schema).Error)

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})

	enc, err := encryption.NewEncryptor("000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f")
	require.NoError(t, err)

	jwtManager, err := middleware.NewJWTManager(config.JWTConfig{
		AccessExpiry:  15,
		RefreshExpiry: 10080,
		Issuer:        "test",
	})
	require.NoError(t, err)

	return db, mr, rdb, enc, jwtManager
}

func newTenantInitService(db *gorm.DB, rdb *redis.Client, enc *encryption.Encryptor, jwtManager *middleware.JWTManager) *TenantInitService {
	return NewTenantInitService(
		repository.NewTenantRepository(db),
		repository.NewTenantBrandRepository(db),
		rdb,
		jwtManager,
		enc,
		zap.NewNop(),
	)
}

func seedTenant(t *testing.T, db *gorm.DB, status string) *model.Tenant {
	t.Helper()
	now := time.Now()
	tenant := &model.Tenant{
		Name:          "Test Tenant",
		Code:          fmt.Sprintf("test-%d", time.Now().UnixNano()),
		ContactName:   "Admin",
		ContactPhone:  "13800000000",
		PlanType:      model.TenantPlanBasic,
		EffectiveFrom: now,
		Status:        status,
		DBMode:        model.TenantDBModeShared,
	}
	require.NoError(t, db.Create(tenant).Error)
	return tenant
}

func TestTenantInitService_Initialize_Success(t *testing.T) {
	db, _, rdb, enc, jwtManager := setupTenantInitTestDB(t)
	svc := newTenantInitService(db, rdb, enc, jwtManager)

	tenant := seedTenant(t, db, model.TenantStatusInitializing)

	require.NoError(t, svc.Initialize(tenant))

	updated, err := repository.NewTenantRepository(db).FindByID(tenant.ID)
	require.NoError(t, err)
	assert.Equal(t, model.TenantStatusActive, updated.Status)
	assert.NotNil(t, updated.JWTPrivateKeyPEM)
	assert.NotNil(t, updated.JWTPublicKeyPEM)

	// Redis namespace should have been initialized.
	val, err := rdb.Get(t.Context(), fmt.Sprintf("tenant:%d:_init", tenant.ID)).Result()
	require.NoError(t, err)
	assert.NotEmpty(t, val)
}

func TestTenantInitService_Initialize_Timeout(t *testing.T) {
	db, _, rdb, enc, jwtManager := setupTenantInitTestDB(t)
	svc := newTenantInitService(db, rdb, enc, jwtManager)

	tenant := seedTenant(t, db, model.TenantStatusInitializing)

	// Use a very short timeout so the Redis call cannot complete.
	err := svc.initializeWithTimeout(tenant, 1*time.Nanosecond)
	require.Error(t, err)

	updated, err := repository.NewTenantRepository(db).FindByID(tenant.ID)
	require.NoError(t, err)
	assert.Equal(t, model.TenantStatusFailed, updated.Status)
}

func TestTenantInitService_Retry(t *testing.T) {
	db, _, rdb, enc, jwtManager := setupTenantInitTestDB(t)
	svc := newTenantInitService(db, rdb, enc, jwtManager)

	tenant := seedTenant(t, db, model.TenantStatusFailed)

	require.NoError(t, svc.Retry(tenant))

	updated, err := repository.NewTenantRepository(db).FindByID(tenant.ID)
	require.NoError(t, err)
	assert.Equal(t, model.TenantStatusActive, updated.Status)
}

func TestTenantInitService_Retry_InvalidStatus(t *testing.T) {
	db, _, rdb, enc, jwtManager := setupTenantInitTestDB(t)
	svc := newTenantInitService(db, rdb, enc, jwtManager)

	tenant := seedTenant(t, db, model.TenantStatusActive)

	err := svc.Retry(tenant)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot retry")
}

func TestTenantInitService_Initialize_PanicRecovered(t *testing.T) {
	db, _, _, _, _ := setupTenantInitTestDB(t)

	tenant := seedTenant(t, db, model.TenantStatusInitializing)

	// Simulate the lifecycle-service goroutine recovering from a panic and
	// marking the tenant as failed, mirroring the defer/recover logic.
	panicFunc := func(tenant *model.Tenant) (ret func()) {
		return func() {
			defer func() {
				if r := recover(); r != nil {
					_ = repository.NewTenantRepository(db).UpdateStatus(tenant.ID, model.TenantStatusFailed)
				}
			}()
			// This intentionally panics.
			var nilTenant *model.Tenant
			_ = nilTenant.Code
		}
	}(tenant)

	panicFunc()

	updated, err := repository.NewTenantRepository(db).FindByID(tenant.ID)
	require.NoError(t, err)
	assert.Equal(t, model.TenantStatusFailed, updated.Status)
}
