// Package repository provides data access for the Order domain.
package repository

import (
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/order/model"
)

// PassportRepository provides CRUD operations for PassportInfo.
// NameCN, NamePinyin, and PassportNumber are expected to already be
// encrypted (AES-256-GCM) by the caller (service layer) before Create/Update,
// and are returned encrypted; decryption also happens in the service layer.
type PassportRepository struct {
	db *gorm.DB
}

// NewPassportRepository creates a new PassportRepository.
func NewPassportRepository(db *gorm.DB) *PassportRepository {
	return &PassportRepository{db: db}
}

// Create inserts a new passport record.
func (r *PassportRepository) Create(p *model.PassportInfo) error {
	return r.db.Create(p).Error
}

// FindByUserID returns all passport records for a user, ordered by default first then creation time.
func (r *PassportRepository) FindByUserID(tenantID, userID int64) ([]model.PassportInfo, error) {
	var passports []model.PassportInfo
	err := r.db.Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Order("is_default DESC, created_at ASC").
		Find(&passports).Error
	return passports, err
}

// FindByID returns a passport record by ID, ensuring it belongs to the user/tenant.
func (r *PassportRepository) FindByID(id, tenantID, userID int64) (*model.PassportInfo, error) {
	var p model.PassportInfo
	err := r.db.Where("id = ? AND tenant_id = ? AND user_id = ?", id, tenantID, userID).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// Update updates a passport record.
func (r *PassportRepository) Update(p *model.PassportInfo) error {
	return r.db.Save(p).Error
}

// Delete deletes a passport record by ID, ensuring it belongs to the user/tenant.
func (r *PassportRepository) Delete(id, tenantID, userID int64) error {
	return r.db.Where("id = ? AND tenant_id = ? AND user_id = ?", id, tenantID, userID).
		Delete(&model.PassportInfo{}).Error
}

// ClearDefault clears the default flag for all passports of a user.
func (r *PassportRepository) ClearDefault(tenantID, userID int64) error {
	return r.db.Model(&model.PassportInfo{}).
		Where("tenant_id = ? AND user_id = ? AND is_default = true", tenantID, userID).
		Update("is_default", false).Error
}
