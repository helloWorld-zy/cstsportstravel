package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/common/config"
	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/shared/encryption"
	"github.com/travel-booking/server/internal/user/model"
	"github.com/travel-booking/server/internal/user/repository"
)

func newTestWechatService(t *testing.T, db *gorm.DB, cfg *config.Config) (*WechatService, *repository.UserRepository, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	enc, err := encryption.NewEncryptor("000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f")
	require.NoError(t, err)
	repo := repository.NewUserRepository(db)
	smsSvc := NewSMSService(rdb, cfg.SMS, "test", zap.NewNop())
	jwtManager, err := middleware.NewJWTManager(config.JWTConfig{
		AccessExpiry:  15,
		RefreshExpiry: 10080,
		Issuer:        "test",
	})
	require.NoError(t, err)
	svc := NewWechatService(repo, smsSvc, jwtManager, cfg, enc, zap.NewNop())
	return svc, repo, mr
}

func TestWechatService_Login_UnconfiguredSecret(t *testing.T) {
	db := newTestUserDB(t)
	svc, _, _ := newTestWechatService(t, db, &config.Config{Payment: config.PaymentConfig{
		Wechat: config.WechatConfig{AppID: "app-id", OAuthSecret: ""},
	}})

	_, err := svc.Login(WechatLoginRequest{Code: "code"})
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrWechatOAuthSecretNotConfigured)
}

func TestWechatService_Login_ExistingOpenID(t *testing.T) {
	db := newTestUserDB(t)
	openID := "o123"
	unionID := "u456"
	cfg := &config.Config{Payment: config.PaymentConfig{
		Wechat: config.WechatConfig{AppID: "app-id", OAuthSecret: "secret"},
	}}
	svc, repo, _ := newTestWechatService(t, db, cfg)

	existing := &model.UserAccount{
		Phone:         "enc",
		PhoneHash:     "hash",
		Nickname:      "existing",
		Status:        model.UserStatusActive,
		WechatOpenID:  &openID,
		WechatUnionID: &unionID,
	}
	require.NoError(t, db.Create(existing).Error)

	mockWechatServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		switch path {
		case "/token":
			json.NewEncoder(w).Encode(map[string]interface{}{
				"access_token": "at",
				"openid":       openID,
				"unionid":      unionID,
				"expires_in":   7200,
			})
		case "/userinfo":
			json.NewEncoder(w).Encode(map[string]interface{}{
				"openid":     openID,
				"unionid":    unionID,
				"nickname":   "wechat-nick",
				"headimgurl": "https://example.com/avatar.jpg",
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer mockWechatServer.Close()

	wechatTokenURL = mockWechatServer.URL + "/token"
	wechatUserInfoURL = mockWechatServer.URL + "/userinfo"
	defer func() {
		wechatTokenURL = "https://api.weixin.qq.com/sns/oauth2/access_token"
		wechatUserInfoURL = "https://api.weixin.qq.com/sns/userinfo"
	}()

	resp, err := svc.Login(WechatLoginRequest{Code: "code"})
	require.NoError(t, err)
	assert.NotEmpty(t, resp.AccessToken)
	assert.False(t, resp.NeedBindPhone)

	updated, err := repo.FindByWechatOpenID(openID)
	require.NoError(t, err)
	assert.Equal(t, openID, *updated.WechatOpenID)
}

func TestWechatService_Login_NeedBindPhone(t *testing.T) {
	db := newTestUserDB(t)
	cfg := &config.Config{Payment: config.PaymentConfig{
		Wechat: config.WechatConfig{AppID: "app-id", OAuthSecret: "secret"},
	}}
	svc, _, _ := newTestWechatService(t, db, cfg)

	mockWechatServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"access_token": "at",
			"openid":       "new-openid",
			"unionid":      "new-unionid",
			"expires_in":   7200,
		})
	}))
	defer mockWechatServer.Close()

	wechatTokenURL = mockWechatServer.URL + "/token"
	wechatUserInfoURL = mockWechatServer.URL + "/userinfo"
	defer func() {
		wechatTokenURL = "https://api.weixin.qq.com/sns/oauth2/access_token"
		wechatUserInfoURL = "https://api.weixin.qq.com/sns/userinfo"
	}()

	resp, err := svc.Login(WechatLoginRequest{Code: "code"})
	require.NoError(t, err)
	assert.True(t, resp.NeedBindPhone)
	assert.Empty(t, resp.AccessToken)
}

func TestWechatService_Login_BindPhoneCreatesUser(t *testing.T) {
	db := newTestUserDB(t)
	cfg := &config.Config{Payment: config.PaymentConfig{
		Wechat: config.WechatConfig{AppID: "app-id", OAuthSecret: "secret"},
	}}
	svc, repo, mr := newTestWechatService(t, db, cfg)

	phone := "13800138000"
	code := "123456"
	seedPhoneCode(t, context.Background(), svc.smsService.rdb, phone, code)

	mockWechatServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		switch path {
		case "/token":
			json.NewEncoder(w).Encode(map[string]interface{}{
				"access_token": "at",
				"openid":       "bind-openid",
				"unionid":      "bind-unionid",
				"expires_in":   7200,
			})
		case "/userinfo":
			json.NewEncoder(w).Encode(map[string]interface{}{
				"openid":     "bind-openid",
				"unionid":    "bind-unionid",
				"nickname":   "bind-nick",
				"headimgurl": "https://example.com/avatar.jpg",
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer mockWechatServer.Close()

	wechatTokenURL = mockWechatServer.URL + "/token"
	wechatUserInfoURL = mockWechatServer.URL + "/userinfo"
	defer func() {
		wechatTokenURL = "https://api.weixin.qq.com/sns/oauth2/access_token"
		wechatUserInfoURL = "https://api.weixin.qq.com/sns/userinfo"
	}()

	resp, err := svc.Login(WechatLoginRequest{Code: "code", BindPhone: phone, BindCode: code})
	require.NoError(t, err)
	assert.False(t, resp.NeedBindPhone)
	assert.NotEmpty(t, resp.AccessToken)
	assert.NotNil(t, resp.User)

	user, err := repo.FindByPhoneHash(svc.encryptor.HashDeterministic(phone))
	require.NoError(t, err)
	assert.Equal(t, "bind-openid", *user.WechatOpenID)

	_ = mr
}
