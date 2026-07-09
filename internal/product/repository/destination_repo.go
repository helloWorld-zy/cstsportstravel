// Package repository provides data access for the Product domain.
package repository

import (
	"fmt"

	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/product/model"
)

// DestinationRepository provides data access for Destination.
type DestinationRepository struct {
	db *gorm.DB
}

// NewDestinationRepository creates a new DestinationRepository.
func NewDestinationRepository(db *gorm.DB) *DestinationRepository {
	return &DestinationRepository{db: db}
}

// FindAll returns active destinations for a tenant ordered by sort_order.
func (r *DestinationRepository) FindAll(tenantID int64) ([]model.Destination, error) {
	var destinations []model.Destination
	err := r.db.Where("tenant_id = ? AND status = ?", tenantID, "active").
		Order("sort_order ASC, id ASC").
		Find(&destinations).Error
	return destinations, err
}

// FindByID returns a destination by its primary key, scoped to a tenant.
func (r *DestinationRepository) FindByID(tenantID, id int64) (*model.Destination, error) {
	var dest model.Destination
	err := r.db.Where("tenant_id = ?", tenantID).First(&dest, id).Error
	if err != nil {
		return nil, err
	}
	return &dest, nil
}

// DestinationWithStats holds a destination with product statistics.
type DestinationWithStats struct {
	model.Destination
	ProductCount int `json:"product_count" gorm:"column:product_count"`
	MinPrice     int `json:"min_price" gorm:"column:min_price"` // cents
}

// FindPopularWithStats returns popular destinations for a tenant enriched with product count and minimum price.
func (r *DestinationRepository) FindPopularWithStats(tenantID int64, limit int) ([]DestinationWithStats, error) {
	var results []DestinationWithStats

	err := r.db.Raw(`
		SELECT
			d.id, d.name, d.province, d.city, d.cover_image, d.description,
			d.sort_order, d.status, d.created_at,
			COUNT(DISTINCT p.id) AS product_count,
			COALESCE(MIN(dd.adult_price), 0) AS min_price
		FROM destination d
		LEFT JOIN product p ON p.tenant_id = ? AND p.status = 'approved'
			AND p.destination_cities::text ILIKE '%' || d.name || '%'
		LEFT JOIN departure_date dd ON dd.product_id = p.id
			AND dd.status = 'open'
			AND dd.departure_date >= CURRENT_DATE
		WHERE d.tenant_id = ? AND d.status = 'active'
		GROUP BY d.id, d.name, d.province, d.city, d.cover_image, d.description,
			d.sort_order, d.status, d.created_at
		HAVING COUNT(DISTINCT p.id) > 0
		ORDER BY d.sort_order ASC, product_count DESC
		LIMIT ?
	`, tenantID, tenantID, limit).Scan(&results).Error

	if err != nil {
		return nil, fmt.Errorf("find popular destinations with stats: %w", err)
	}
	return results, nil
}
