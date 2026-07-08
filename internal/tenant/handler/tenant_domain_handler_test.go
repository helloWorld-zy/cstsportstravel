package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/tenant/model"
	"github.com/travel-booking/server/internal/tenant/repository"
)

func setupTenantDomainTest(t *testing.T) (*gin.Engine, *repository.TenantDomainRepository, *gorm.DB) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.Exec(`
CREATE TABLE tenant_domain (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    domain TEXT NOT NULL,
    is_primary INTEGER NOT NULL DEFAULT 0,
    ssl_enabled INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'active',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`).Error)

	repo := repository.NewTenantDomainRepository(db)
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	RegisterDomainRoutes(engine.Group("/"), repo, zap.NewNop())
	return engine, repo, db
}

func TestTenantDomainHandler_CreateAndList(t *testing.T) {
	engine, _, _ := setupTenantDomainTest(t)

	body, _ := json.Marshal(CreateDomainRequest{Domain: "example.com", IsPrimary: true})
	req := httptest.NewRequest(http.MethodPost, "/7/domains", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)

	req = httptest.NewRequest(http.MethodGet, "/7/domains", nil)
	w = httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "example.com")
}

func TestTenantDomainHandler_SetPrimaryAndDelete(t *testing.T) {
	engine, _, _ := setupTenantDomainTest(t)

	body, _ := json.Marshal(CreateDomainRequest{Domain: "primary.example.com"})
	req := httptest.NewRequest(http.MethodPost, "/7/domains", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	var resp struct {
		ID int64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	req = httptest.NewRequest(http.MethodPost, "/7/domains/1/primary", nil)
	w = httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	req = httptest.NewRequest(http.MethodDelete, "/7/domains/1", nil)
	w = httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestTenantDomainRepository_PrimaryUnique(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.Exec(`
CREATE TABLE tenant_domain (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    domain TEXT NOT NULL,
    is_primary INTEGER NOT NULL DEFAULT 0,
    ssl_enabled INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'active',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`).Error)

	repo := repository.NewTenantDomainRepository(db)
	require.NoError(t, repo.Create(&model.TenantDomain{TenantID: 7, Domain: "a.example.com", IsPrimary: true}))
	require.NoError(t, repo.Create(&model.TenantDomain{TenantID: 7, Domain: "b.example.com", IsPrimary: true}))

	domains, err := repo.ListByTenant(7)
	require.NoError(t, err)
	require.Len(t, domains, 2)

	primaryCount := 0
	for _, d := range domains {
		if d.IsPrimary {
			primaryCount++
		}
	}
	assert.Equal(t, 1, primaryCount)
}
