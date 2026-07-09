// Package repository provides data access for the Product domain.
package repository

import (
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/product/model"
)

// CategoryRepository provides CRUD operations for Category.
type CategoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository creates a new CategoryRepository.
func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

// FindAll returns categories for a tenant ordered by sort_order.
func (r *CategoryRepository) FindAll(tenantID int64) ([]model.Category, error) {
	var categories []model.Category
	err := r.db.Where("tenant_id = ? AND status = ?", tenantID, "active").
		Order("sort_order ASC, id ASC").
		Find(&categories).Error
	return categories, err
}

// FindByParentID returns child categories of the given parent for a tenant.
func (r *CategoryRepository) FindByParentID(tenantID, parentID int64) ([]model.Category, error) {
	var categories []model.Category
	err := r.db.Where("tenant_id = ? AND parent_id = ? AND status = ?", tenantID, parentID, "active").
		Order("sort_order ASC, id ASC").
		Find(&categories).Error
	return categories, err
}

// FindByID returns a category by its primary key, scoped to a tenant.
func (r *CategoryRepository) FindByID(tenantID, id int64) (*model.Category, error) {
	var category model.Category
	err := r.db.Where("tenant_id = ?", tenantID).First(&category, id).Error
	if err != nil {
		return nil, err
	}
	return &category, nil
}

// FindTree returns the full category tree for a tenant (all active categories).
func (r *CategoryRepository) FindTree(tenantID int64) ([]model.Category, error) {
	var categories []model.Category
	err := r.db.Where("tenant_id = ? AND status = ?", tenantID, "active").
		Order("sort_order ASC, id ASC").
		Find(&categories).Error
	if err != nil {
		return nil, err
	}
	return categories, nil
}
