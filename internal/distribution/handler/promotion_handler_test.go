package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/distribution/domain"
	"github.com/travel-booking/server/internal/distribution/repository"
	"github.com/travel-booking/server/internal/shared/middleware"
)

func setupDistributionHandlerTestDB(t *testing.T) *gorm.DB {
	dsn := fmt.Sprintf("file:distribution-handler-test-%s-%d?mode=memory&cache=shared", t.Name(), time.Now().UnixNano())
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
CREATE TABLE promotion_link (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    distributor_id INTEGER NOT NULL,
    product_id INTEGER NOT NULL,
    short_link TEXT NOT NULL UNIQUE,
    qr_code_url TEXT,
    click_pv INTEGER NOT NULL DEFAULT 0,
    click_uv INTEGER NOT NULL DEFAULT 0,
    order_count INTEGER NOT NULL DEFAULT 0,
    order_amount INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'active',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	require.NoError(t, db.Exec(schema).Error)
	return db
}

func seedActiveDistributor(t *testing.T, db *gorm.DB, tenantID, userID int64) *domain.Distributor {
	d := &domain.Distributor{
		TenantID:        tenantID,
		UserID:          userID,
		DistributorNo:   fmt.Sprintf("D%03d", userID),
		DistributorType: domain.DistributorTypePersonal,
		Level:           domain.DistributorLevel1,
		Grade:           domain.DistributorGradeNormal,
		Status:          domain.DistributorStatusActive,
		Phone:           "13800000000",
		RealName:        "Test",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	require.NoError(t, db.Create(d).Error)
	return d
}

func newPromotionTestContext(t *testing.T, tenantID, userID int64, method, path string, body []byte) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(method, path, bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set(middleware.ContextKeyTenantID, tenantID)
	c.Set(middleware.ContextKeyUserID, userID)
	c.Set("trace_id", "test-trace")
	return c, w
}

func TestPromotionHandler_CreatePromotionLink_Success(t *testing.T) {
	db := setupDistributionHandlerTestDB(t)
	distRepo := repository.NewDistributorRepository(db)
	linkRepo := repository.NewPromotionLinkRepository(db)
	handler := NewPromotionHandler(distRepo, linkRepo, db, zap.NewNop())

	d := seedActiveDistributor(t, db, 1, 10)

	body, _ := json.Marshal(map[string]int64{"productId": 100})
	c, w := newPromotionTestContext(t, 1, 10, http.MethodPost, "/api/v2/distributor/promotion-links", body)

	handler.CreatePromotionLink(c)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "short_link")

	links, _, err := linkRepo.FindByDistributorID(1, d.ID, 1, 10)
	require.NoError(t, err)
	assert.Len(t, links, 1)
	assert.Equal(t, int64(100), links[0].ProductID)
}

func TestPromotionHandler_CreatePromotionLink_DuplicateProduct(t *testing.T) {
	db := setupDistributionHandlerTestDB(t)
	distRepo := repository.NewDistributorRepository(db)
	linkRepo := repository.NewPromotionLinkRepository(db)
	handler := NewPromotionHandler(distRepo, linkRepo, db, zap.NewNop())

	seedActiveDistributor(t, db, 1, 10)
	require.NoError(t, linkRepo.Create(&domain.PromotionLink{
		TenantID:      1,
		DistributorID: 1,
		ProductID:     100,
		ShortLink:     "existing",
		Status:        domain.PromotionLinkStatusActive,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}))

	body, _ := json.Marshal(map[string]int64{"productId": 100})
	c, w := newPromotionTestContext(t, 1, 10, http.MethodPost, "/api/v2/distributor/promotion-links", body)

	handler.CreatePromotionLink(c)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "already exists")
}

func TestPromotionHandler_ListPromotionLinks(t *testing.T) {
	db := setupDistributionHandlerTestDB(t)
	distRepo := repository.NewDistributorRepository(db)
	linkRepo := repository.NewPromotionLinkRepository(db)
	handler := NewPromotionHandler(distRepo, linkRepo, db, zap.NewNop())

	d := seedActiveDistributor(t, db, 1, 10)
	require.NoError(t, linkRepo.Create(&domain.PromotionLink{
		TenantID:      1,
		DistributorID: d.ID,
		ProductID:     100,
		ShortLink:     "existing",
		Status:        domain.PromotionLinkStatusActive,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}))

	c, w := newPromotionTestContext(t, 1, 10, http.MethodGet, "/api/v2/distributor/promotion-links", nil)
	handler.ListPromotionLinks(c)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "existing")
}
