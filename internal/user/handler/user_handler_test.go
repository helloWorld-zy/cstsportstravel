package handler

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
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

	"github.com/travel-booking/server/internal/common/config"
	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/shared/encryption"
	"github.com/travel-booking/server/internal/user/model"
	"github.com/travel-booking/server/internal/user/repository"
	"github.com/travel-booking/server/internal/user/service"
)

func newHandlerTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	uniq := make([]byte, 8)
	_, err := rand.Read(uniq)
	require.NoError(t, err)

	dsn := fmt.Sprintf("file:mem-user-handler-%s-%d?mode=memory&cache=shared",
		hex.EncodeToString(uniq), time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	schema := `
CREATE TABLE user_account (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    phone TEXT NOT NULL,
    phone_hash TEXT,
    password_hash TEXT,
    nickname TEXT NOT NULL,
    avatar_url TEXT,
    real_name TEXT,
    id_card_no TEXT,
    id_card_hash TEXT,
    real_name_status TEXT NOT NULL DEFAULT 'unverified',
    member_level INTEGER NOT NULL DEFAULT 1,
    status TEXT NOT NULL DEFAULT 'active',
    wechat_openid TEXT,
    wechat_unionid TEXT,
    sms_code TEXT,
    sms_code_expires_at DATETIME,
    sms_send_count_today INTEGER NOT NULL DEFAULT 0,
    last_login_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE real_name_verification (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    real_name TEXT NOT NULL,
    id_card_no TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    reject_reason TEXT,
    verified_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE frequent_traveller (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    real_name TEXT NOT NULL,
    id_card_no TEXT NOT NULL,
    phone TEXT,
    phone_hash TEXT,
    birth_date DATETIME,
    gender TEXT,
    is_default INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	sqlDB, err := db.DB()
	require.NoError(t, err)
	_, err = sqlDB.Exec(schema)
	require.NoError(t, err)
	return db
}

func newHandlerTestEncryptor(t *testing.T) *encryption.Encryptor {
	t.Helper()
	enc, err := encryption.NewEncryptor("000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f")
	require.NoError(t, err)
	return enc
}

func newHandlerTestDeps(t *testing.T, db *gorm.DB) (*service.UserService, *gin.Engine) {
	t.Helper()
	enc := newHandlerTestEncryptor(t)
	repo := repository.NewUserRepository(db)
	jwtManager, err := middleware.NewJWTManager(config.JWTConfig{
		AccessExpiry:  15,
		RefreshExpiry: 10080,
		Issuer:        "test",
	})
	require.NoError(t, err)

	logger := zap.NewNop()
	svc := service.NewUserService(repo, nil, nil, jwtManager, enc, logger, &config.Config{})
	return svc, gin.New()
}

func createHandlerTestUser(t *testing.T, db *gorm.DB, enc *encryption.Encryptor, phone, nickname string) *model.UserAccount {
	t.Helper()
	encryptedPhone, err := enc.Encrypt(phone)
	require.NoError(t, err)

	user := &model.UserAccount{
		Phone:     encryptedPhone,
		PhoneHash: enc.HashDeterministic(phone),
		Nickname:  nickname,
		Status:    model.UserStatusActive,
	}
	require.NoError(t, db.Create(user).Error)
	return user
}

func TestUserHandler_GetProfile(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newHandlerTestDB(t)
	enc := newHandlerTestEncryptor(t)
	user := createHandlerTestUser(t, db, enc, "13800138000", "Tester")

	svc, _ := newHandlerTestDeps(t, db)
	h := NewUserHandler(svc, nil, zap.NewNop())

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set(middleware.ContextKeyUserID, user.ID)

	h.GetProfile(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp struct {
		Code int                  `json:"code"`
		Data service.UserResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 0, resp.Code)
	assert.Equal(t, user.ID, resp.Data.ID)
	assert.Equal(t, "Tester", resp.Data.Nickname)
	assert.Equal(t, "138****8000", resp.Data.Phone)
}

func TestUserHandler_GetProfile_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newHandlerTestDB(t)

	svc, _ := newHandlerTestDeps(t, db)
	h := NewUserHandler(svc, nil, zap.NewNop())

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	// No user_id set in context.

	h.GetProfile(c)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestUserHandler_UpdateProfile(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := newHandlerTestDB(t)
	enc := newHandlerTestEncryptor(t)
	user := createHandlerTestUser(t, db, enc, "13900139000", "OldName")

	svc, _ := newHandlerTestDeps(t, db)
	h := NewUserHandler(svc, nil, zap.NewNop())

	body := bytes.NewBufferString(`{"nickname":"NewName","avatar_url":"/new.png"}`)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/users/me", body)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Set(middleware.ContextKeyUserID, user.ID)

	h.UpdateProfile(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp struct {
		Code int                  `json:"code"`
		Data service.UserResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 0, resp.Code)
	assert.Equal(t, "NewName", resp.Data.Nickname)
	assert.Equal(t, "/new.png", resp.Data.AvatarURL)
}
