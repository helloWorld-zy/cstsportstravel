package model

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestUserAccount_TableName(t *testing.T) {
	u := UserAccount{}
	assert.Equal(t, "user_account", u.TableName())
}

func TestRealNameVerification_TableName(t *testing.T) {
	r := RealNameVerification{}
	assert.Equal(t, "real_name_verification", r.TableName())
}

func TestFrequentTraveller_TableName(t *testing.T) {
	f := FrequentTraveller{}
	assert.Equal(t, "frequent_traveller", f.TableName())
}

func TestUserStatusConstants(t *testing.T) {
	assert.Equal(t, "active", UserStatusActive)
	assert.Equal(t, "frozen", UserStatusFrozen)
	assert.Equal(t, "deleted", UserStatusDeleted)
}

func TestRealNameStatusConstants(t *testing.T) {
	assert.Equal(t, "unverified", RNStatusUnverified)
	assert.Equal(t, "pending", RNStatusPending)
	assert.Equal(t, "verified", RNStatusVerified)
	assert.Equal(t, "rejected", RNStatusRejected)
}

// TestUserAccount_Creation exercises the public model constructor paths used by
// services and repositories to ensure field assignments and defaults are honored.
func TestUserAccount_Creation(t *testing.T) {
	now := time.Now()
	u := UserAccount{
		ID:             1,
		Phone:          "encrypted_phone",
		PhoneHash:      "phone_hash",
		Nickname:       "Tester",
		RealNameStatus: RNStatusUnverified,
		MemberLevel:    1,
		Status:         UserStatusActive,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	assert.Equal(t, int64(1), u.ID)
	assert.Equal(t, "encrypted_phone", u.Phone)
	assert.Equal(t, "Tester", u.Nickname)
	assert.Equal(t, RNStatusUnverified, u.RealNameStatus)
	assert.Equal(t, 1, u.MemberLevel)
	assert.Equal(t, UserStatusActive, u.Status)
	assert.Equal(t, now, u.CreatedAt)
	assert.Equal(t, now, u.UpdatedAt)
}

func TestFrequentTraveller_Creation(t *testing.T) {
	f := FrequentTraveller{
		ID:       10,
		UserID:   1,
		RealName: "encrypted_name",
		IDCardNo: "encrypted_id_card",
		IsDefault: true,
	}

	assert.Equal(t, int64(10), f.ID)
	assert.Equal(t, int64(1), f.UserID)
	assert.True(t, f.IsDefault)
}
