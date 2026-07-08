package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/shared/encryption"
	"github.com/travel-booking/server/internal/user/model"
	"github.com/travel-booking/server/internal/user/repository"
)

func newTestRealNameService(t *testing.T) (*RealNameService, *repository.UserRepository, *RealNameVerificationRepo, *gorm.DB) {
	t.Helper()
	db := newTestUserDB(t)
	enc, err := encryption.NewEncryptor("000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f")
	require.NoError(t, err)
	userRepo := repository.NewUserRepository(db)
	rnvRepo := NewRealNameVerificationRepo(db)
	logger := zap.NewNop()
	svc := NewRealNameService(userRepo, rnvRepo, enc, logger)
	return svc, userRepo, rnvRepo, db
}

func TestRealNameService_SubmitVerification(t *testing.T) {
	svc, userRepo, _, db := newTestRealNameService(t)

	user := &model.UserAccount{Phone: "enc", PhoneHash: "hash", Nickname: "u", Status: model.UserStatusActive}
	require.NoError(t, db.Create(user).Error)

	validID := "110105199001011232"
	req := SubmitVerificationRequest{RealName: "张三", IDCardNo: validID}

	t.Run("valid submission creates pending record", func(t *testing.T) {
		resp, err := svc.SubmitVerification(user.ID, req)
		require.NoError(t, err)
		assert.Equal(t, model.RNStatusPending, resp.Status)

		updated, err := userRepo.FindByID(user.ID)
		require.NoError(t, err)
		assert.Equal(t, model.RNStatusPending, updated.RealNameStatus)
		assert.NotEmpty(t, updated.IDCardHash)
	})

	t.Run("invalid id card format rejected", func(t *testing.T) {
		_, err := svc.SubmitVerification(user.ID, SubmitVerificationRequest{RealName: "张三", IDCardNo: "123456789012345678"})
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrInvalidIDCard)
	})

	t.Run("daily attempt limit enforced", func(t *testing.T) {
		u2 := &model.UserAccount{Phone: "enc2", PhoneHash: "hash2", Nickname: "u2", Status: model.UserStatusActive}
		require.NoError(t, db.Create(u2).Error)
		req2 := SubmitVerificationRequest{RealName: "李四", IDCardNo: "110105199001011216"}
		for i := 0; i < 3; i++ {
			_, err := svc.SubmitVerification(u2.ID, req2)
			require.NoError(t, err)
		}
		_, err := svc.SubmitVerification(u2.ID, req2)
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrRealNameDailyLimitExceeded)
	})

	t.Run("max 5 accounts per id card enforced", func(t *testing.T) {
		req6 := SubmitVerificationRequest{RealName: "王五", IDCardNo: "110105199001011275"}
		for i := 0; i < 5; i++ {
			u := &model.UserAccount{Phone: "dup" + string(rune('0'+i)), PhoneHash: "duphash" + string(rune('0'+i)), Nickname: "dup" + string(rune('0'+i)), Status: model.UserStatusActive}
			require.NoError(t, db.Create(u).Error)
			_, err := svc.SubmitVerification(u.ID, req6)
			require.NoError(t, err)
		}
		u6 := &model.UserAccount{Phone: "dup6", PhoneHash: "duphash6", Nickname: "dup6", Status: model.UserStatusActive}
		require.NoError(t, db.Create(u6).Error)
		_, err := svc.SubmitVerification(u6.ID, req6)
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrIDCardAccountLimitExceeded)
	})
}

func TestRealNameService_validateIDCard(t *testing.T) {
	t.Run("valid id cards", func(t *testing.T) {
		assert.True(t, validateIDCard("110105199001011232"))
	})

	t.Run("invalid length", func(t *testing.T) {
		assert.False(t, validateIDCard("12345678901234567"))
	})

	t.Run("invalid check digit", func(t *testing.T) {
		assert.False(t, validateIDCard("110105199001011234"))
	})
}

func TestRealNameVerificationRepo_CountTodayAttempts(t *testing.T) {
	svc, _, rnvRepo, db := newTestRealNameService(t)
	user := &model.UserAccount{Phone: "enc", PhoneHash: "hash", Nickname: "u", Status: model.UserStatusActive}
	require.NoError(t, db.Create(user).Error)

	validID := "110105199001011232"
	_, err := svc.SubmitVerification(user.ID, SubmitVerificationRequest{RealName: "张三", IDCardNo: validID})
	require.NoError(t, err)

	count, err := rnvRepo.CountTodayAttempts(user.ID, time.Now().UTC().Truncate(24*time.Hour))
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}
