package service

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/shared/encryption"
	"github.com/travel-booking/server/internal/user/model"
	"github.com/travel-booking/server/internal/user/repository"
)

func newTestTravellerService(t *testing.T) (*TravellerService, *gorm.DB) {
	t.Helper()
	db := newTestUserDB(t)
	enc, err := encryption.NewEncryptor("000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f")
	require.NoError(t, err)
	repo := repository.NewTravellerRepository(db)
	logger := zap.NewNop()
	svc := NewTravellerService(repo, enc, logger)
	return svc, db
}

func TestTravellerService_Create_LimitEnforced(t *testing.T) {
	svc, db := newTestTravellerService(t)
	user := &model.UserAccount{Phone: "enc", PhoneHash: "hash", Nickname: "u", Status: model.UserStatusActive}
	require.NoError(t, db.Create(user).Error)

	validID := "110105199001011232"
	for i := 0; i < maxTravellersPerUser; i++ {
		req := CreateTravellerRequest{
			RealName: "旅客",
			IDCardNo: validID,
			Gender:   "male",
		}
		_, err := svc.Create(user.ID, req)
		require.NoError(t, err)
	}

	_, err := svc.Create(user.ID, CreateTravellerRequest{RealName: "超限", IDCardNo: validID, Gender: "male"})
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrMaxTravellersReached)
}

func TestTravellerService_Create_ConcurrentLimit(t *testing.T) {
	svc, db := newTestTravellerService(t)
	user := &model.UserAccount{Phone: "enc", PhoneHash: "hash", Nickname: "u", Status: model.UserStatusActive}
	require.NoError(t, db.Create(user).Error)

	validID := "110105199001011232"
	var wg sync.WaitGroup
	errors := make(chan error, maxTravellersPerUser+5)
	for i := 0; i < maxTravellersPerUser+5; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			req := CreateTravellerRequest{
				RealName: "旅客",
				IDCardNo: validID,
				Gender:   "male",
			}
			_, err := svc.Create(user.ID, req)
			errors <- err
		}(i)
	}
	wg.Wait()
	close(errors)

	successCount := 0
	for err := range errors {
		if err == nil {
			successCount++
		}
	}
	assert.LessOrEqual(t, successCount, maxTravellersPerUser, "concurrent creates should not exceed the per-user limit")
}

func TestTravellerService_MaskedResponse(t *testing.T) {
	svc, db := newTestTravellerService(t)
	user := &model.UserAccount{Phone: "enc", PhoneHash: "hash", Nickname: "u", Status: model.UserStatusActive}
	require.NoError(t, db.Create(user).Error)

	resp, err := svc.Create(user.ID, CreateTravellerRequest{
		RealName: "张三",
		IDCardNo: "110105199001011232",
		Phone:    "13800138000",
		Gender:   "male",
	})
	require.NoError(t, err)
	assert.Equal(t, "张*", resp.RealName)
	assert.Equal(t, "110105********1232", resp.IDCardNo)
	assert.Equal(t, "13800138000", resp.Phone)
}
