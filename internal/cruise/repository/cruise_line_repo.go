// Package repository provides data access for the Cruise domain.
package repository

import (
	"fmt"

	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
)

// CruiseLineFilter holds optional filter criteria for cruise line listing.
type CruiseLineFilter struct {
	Status  string
	Keyword string // matches name_cn or name_en
	Page    int
	PageSize int
}

// CruiseLineRepository provides data access for CruiseLine.
type CruiseLineRepository struct {
	db *gorm.DB
}

// NewCruiseLineRepository creates a new CruiseLineRepository.
func NewCruiseLineRepository(db *gorm.DB) *CruiseLineRepository {
	return &CruiseLineRepository{db: db}
}

// Create inserts a new cruise line.
func (r *CruiseLineRepository) Create(cl *model.CruiseLine) error {
	return r.db.Create(cl).Error
}

// FindByID returns a cruise line by ID with tenant isolation.
func (r *CruiseLineRepository) FindByID(tenantID, id int64) (*model.CruiseLine, error) {
	var cl model.CruiseLine
	err := r.db.Where("tenant_id = ? AND id = ?", tenantID, id).First(&cl).Error
	if err != nil {
		return nil, err
	}
	return &cl, nil
}

// Update updates a cruise line.
func (r *CruiseLineRepository) Update(cl *model.CruiseLine) error {
	return r.db.Save(cl).Error
}

// Delete performs a soft delete by setting status to disabled.
func (r *CruiseLineRepository) Delete(tenantID, id int64) error {
	return r.db.Model(&model.CruiseLine{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Update("status", model.CruiseLineStatusDisabled).Error
}

// List returns a paginated list of cruise lines with optional filters.
func (r *CruiseLineRepository) List(tenantID int64, filter CruiseLineFilter) ([]model.CruiseLine, int64, error) {
	var cruiseLines []model.CruiseLine
	var total int64

	query := r.db.Where("tenant_id = ?", tenantID)

	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Keyword != "" {
		keyword := fmt.Sprintf("%%%s%%", filter.Keyword)
		query = query.Where("name_cn ILIKE ? OR name_en ILIKE ?", keyword, keyword)
	}

	if err := query.Model(&model.CruiseLine{}).Count(&total).Error; err != nil {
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
	if err := query.Order("id DESC").Offset(offset).Limit(pageSize).Find(&cruiseLines).Error; err != nil {
		return nil, 0, err
	}

	return cruiseLines, total, nil
}
