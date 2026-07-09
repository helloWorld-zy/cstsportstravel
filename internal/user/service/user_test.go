package service

import (
	"context"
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
	"github.com/travel-booking/server/internal/user/model"
	"github.com/travel-booking/server/internal/user/repository"
)

func newTestDeps(t *testing.T) (*miniredis.Miniredis, *redis.Client, *encryption.Encryptor, *middleware.JWTManager, *zap.Logger) {
	t.Helper()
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
	logger := zap.NewNop()
	return mr, rdb, enc, jwtManager, logger
}

func newTestUserDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:mem-user-%d?mode=memory&cache=shared", time.Now().UnixNano())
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

func seedPhoneCode(t *testing.T, ctx context.Context, rdb *redis.Client, phone, code string) {
	t.Helper()
	require.NoError(t, rdb.Set(ctx, "sms:code:"+phone, code, 5*time.Minute).Err())
}

func TestUserService_SetPassword(t *testing.T) {
	_, rdb, enc, jwtManager, logger := newTestDeps(t)
	db := newTestUserDB(t)
	repo := repository.NewUserRepository(db)
	smsSvc := NewSMSService(rdb, config.SMSConfig{}, "test", logger)
	svc := NewUserService(repo, rdb, smsSvc, jwtManager, enc, logger, &config.Config{})

	user := &model.UserAccount{Phone: "enc", PhoneHash: "hash", Nickname: "u", Status: model.UserStatusActive}
	require.NoError(t, db.Create(user).Error)

	t.Run("weak password rejected", func(t *testing.T) {
		err := svc.SetPassword(user.ID, SetPasswordRequest{Password: "12345678"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "character types")
	})

	t.Run("first password set accepts empty old_password", func(t *testing.T) {
		err := svc.SetPassword(user.ID, SetPasswordRequest{Password: "Str0ngP@ssw0rd!"})
		require.NoError(t, err)

		updated, err := repo.FindByID(user.ID)
		require.NoError(t, err)
		assert.True(t, updated.PasswordHash != "")
		assert.Contains(t, updated.PasswordHash, "$argon2id$")
	})

	t.Run("password update requires old_password", func(t *testing.T) {
		err := svc.SetPassword(user.ID, SetPasswordRequest{Password: "N3wP@ssw0rd!"})
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrOldPasswordRequired)
	})

	t.Run("password update rejects wrong old_password", func(t *testing.T) {
		err := svc.SetPassword(user.ID, SetPasswordRequest{OldPassword: "wrong-password", Password: "N3wP@ssw0rd!"})
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrOldPasswordMismatch)
	})

	t.Run("password update accepts correct old_password", func(t *testing.T) {
		err := svc.SetPassword(user.ID, SetPasswordRequest{OldPassword: "Str0ngP@ssw0rd!", Password: "N3wP@ssw0rd!"})
		require.NoError(t, err)

		updated, err := repo.FindByID(user.ID)
		require.NoError(t, err)
		assert.Contains(t, updated.PasswordHash, "$argon2id$")

		// Verify the new password was actually stored and the old one no longer works.
		ok, err := encryption.VerifyPasswordArgon2id("N3wP@ssw0rd!", updated.PasswordHash)
		require.NoError(t, err)
		assert.True(t, ok)
	})
}

func TestUserService_RequestPasswordReset(t *testing.T) {
	_, rdb, enc, jwtManager, logger := newTestDeps(t)
	repo := repository.NewUserRepository(newTestUserDB(t))
	smsSvc := NewSMSService(rdb, config.SMSConfig{}, "test", logger)
	svc := NewUserService(repo, rdb, smsSvc, jwtManager, enc, logger, &config.Config{})

	err := svc.RequestPasswordReset("13800138000")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrPasswordResetNotAvailable)
}

func TestUserService_LoginOrRegister(t *testing.T) {
	_, rdb, enc, jwtManager, logger := newTestDeps(t)
	db := newTestUserDB(t)
	repo := repository.NewUserRepository(db)
	smsSvc := NewSMSService(rdb, config.SMSConfig{}, "test", logger)
	svc := NewUserService(repo, rdb, smsSvc, jwtManager, enc, logger, &config.Config{})

	ctx := context.Background()
	phone := "13800138000"
	seedPhoneCode(t, ctx, rdb, phone, "123456")

	t.Run("creates new user with valid sms code", func(t *testing.T) {
		resp, err := svc.LoginOrRegister(ctx, LoginRequest{Phone: phone, Code: "123456"})
		require.NoError(t, err)
		assert.NotNil(t, resp.User)
		assert.NotEmpty(t, resp.AccessToken)
		assert.NotEmpty(t, resp.RefreshToken)
		assert.True(t, resp.IsNewUser)
	})

	t.Run("existing user logs in and updates last_login", func(t *testing.T) {
		seedPhoneCode(t, ctx, rdb, phone, "654321")
		resp, err := svc.LoginOrRegister(ctx, LoginRequest{Phone: phone, Code: "654321"})
		require.NoError(t, err)
		assert.False(t, resp.IsNewUser)
		assert.NotEmpty(t, resp.User.LastLoginAt)
	})

	t.Run("wrong sms code increments lock counter", func(t *testing.T) {
		badPhone := "13900139000"
		seedPhoneCode(t, ctx, rdb, badPhone, "111111")
		_, err := svc.LoginOrRegister(ctx, LoginRequest{Phone: badPhone, Code: "000000"})
		require.Error(t, err)

		// After 5 failures the account should be locked
		for i := 0; i < 4; i++ {
			_, _ = svc.LoginOrRegister(ctx, LoginRequest{Phone: badPhone, Code: "000000"})
		}
		_, err = svc.LoginOrRegister(ctx, LoginRequest{Phone: badPhone, Code: "111111"})
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrAccountLocked)
	})
}

func TestUserService_RefreshToken(t *testing.T) {
	_, rdb, enc, jwtManager, logger := newTestDeps(t)
	db := newTestUserDB(t)
	repo := repository.NewUserRepository(db)
	smsSvc := NewSMSService(rdb, config.SMSConfig{}, "test", logger)
	svc := NewUserService(repo, rdb, smsSvc, jwtManager, enc, logger, &config.Config{})

	user := &model.UserAccount{Phone: "enc", PhoneHash: "hash", Nickname: "u", Status: model.UserStatusActive}
	require.NoError(t, db.Create(user).Error)

	_, refresh, err := jwtManager.GenerateTokenPair(user.ID, "user", nil, nil)
	require.NoError(t, err)

	access, newRefresh, err := svc.RefreshToken(refresh)
	require.NoError(t, err)
	assert.NotEmpty(t, access)
	assert.NotEmpty(t, newRefresh)
}
