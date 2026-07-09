// Package repository provides data access for the Product domain.
package repository

import (
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/product/model"
)

// CountryRepository provides data access for Country.
type CountryRepository struct {
	db *gorm.DB
}

// NewCountryRepository creates a new CountryRepository.
func NewCountryRepository(db *gorm.DB) *CountryRepository {
	return &CountryRepository{db: db}
}

// FindByID returns a country by ID, scoped to a tenant.
func (r *CountryRepository) FindByID(tenantID, id int64) (*model.Country, error) {
	var country model.Country
	err := r.db.Where("tenant_id = ?", tenantID).First(&country, id).Error
	if err != nil {
		return nil, err
	}
	return &country, nil
}

// FindAll returns active countries for a tenant, optionally filtered by continent.
func (r *CountryRepository) FindAll(tenantID int64, continent string) ([]model.Country, error) {
	var countries []model.Country
	query := r.db.Where("tenant_id = ? AND status = ?", tenantID, model.CountryStatusActive)
	if continent != "" {
		query = query.Where("continent = ?", continent)
	}
	err := query.Order("continent ASC, name_cn ASC").Find(&countries).Error
	return countries, err
}

// FindByVisaType returns countries for a tenant filtered by visa type.
func (r *CountryRepository) FindByVisaType(tenantID int64, visaType string) ([]model.Country, error) {
	var countries []model.Country
	err := r.db.Where("tenant_id = ? AND status = ? AND visa_type = ?", tenantID, model.CountryStatusActive, visaType).
		Order("name_cn ASC").
		Find(&countries).Error
	return countries, err
}

// ContinentTree returns a hierarchical tree structure for a tenant: continent → countries.
func (r *CountryRepository) ContinentTree(tenantID int64) (map[string][]model.Country, error) {
	var countries []model.Country
	err := r.db.Where("tenant_id = ? AND status = ?", tenantID, model.CountryStatusActive).
		Order("continent ASC, name_cn ASC").
		Find(&countries).Error
	if err != nil {
		return nil, err
	}

	tree := make(map[string][]model.Country)
	for _, c := range countries {
		tree[c.Continent] = append(tree[c.Continent], c)
	}
	return tree, nil
}

// FindByIDsWithPreload returns countries by IDs for a tenant.
func (r *CountryRepository) FindByIDsWithPreload(tenantID int64, ids []int64) ([]model.Country, error) {
	var countries []model.Country
	err := r.db.Where("tenant_id = ? AND id IN ? AND status = ?", tenantID, ids, model.CountryStatusActive).
		Find(&countries).Error
	return countries, err
}
