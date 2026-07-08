package repository

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/tenant/model"
)

// TenantDomainRepository provides data access for tenant custom domains.
type TenantDomainRepository struct {
	db *gorm.DB
}

// NewTenantDomainRepository creates a new TenantDomainRepository.
func NewTenantDomainRepository(db *gorm.DB) *TenantDomainRepository {
	return &TenantDomainRepository{db: db}
}

// Create inserts a new tenant domain. If the new domain is primary, existing
// primary domains for the tenant are demoted.
func (r *TenantDomainRepository) Create(d *model.TenantDomain) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if d.IsPrimary {
			if err := tx.Model(&model.TenantDomain{}).
				Where("tenant_id = ? AND is_primary = ?", d.TenantID, true).
				Update("is_primary", false).Error; err != nil {
				return err
			}
		}
		return tx.Create(d).Error
	})
}

// FindByID returns a tenant domain by ID with tenant isolation.
func (r *TenantDomainRepository) FindByID(tenantID, id int64) (*model.TenantDomain, error) {
	var d model.TenantDomain
	err := r.db.Where("tenant_id = ? AND id = ?", tenantID, id).First(&d).Error
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// FindByDomain returns a tenant domain by its domain value.
func (r *TenantDomainRepository) FindByDomain(domain string) (*model.TenantDomain, error) {
	var d model.TenantDomain
	err := r.db.Where("domain = ? AND status = ?", domain, model.TenantDomainStatusActive).First(&d).Error
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// ListByTenant returns all domains for a tenant.
func (r *TenantDomainRepository) ListByTenant(tenantID int64) ([]model.TenantDomain, error) {
	var domains []model.TenantDomain
	err := r.db.Where("tenant_id = ? AND status = ?", tenantID, model.TenantDomainStatusActive).
		Order("is_primary DESC, id ASC").
		Find(&domains).Error
	return domains, err
}

// Update updates a tenant domain.
func (r *TenantDomainRepository) Update(d *model.TenantDomain) error {
	d.UpdatedAt = time.Now()
	return r.db.Save(d).Error
}

// Delete soft-deletes a tenant domain by marking it inactive.
func (r *TenantDomainRepository) Delete(tenantID, id int64) error {
	return r.db.Model(&model.TenantDomain{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Updates(map[string]interface{}{
			"status":     model.TenantDomainStatusInactive,
			"updated_at": time.Now(),
		}).Error
}

// CountByTenant counts active domains for a tenant.
func (r *TenantDomainRepository) CountByTenant(tenantID int64) (int64, error) {
	var count int64
	err := r.db.Model(&model.TenantDomain{}).
		Where("tenant_id = ? AND status = ?", tenantID, model.TenantDomainStatusActive).
		Count(&count).Error
	return count, err
}

// SetPrimary marks the given domain as primary and demotes all other domains.
func (r *TenantDomainRepository) SetPrimary(tenantID, id int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.TenantDomain{}).
			Where("tenant_id = ?", tenantID).
			Update("is_primary", false).Error; err != nil {
			return err
		}
		result := tx.Model(&model.TenantDomain{}).
			Where("tenant_id = ? AND id = ?", tenantID, id).
			Update("is_primary", true)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("domain not found")
		}
		return nil
	})
}
