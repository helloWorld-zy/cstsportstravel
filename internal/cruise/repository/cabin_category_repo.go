package repository

import (
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
)

// CabinCategoryRepository provides data access for CabinCategory.
type CabinCategoryRepository struct {
	db *gorm.DB
}

// NewCabinCategoryRepository creates a new CabinCategoryRepository.
func NewCabinCategoryRepository(db *gorm.DB) *CabinCategoryRepository {
	return &CabinCategoryRepository{db: db}
}

// Create inserts a new cabin category.
func (r *CabinCategoryRepository) Create(cc *model.CabinCategory) error {
	return r.db.Create(cc).Error
}

// FindByID returns a cabin category by ID with tenant isolation.
func (r *CabinCategoryRepository) FindByID(tenantID, id int64) (*model.CabinCategory, error) {
	var cc model.CabinCategory
	err := r.db.Where("tenant_id = ? AND id = ?", tenantID, id).First(&cc).Error
	if err != nil {
		return nil, err
	}
	return &cc, nil
}

// Update updates a cabin category.
func (r *CabinCategoryRepository) Update(cc *model.CabinCategory) error {
	return r.db.Save(cc).Error
}

// Delete deletes a cabin category.
func (r *CabinCategoryRepository) Delete(tenantID, id int64) error {
	return r.db.Where("tenant_id = ? AND id = ?", tenantID, id).Delete(&model.CabinCategory{}).Error
}

// ListByShip returns all cabin categories for a specific ship.
func (r *CabinCategoryRepository) ListByShip(tenantID, shipID int64) ([]model.CabinCategory, error) {
	var categories []model.CabinCategory
	err := r.db.Where("tenant_id = ? AND cruise_ship_id = ?", tenantID, shipID).
		Order("code ASC, sub_type_code ASC").
		Find(&categories).Error
	return categories, err
}

// ListByShipAndCode returns cabin categories for a ship filtered by main type code.
func (r *CabinCategoryRepository) ListByShipAndCode(tenantID, shipID int64, code string) ([]model.CabinCategory, error) {
	var categories []model.CabinCategory
	err := r.db.Where("tenant_id = ? AND cruise_ship_id = ? AND code = ?", tenantID, shipID, code).
		Order("sub_type_code ASC").
		Find(&categories).Error
	return categories, err
}
