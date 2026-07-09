package repository

import (
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/tenant/model"
)

// TenantPaymentConfigRepository provides data access for TenantPaymentConfig.
type TenantPaymentConfigRepository struct {
	db *gorm.DB
}

// NewTenantPaymentConfigRepository creates a new TenantPaymentConfigRepository.
func NewTenantPaymentConfigRepository(db *gorm.DB) *TenantPaymentConfigRepository {
	return &TenantPaymentConfigRepository{db: db}
}

// Create inserts a new payment config.
func (r *TenantPaymentConfigRepository) Create(pc *model.TenantPaymentConfig) error {
	return r.db.Create(pc).Error
}

// FindByTenantAndChannel returns a payment config by tenant ID and channel.
func (r *TenantPaymentConfigRepository) FindByTenantAndChannel(tenantID int64, channel string) (*model.TenantPaymentConfig, error) {
	var pc model.TenantPaymentConfig
	err := r.db.Where("tenant_id = ? AND channel = ?", tenantID, channel).First(&pc).Error
	if err != nil {
		return nil, err
	}
	return &pc, nil
}

// ListByTenant returns all payment configs for a tenant.
func (r *TenantPaymentConfigRepository) ListByTenant(tenantID int64) ([]model.TenantPaymentConfig, error) {
	var configs []model.TenantPaymentConfig
	err := r.db.Where("tenant_id = ?", tenantID).Order("channel").Find(&configs).Error
	return configs, err
}

// Update updates a payment config.
func (r *TenantPaymentConfigRepository) Update(pc *model.TenantPaymentConfig) error {
	return r.db.Save(pc).Error
}

// Upsert creates or updates a payment config for a tenant and channel.
func (r *TenantPaymentConfigRepository) Upsert(pc *model.TenantPaymentConfig) error {
	var existing model.TenantPaymentConfig
	err := r.db.Where("tenant_id = ? AND channel = ?", pc.TenantID, pc.Channel).First(&existing).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return r.db.Create(pc).Error
		}
		return err
	}
	pc.ID = existing.ID
	return r.db.Save(pc).Error
}

// UpsertWithTx creates or updates a payment config within the given transaction.
func (r *TenantPaymentConfigRepository) UpsertWithTx(tx *gorm.DB, pc *model.TenantPaymentConfig) error {
	var existing model.TenantPaymentConfig
	err := tx.Where("tenant_id = ? AND channel = ?", pc.TenantID, pc.Channel).First(&existing).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return tx.Create(pc).Error
		}
		return err
	}
	pc.ID = existing.ID
	return tx.Save(pc).Error
}

// UpdateWithTx updates a payment config within the given transaction.
func (r *TenantPaymentConfigRepository) UpdateWithTx(tx *gorm.DB, pc *model.TenantPaymentConfig) error {
	return tx.Save(pc).Error
}
