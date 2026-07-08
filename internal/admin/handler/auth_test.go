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

	"github.com/travel-booking/server/internal/admin/model"
	"github.com/travel-booking/server/internal/admin/repository"
	"github.com/travel-booking/server/internal/admin/service"
	"github.com/travel-booking/server/internal/common/config"
	"github.com/travel-booking/server/internal/common/middleware"
)

func newAdminTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:mem-admin-%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	schema := `
CREATE TABLE admin_user (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    real_name TEXT NOT NULL,
    phone TEXT,
    phone_hash TEXT,
    email TEXT,
    supplier_id INTEGER,
    status TEXT NOT NULL DEFAULT 'active',
    must_change_password INTEGER NOT NULL DEFAULT 0,
    totp_secret TEXT,
    mfa_enabled INTEGER NOT NULL DEFAULT 0,
    mfa_verified_at DATETIME,
    password_changed_at DATETIME,
    login_fail_count INTEGER NOT NULL DEFAULT 0,
    locked_until DATETIME,
    last_login_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE role (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    role_name TEXT NOT NULL UNIQUE,
    role_code TEXT NOT NULL UNIQUE,
    description TEXT,
    is_system INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'active',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE permission (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    permission_name TEXT NOT NULL,
    permission_code TEXT NOT NULL UNIQUE,
    permission_type TEXT NOT NULL,
    parent_id INTEGER,
    resource_path TEXT,
    http_method TEXT,
    description TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE menu (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    menu_name TEXT NOT NULL,
    menu_path TEXT,
    component_name TEXT,
    icon TEXT,
    parent_id INTEGER,
    sort_order INTEGER NOT NULL DEFAULT 0,
    permission_code TEXT,
    status TEXT NOT NULL DEFAULT 'active',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE admin_user_role (
    admin_user_id INTEGER NOT NULL,
    role_id INTEGER NOT NULL,
    PRIMARY KEY (admin_user_id, role_id)
);
CREATE TABLE role_permission (
    role_id INTEGER NOT NULL,
    permission_id INTEGER NOT NULL,
    PRIMARY KEY (role_id, permission_id)
);
CREATE TABLE role_menu (
    role_id INTEGER NOT NULL,
    menu_id INTEGER NOT NULL,
    PRIMARY KEY (role_id, menu_id)
);
CREATE TABLE audit_log (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    operator_id INTEGER,
    operator_type TEXT NOT NULL,
    action TEXT NOT NULL,
    target_type TEXT NOT NULL,
    target_id INTEGER,
    detail TEXT,
    ip_address TEXT,
    user_agent TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	sqlDB, err := db.DB()
	require.NoError(t, err)
	_, err = sqlDB.Exec(schema)
	require.NoError(t, err)
	return db
}

func newAdminTestJWT(t *testing.T) *middleware.JWTManager {
	t.Helper()
	jwtManager, err := middleware.NewJWTManager(config.JWTConfig{
		AccessExpiry:  15,
		RefreshExpiry: 10080,
		Issuer:        "test",
	})
	require.NoError(t, err)
	return jwtManager
}

func postJSON(t *testing.T, router *gin.Engine, path string, body interface{}, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	payload, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func TestAdminAuthHandler_Login(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newAdminTestDB(t)
	repo := repository.NewAdminUserRepository(db)
	jwtManager := newAdminTestJWT(t)
	handler := NewAdminAuthHandler(repo, jwtManager, zap.NewNop())

	user := &model.AdminUser{
		Username:     "admin",
		PasswordHash: service.HashPassword("Str0ngP@ssw0rd!"),
		RealName:     "Admin User",
		Status:       model.AdminStatusActive,
	}
	require.NoError(t, db.Create(user).Error)

	router := gin.New()
	router.POST("/api/v1/auth/admin/login", handler.Login)

	t.Run("successful login returns token", func(t *testing.T) {
		w := postJSON(t, router, "/api/v1/auth/admin/login", LoginRequest{
			Username: "admin",
			Password: "Str0ngP@ssw0rd!",
		}, nil)
		assert.Equal(t, http.StatusOK, w.Code)
		var resp struct {
			Code int `json:"code"`
			Data struct {
				AccessToken            string `json:"access_token"`
				PasswordChangeRequired bool   `json:"password_change_required"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, 0, resp.Code)
		assert.NotEmpty(t, resp.Data.AccessToken)
	})

	t.Run("wrong password returns 401", func(t *testing.T) {
		w := postJSON(t, router, "/api/v1/auth/admin/login", LoginRequest{
			Username: "admin",
			Password: "wrong-password",
		}, nil)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("non-existent user returns 401", func(t *testing.T) {
		w := postJSON(t, router, "/api/v1/auth/admin/login", LoginRequest{
			Username: "nobody",
			Password: "any-password",
		}, nil)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestAdminAuthHandler_Login_LockedAccount(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newAdminTestDB(t)
	repo := repository.NewAdminUserRepository(db)
	jwtManager := newAdminTestJWT(t)
	handler := NewAdminAuthHandler(repo, jwtManager, zap.NewNop())

	lockedUntil := time.Now().Add(15 * time.Minute)
	user := &model.AdminUser{
		Username:     "locked",
		PasswordHash: service.HashPassword("Str0ngP@ssw0rd!"),
		RealName:     "Locked User",
		Status:       model.AdminStatusLocked,
		LockedUntil:  &lockedUntil,
	}
	require.NoError(t, db.Create(user).Error)

	router := gin.New()
	router.POST("/api/v1/auth/admin/login", handler.Login)

	w := postJSON(t, router, "/api/v1/auth/admin/login", LoginRequest{
		Username: "locked",
		Password: "Str0ngP@ssw0rd!",
	}, nil)
	assert.Equal(t, http.StatusLocked, w.Code)
}

func TestAdminAuthHandler_Login_PasswordExpiry(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newAdminTestDB(t)
	repo := repository.NewAdminUserRepository(db)
	jwtManager := newAdminTestJWT(t)
	handler := NewAdminAuthHandler(repo, jwtManager, zap.NewNop())

	user := &model.AdminUser{
		Username:           "expired",
		PasswordHash:       service.HashPassword("Str0ngP@ssw0rd!"),
		RealName:           "Expired User",
		Status:             model.AdminStatusActive,
		MustChangePassword: true,
	}
	require.NoError(t, db.Create(user).Error)

	router := gin.New()
	router.POST("/api/v1/auth/admin/login", handler.Login)

	w := postJSON(t, router, "/api/v1/auth/admin/login", LoginRequest{
		Username: "expired",
		Password: "Str0ngP@ssw0rd!",
	}, nil)
	assert.Equal(t, http.StatusOK, w.Code)
	var resp struct {
		Code int `json:"code"`
		Data struct {
			PasswordChangeRequired bool `json:"password_change_required"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp.Data.PasswordChangeRequired)
}
