// Package repository provides data access for the Tenant domain.
package repository

import (
	"fmt"

	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/tenant/model"
)

// TenantFilter holds optional filter criteria for tenant listing.
type TenantFilter struct {
	Status   string
	PlanType string
	Keyword  string // matches name or code
	Page     int
	PageSize int
}

// TenantRepository provides data access for Tenant.
type TenantRepository struct {
	db *gorm.DB
}

// NewTenantRepository creates a new TenantRepository.
func NewTenantRepository(db *gorm.DB) *TenantRepository {
	return &TenantRepository{db: db}
}

// Create inserts a new tenant.
func (r *TenantRepository) Create(t *model.Tenant) error {
	return r.db.Create(t).Error
}

// CreateWithTx inserts a new tenant within the given transaction.
func (r *TenantRepository) CreateWithTx(tx *gorm.DB, t *model.Tenant) error {
	return tx.Create(t).Error
}

// UpdateWithTx updates a tenant within the given transaction.
func (r *TenantRepository) UpdateWithTx(tx *gorm.DB, t *model.Tenant) error {
	return tx.Save(t).Error
}

// FindByID returns a tenant by ID.
func (r *TenantRepository) FindByID(id int64) (*model.Tenant, error) {
	var t model.Tenant
	err := r.db.Where("id = ?", id).First(&t).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// FindByCode returns a tenant by code.
func (r *TenantRepository) FindByCode(code string) (*model.Tenant, error) {
	var t model.Tenant
	err := r.db.Where("code = ?", code).First(&t).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// FindByDomain returns a tenant by domain.
func (r *TenantRepository) FindByDomain(domain string) (*model.Tenant, error) {
	var t model.Tenant
	err := r.db.Where("domain = ?", domain).First(&t).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// Update updates a tenant.
func (r *TenantRepository) Update(t *model.Tenant) error {
	return r.db.Save(t).Error
}

// UpdateStatus updates only the status field of a tenant.
func (r *TenantRepository) UpdateStatus(id int64, status string) error {
	return r.db.Model(&model.Tenant{}).Where("id = ?", id).Update("status", status).Error
}

// UpdateJWTKeys persists the tenant-specific JWT key pair.
func (r *TenantRepository) UpdateJWTKeys(tenantID int64, privateKeyPEM, publicKeyPEM string) error {
	return r.db.Model(&model.Tenant{}).Where("id = ?", tenantID).Updates(map[string]interface{}{
		"jwt_private_key": privateKeyPEM,
		"jwt_public_key":  publicKeyPEM,
	}).Error
}

// GetJWTKeysByID returns the tenant-specific JWT key pair.
func (r *TenantRepository) GetJWTKeysByID(tenantID int64) (privateKeyPEM, publicKeyPEM string, err error) {
	var t model.Tenant
	err = r.db.Where("id = ?", tenantID).Select("jwt_private_key", "jwt_public_key").First(&t).Error
	if err != nil {
		return "", "", err
	}
	if t.JWTPrivateKeyPEM == nil || t.JWTPublicKeyPEM == nil {
		return "", "", fmt.Errorf("JWT keys not configured for tenant %d", tenantID)
	}
	return *t.JWTPrivateKeyPEM, *t.JWTPublicKeyPEM, nil
}

// ListIDs returns the IDs of all tenants optionally filtered by status.
func (r *TenantRepository) ListIDs(status string) ([]int64, error) {
	var ids []int64
	query := r.db.Model(&model.Tenant{})
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if err := query.Pluck("id", &ids).Error; err != nil {
		return nil, err
	}
	return ids, nil
}

// List returns a paginated list of tenants with optional filters.
func (r *TenantRepository) List(filter TenantFilter) ([]model.Tenant, int64, error) {
	var tenants []model.Tenant
	var total int64

	query := r.db.Model(&model.Tenant{})

	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.PlanType != "" {
		query = query.Where("plan_type = ?", filter.PlanType)
	}
	if filter.Keyword != "" {
		keyword := fmt.Sprintf("%%%s%%", filter.Keyword)
		query = query.Where("name ILIKE ? OR code ILIKE ?", keyword, keyword)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("id DESC").Find(&tenants).Error; err != nil {
		return nil, 0, err
	}

	return tenants, total, nil
}
