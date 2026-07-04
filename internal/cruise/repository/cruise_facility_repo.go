package repository

import (
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
)

// CruiseFacilityFilter holds optional filter criteria for facility listing.
type CruiseFacilityFilter struct {
	CruiseShipID *int64
	CategoryCode string
	ChargeType   string
	Page         int
	PageSize     int
}

// CruiseFacilityRepository provides data access for CruiseFacility.
type CruiseFacilityRepository struct {
	db *gorm.DB
}

// NewCruiseFacilityRepository creates a new CruiseFacilityRepository.
func NewCruiseFacilityRepository(db *gorm.DB) *CruiseFacilityRepository {
	return &CruiseFacilityRepository{db: db}
}

// Create inserts a new cruise facility.
func (r *CruiseFacilityRepository) Create(f *model.CruiseFacility) error {
	return r.db.Create(f).Error
}

// FindByID returns a cruise facility by ID with tenant isolation.
func (r *CruiseFacilityRepository) FindByID(tenantID, id int64) (*model.CruiseFacility, error) {
	var f model.CruiseFacility
	err := r.db.Where("tenant_id = ? AND id = ?", tenantID, id).First(&f).Error
	if err != nil {
		return nil, err
	}
	return &f, nil
}

// Update updates a cruise facility.
func (r *CruiseFacilityRepository) Update(f *model.CruiseFacility) error {
	return r.db.Save(f).Error
}

// Delete deletes a cruise facility.
func (r *CruiseFacilityRepository) Delete(tenantID, id int64) error {
	return r.db.Where("tenant_id = ? AND id = ?", tenantID, id).Delete(&model.CruiseFacility{}).Error
}

// List returns a paginated list of facilities with optional filters.
func (r *CruiseFacilityRepository) List(tenantID int64, filter CruiseFacilityFilter) ([]model.CruiseFacility, int64, error) {
	var facilities []model.CruiseFacility
	var total int64

	query := r.db.Where("tenant_id = ?", tenantID)

	if filter.CruiseShipID != nil {
		query = query.Where("cruise_ship_id = ?", *filter.CruiseShipID)
	}
	if filter.CategoryCode != "" {
		query = query.Where("category_code = ?", filter.CategoryCode)
	}
	if filter.ChargeType != "" {
		query = query.Where("charge_type = ?", filter.ChargeType)
	}

	if err := query.Model(&model.CruiseFacility{}).Count(&total).Error; err != nil {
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
	if err := query.Order("category_code ASC, id ASC").Offset(offset).Limit(pageSize).Find(&facilities).Error; err != nil {
		return nil, 0, err
	}

	return facilities, total, nil
}

// ListByShip returns all facilities for a specific ship.
func (r *CruiseFacilityRepository) ListByShip(tenantID, shipID int64) ([]model.CruiseFacility, error) {
	var facilities []model.CruiseFacility
	err := r.db.Where("tenant_id = ? AND cruise_ship_id = ?", tenantID, shipID).
		Order("category_code ASC, id ASC").
		Find(&facilities).Error
	return facilities, err
}
