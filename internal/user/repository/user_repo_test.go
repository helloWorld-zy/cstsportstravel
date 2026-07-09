package repository

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/user/model"
)

func newUserRepositoryTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	uniq := make([]byte, 8)
	_, err := rand.Read(uniq)
	require.NoError(t, err)

	dsn := fmt.Sprintf("file:mem-user-repo-%s-%d?mode=memory&cache=shared",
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

func createRepoUser(t *testing.T, db *gorm.DB, phoneHash, nickname string) *model.UserAccount {
	t.Helper()
	user := &model.UserAccount{
		Phone:     "encrypted_phone",
		PhoneHash: phoneHash,
		Nickname:  nickname,
		Status:    model.UserStatusActive,
	}
	require.NoError(t, db.Create(user).Error)
	return user
}

func TestUserRepository_CreateAndFindByPhoneHash(t *testing.T) {
	db := newUserRepositoryTestDB(t)
	repo := NewUserRepository(db)

	user := createRepoUser(t, db, "hash_001", "Alice")

	found, err := repo.FindByPhoneHash("hash_001")
	require.NoError(t, err)
	assert.Equal(t, user.ID, found.ID)
	assert.Equal(t, "Alice", found.Nickname)
}

func TestUserRepository_FindByID(t *testing.T) {
	db := newUserRepositoryTestDB(t)
	repo := NewUserRepository(db)

	user := createRepoUser(t, db, "hash_002", "Bob")

	found, err := repo.FindByID(user.ID)
	require.NoError(t, err)
	assert.Equal(t, user.ID, found.ID)
	assert.Equal(t, "Bob", found.Nickname)
}

func TestUserRepository_UpdateLastLogin(t *testing.T) {
	db := newUserRepositoryTestDB(t)
	repo := NewUserRepository(db)

	user := createRepoUser(t, db, "hash_003", "Carol")

	lastLogin := time.Date(2026, 7, 9, 12, 0, 0, 0, time.UTC)
	require.NoError(t, repo.UpdateLastLogin(user.ID, lastLogin))

	found, err := repo.FindByID(user.ID)
	require.NoError(t, err)
	require.NotNil(t, found.LastLoginAt)
	assert.WithinDuration(t, lastLogin, *found.LastLoginAt, time.Second)
}

func TestUserRepository_CountByIDCardHash(t *testing.T) {
	db := newUserRepositoryTestDB(t)
	repo := NewUserRepository(db)

	var created []int64
	for i := 0; i < 3; i++ {
		u := &model.UserAccount{
			Phone:      fmt.Sprintf("phone_%d", i),
			PhoneHash:  fmt.Sprintf("unique_hash_%d_%d", i, time.Now().UnixNano()),
			Nickname:   "User",
			IDCardHash: "hash_a",
			Status:     model.UserStatusActive,
		}
		require.NoError(t, db.Create(u).Error)
		created = append(created, u.ID)
		time.Sleep(time.Microsecond)
	}

	// Mark the first created user as deleted; it should be excluded from the count.
	require.NoError(t, db.Model(&model.UserAccount{}).Where("id = ?", created[0]).Update("status", model.UserStatusDeleted).Error)

	count, err := repo.CountByIDCardHash("hash_a")
	require.NoError(t, err)
	assert.Equal(t, int64(2), count)
}

func TestUserRepository_UpdateRealNameStatus(t *testing.T) {
	db := newUserRepositoryTestDB(t)
	repo := NewUserRepository(db)

	user := createRepoUser(t, db, "hash_004", "Dave")

	require.NoError(t, repo.UpdateRealNameStatus(
		user.ID,
		model.RNStatusVerified,
		"encrypted_real_name",
		"encrypted_id_card",
		"id_card_hash_004",
	))

	found, err := repo.FindByID(user.ID)
	require.NoError(t, err)
	assert.Equal(t, model.RNStatusVerified, found.RealNameStatus)
	assert.Equal(t, "encrypted_real_name", found.RealName)
	assert.Equal(t, "encrypted_id_card", found.IDCardNo)
	assert.Equal(t, "id_card_hash_004", found.IDCardHash)
}

func TestUserRepository_BindWechat(t *testing.T) {
	db := newUserRepositoryTestDB(t)
	repo := NewUserRepository(db)

	user := createRepoUser(t, db, "hash_005", "Eve")

	require.NoError(t, repo.BindWechat(user.ID, "openid_123", "unionid_123"))

	found, err := repo.FindByWechatOpenID("openid_123")
	require.NoError(t, err)
	assert.Equal(t, user.ID, found.ID)
	require.NotNil(t, found.WechatOpenID)
	assert.Equal(t, "openid_123", *found.WechatOpenID)
	require.NotNil(t, found.WechatUnionID)
	assert.Equal(t, "unionid_123", *found.WechatUnionID)
}
