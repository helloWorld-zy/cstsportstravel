package repository

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
)

// SailingFilter holds optional filter criteria for sailing listing.
type SailingFilter struct {
	CruiseShipID     int64
	Status           string
	DepartureDateFrom *time.Time
	DepartureDateTo   *time.Time
	Page             int
	PageSize         int
}

// SailingRepository provides data access for Sailing.
type SailingRepository struct {
	db *gorm.DB
}

// NewSailingRepository creates a new SailingRepository.
func NewSailingRepository(db *gorm.DB) *SailingRepository {
	return &SailingRepository{db: db}
}

// Create inserts a new sailing.
func (r *SailingRepository) Create(sailing *model.Sailing) error {
	return r.db.Create(sailing).Error
}

// FindByID returns a sailing by ID with tenant isolation.
func (r *SailingRepository) FindByID(tenantID, id int64) (*model.Sailing, error) {
	var s model.Sailing
	err := r.db.Where("tenant_id = ? AND id = ?", tenantID, id).First(&s).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// FindByIDWithDetails returns a sailing with ports of call, cabin prices, and inventory loaded.
func (r *SailingRepository) FindByIDWithDetails(tenantID, id int64) (*model.Sailing, error) {
	var s model.Sailing
	err := r.db.Preload("PortsOfCall", func(db *gorm.DB) *gorm.DB {
		return db.Order("port_order ASC")
	}).Preload("CabinPrices", func(db *gorm.DB) *gorm.DB {
		return db.Order("cabin_category_id ASC, guest_ordinal ASC")
	}).Preload("CabinPrices.AgeRangePrices", func(db *gorm.DB) *gorm.DB {
		return db.Order("age_min ASC")
	}).Preload("CabinInventory").
		Where("tenant_id = ? AND id = ?", tenantID, id).
		First(&s).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// Update updates a sailing.
func (r *SailingRepository) Update(sailing *model.Sailing) error {
	return r.db.Save(sailing).Error
}

// List returns a paginated list of sailings with optional filters.
func (r *SailingRepository) List(tenantID int64, filter SailingFilter) ([]model.Sailing, int64, error) {
	var sailings []model.Sailing
	var total int64

	query := r.db.Where("tenant_id = ?", tenantID)

	if filter.CruiseShipID > 0 {
		query = query.Where("cruise_ship_id = ?", filter.CruiseShipID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.DepartureDateFrom != nil {
		query = query.Where("departure_date >= ?", filter.DepartureDateFrom)
	}
	if filter.DepartureDateTo != nil {
		query = query.Where("departure_date <= ?", filter.DepartureDateTo)
	}

	if err := query.Model(&model.Sailing{}).Count(&total).Error; err != nil {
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
	if err := query.Order("departure_date DESC, id DESC").Offset(offset).Limit(pageSize).Find(&sailings).Error; err != nil {
		return nil, 0, err
	}

	return sailings, total, nil
}

// FindBySailingNumber returns a sailing by its unique sailing number.
func (r *SailingRepository) FindBySailingNumber(tenantID int64, sailingNumber string) (*model.Sailing, error) {
	var s model.Sailing
	err := r.db.Where("tenant_id = ? AND sailing_number = ?", tenantID, sailingNumber).First(&s).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// UpdateStatus updates only the status field of a sailing.
func (r *SailingRepository) UpdateStatus(tenantID, id int64, status string) error {
	return r.db.Model(&model.Sailing{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now(),
		}).Error
}

// UpdateMinPrice recalculates and updates the minimum price for a sailing.
func (r *SailingRepository) UpdateMinPrice(tenantID, sailingID int64) error {
	var minPrice int64
	err := r.db.Model(&model.CabinPrice{}).
		Where("tenant_id = ? AND sailing_id = ? AND guest_ordinal = 1", tenantID, sailingID).
		Select("COALESCE(MIN(price_cents), 0)").
		Scan(&minPrice).Error
	if err != nil {
		return fmt.Errorf("query min price: %w", err)
	}

	return r.db.Model(&model.Sailing{}).
		Where("tenant_id = ? AND id = ?", tenantID, sailingID).
		Updates(map[string]interface{}{
			"min_price_cents": minPrice,
			"updated_at":      time.Now(),
		}).Error
}
