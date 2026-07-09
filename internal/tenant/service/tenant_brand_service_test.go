package service

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/travel-booking/server/internal/tenant/model"
	"github.com/travel-booking/server/internal/tenant/repository"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTenantBrandTestDB(t *testing.T) (*gorm.DB, *repository.TenantBrandRepository, *AuditLogService) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.Exec(`CREATE TABLE tenant_brand (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		tenant_id INTEGER NOT NULL,
		logo_url TEXT,
		favicon_url TEXT,
		primary_color TEXT,
		secondary_color TEXT,
		button_border_radius INTEGER,
		font_family TEXT,
		banner_config BLOB,
		recommendation_config BLOB,
		footer_config BLOB,
		miniprogram_theme BLOB,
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
	brandRepo := repository.NewTenantBrandRepository(db)
	auditRepo := repository.NewAuditLogRepository(db)
	auditSvc := NewAuditLogService(auditRepo, zap.NewNop())
	return db, brandRepo, auditSvc
}

func TestTenantBrandService_UpdateBrandConfigFields(t *testing.T) {
	db, brandRepo, auditSvc := setupTenantBrandTestDB(t)
	svc := NewTenantBrandService(db, brandRepo, auditSvc, zap.NewNop())

	logo := "https://example.com/logo.png"
	primary := "#123456"
	bannerConfig := model.BannerConfigItem{ImageURL: "https://example.com/banner.jpg", Title: "Banner", SortOrder: 1}
	recConfig := model.RecommendationConfig{Type: "product", MaxItems: 6}
	footerConfig := model.FooterConfig{CompanyName: "Example Inc"}
	theme := map[string]interface{}{"primary": "#000000"}

	req := UpdateBrandRequest{
		LogoURL:              &logo,
		PrimaryColor:         &primary,
		BannerConfig:         &bannerConfig,
		RecommendationConfig: &recConfig,
		FooterConfig:         &footerConfig,
		MiniprogramTheme:     theme,
	}

	require.NoError(t, svc.Update(1, req, 100))

	brand, err := svc.GetByTenantID(1)
	require.NoError(t, err)
	assert.Equal(t, &logo, brand.LogoURL)
	assert.Equal(t, &primary, brand.PrimaryColor)

	var gotBanner model.BannerConfigItem
	require.NoError(t, json.Unmarshal(brand.BannerConfig, &gotBanner))
	assert.Equal(t, bannerConfig, gotBanner)

	var gotRec model.RecommendationConfig
	require.NoError(t, json.Unmarshal(brand.RecommendationConfig, &gotRec))
	assert.Equal(t, recConfig, gotRec)

	var gotFooter model.FooterConfig
	require.NoError(t, json.Unmarshal(brand.FooterConfig, &gotFooter))
	assert.Equal(t, footerConfig, gotFooter)

	var gotTheme map[string]interface{}
	require.NoError(t, json.Unmarshal(brand.MiniprogramTheme, &gotTheme))
	assert.Equal(t, theme, gotTheme)
}
