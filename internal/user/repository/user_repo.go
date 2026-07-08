// Package repository provides data access for the User domain.
package repository

import (
	"time"

	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/user/model"
)

// UserRepository provides CRUD operations for UserAccount.
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new UserRepository.
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create inserts a new user account.
func (r *UserRepository) Create(user *model.UserAccount) error {
	return r.db.Create(user).Error
}

// FindByPhoneHash looks up a user by the HMAC-SHA256 blind index of their
// phone number (R008: phone itself is stored AES-256-GCM encrypted and is
// not queryable directly).
func (r *UserRepository) FindByPhoneHash(phoneHash string) (*model.UserAccount, error) {
	var user model.UserAccount
	err := r.db.Where("phone_hash = ?", phoneHash).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByID looks up a user by primary key.
func (r *UserRepository) FindByID(id int64) (*model.UserAccount, error) {
	var user model.UserAccount
	err := r.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByWechatOpenID looks up a user by WeChat OpenID.
func (r *UserRepository) FindByWechatOpenID(openid string) (*model.UserAccount, error) {
	var user model.UserAccount
	err := r.db.Where("wechat_openid = ?", openid).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByIDCardHash counts active users sharing the same ID card hash.
func (r *UserRepository) CountByIDCardHash(idCardHash string) (int64, error) {
	var count int64
	err := r.db.Model(&model.UserAccount{}).
		Where("id_card_hash = ? AND status != ?", idCardHash, model.UserStatusDeleted).
		Count(&count).Error
	return count, err
}

// Update updates a user account with the given fields.
func (r *UserRepository) Update(user *model.UserAccount, fields map[string]interface{}) error {
	return r.db.Model(user).Updates(fields).Error
}

// UpdateRealNameStatus updates the real-name verification status and encrypted fields.
func (r *UserRepository) UpdateRealNameStatus(userID int64, status string, realName, idCardNo, idCardHash string) error {
	return r.db.Model(&model.UserAccount{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"real_name_status": status,
		"real_name":        realName,
		"id_card_no":       idCardNo,
		"id_card_hash":     idCardHash,
	}).Error
}

// BindWechat binds a WeChat OpenID to the user.
func (r *UserRepository) BindWechat(userID int64, openID, unionID string) error {
	return r.db.Model(&model.UserAccount{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"wechat_openid":  openID,
		"wechat_unionid": unionID,
	}).Error
}

// UpdateLastLogin updates the dedicated last_login_at timestamp.
func (r *UserRepository) UpdateLastLogin(userID int64, t time.Time) error {
	return r.db.Model(&model.UserAccount{}).Where("id = ?", userID).
		Update("last_login_at", t).Error
}
