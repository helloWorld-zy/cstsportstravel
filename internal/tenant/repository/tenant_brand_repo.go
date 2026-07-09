package repository

import (
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/tenant/model"
)

// TenantBrandRepository provides data access for TenantBrand.
type TenantBrandRepository struct {
	db *gorm.DB
}

// NewTenantBrandRepository creates a new TenantBrandRepository.
func NewTenantBrandRepository(db *gorm.DB) *TenantBrandRepository {
	return &TenantBrandRepository{db: db}
}

// Create inserts a new brand config.
func (r *TenantBrandRepository) Create(b *model.TenantBrand) error {
	return r.db.Create(b).Error
}

// FindByTenantID returns the brand config for a tenant.
func (r *TenantBrandRepository) FindByTenantID(tenantID int64) (*model.TenantBrand, error) {
	var b model.TenantBrand
	err := r.db.Where("tenant_id = ?", tenantID).First(&b).Error
	if err != nil {
		return nil, err
	}
	return &b, nil
}

// Update updates a brand config.
func (r *TenantBrandRepository) Update(b *model.TenantBrand) error {
	return r.db.Save(b).Error
}

// Upsert creates or updates a brand config for a tenant.
func (r *TenantBrandRepository) Upsert(b *model.TenantBrand) error {
	var existing model.TenantBrand
	err := r.db.Where("tenant_id = ?", b.TenantID).First(&existing).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return r.db.Create(b).Error
		}
		return err
	}
	b.ID = existing.ID
	return r.db.Save(b).Error
}

// UpsertWithTx creates or updates a brand config within the given transaction.
func (r *TenantBrandRepository) UpsertWithTx(tx *gorm.DB, b *model.TenantBrand) error {
	var existing model.TenantBrand
	err := tx.Where("tenant_id = ?", b.TenantID).First(&existing).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return tx.Create(b).Error
		}
		return err
	}
	b.ID = existing.ID
	return tx.Save(b).Error
}
