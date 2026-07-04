package repository

import (
	"fmt"

	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
)

// CruiseShipFilter holds optional filter criteria for cruise ship listing.
type CruiseShipFilter struct {
	CruiseLineID *int64
	Status       string
	Keyword      string
	Page         int
	PageSize     int
}

// CruiseShipRepository provides data access for CruiseShip.
type CruiseShipRepository struct {
	db *gorm.DB
}

// NewCruiseShipRepository creates a new CruiseShipRepository.
func NewCruiseShipRepository(db *gorm.DB) *CruiseShipRepository {
	return &CruiseShipRepository{db: db}
}

// Create inserts a new cruise ship.
func (r *CruiseShipRepository) Create(ship *model.CruiseShip) error {
	return r.db.Create(ship).Error
}

// FindByID returns a cruise ship by ID with tenant isolation.
func (r *CruiseShipRepository) FindByID(tenantID, id int64) (*model.CruiseShip, error) {
	var ship model.CruiseShip
	err := r.db.Where("tenant_id = ? AND id = ?", tenantID, id).First(&ship).Error
	if err != nil {
		return nil, err
	}
	return &ship, nil
}

// Update updates a cruise ship.
func (r *CruiseShipRepository) Update(ship *model.CruiseShip) error {
	return r.db.Save(ship).Error
}

// UpdateProfile updates only the profile display fields of a cruise ship.
func (r *CruiseShipRepository) UpdateProfile(tenantID, id int64, updates map[string]interface{}) error {
	return r.db.Model(&model.CruiseShip{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Updates(updates).Error
}

// List returns a paginated list of cruise ships with optional filters.
func (r *CruiseShipRepository) List(tenantID int64, filter CruiseShipFilter) ([]model.CruiseShip, int64, error) {
	var ships []model.CruiseShip
	var total int64

	query := r.db.Where("tenant_id = ?", tenantID)

	if filter.CruiseLineID != nil {
		query = query.Where("cruise_line_id = ?", *filter.CruiseLineID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Keyword != "" {
		keyword := fmt.Sprintf("%%%s%%", filter.Keyword)
		query = query.Where("name_cn ILIKE ? OR name_en ILIKE ?", keyword, keyword)
	}

	if err := query.Model(&model.CruiseShip{}).Count(&total).Error; err != nil {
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
	if err := query.Order("id DESC").Offset(offset).Limit(pageSize).Find(&ships).Error; err != nil {
		return nil, 0, err
	}

	return ships, total, nil
}
