package repository

import (
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
)

// CabinPriceRepository provides data access for CabinPrice and CabinPriceAgeRange.
type CabinPriceRepository struct {
	db *gorm.DB
}

// NewCabinPriceRepository creates a new CabinPriceRepository.
func NewCabinPriceRepository(db *gorm.DB) *CabinPriceRepository {
	return &CabinPriceRepository{db: db}
}

// UpsertPrices replaces all cabin prices for a (sailing, cabin_category) combination.
// Creates 4 rows (guest_ordinal 1-4) with manually set prices.
func (r *CabinPriceRepository) UpsertPrices(tenantID, sailingID, cabinCategoryID int64, prices []model.CabinPrice) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Delete existing prices for this combination
		if err := tx.Where("tenant_id = ? AND sailing_id = ? AND cabin_category_id = ?",
			tenantID, sailingID, cabinCategoryID).
			Delete(&model.CabinPrice{}).Error; err != nil {
			return err
		}
		// Delete existing age range prices (cascade will handle, but explicit for clarity)
		if err := tx.Where("tenant_id = ? AND cabin_price_id IN (SELECT id FROM cabin_price WHERE tenant_id = ? AND sailing_id = ? AND cabin_category_id = ?)",
			tenantID, tenantID, sailingID, cabinCategoryID).
			Delete(&model.CabinPriceAgeRange{}).Error; err != nil {
			return err
		}
		// Insert new prices
		if len(prices) > 0 {
			if err := tx.Create(&prices).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// FindBySailingAndCategory returns all cabin prices for a (sailing, cabin_category) combination.
func (r *CabinPriceRepository) FindBySailingAndCategory(tenantID, sailingID, cabinCategoryID int64) ([]model.CabinPrice, error) {
	var prices []model.CabinPrice
	err := r.db.Preload("AgeRangePrices", func(db *gorm.DB) *gorm.DB {
		return db.Order("age_min ASC")
	}).
		Where("tenant_id = ? AND sailing_id = ? AND cabin_category_id = ?", tenantID, sailingID, cabinCategoryID).
		Order("guest_ordinal ASC").
		Find(&prices).Error
	return prices, err
}

// FindBySailing returns all cabin prices for a sailing.
func (r *CabinPriceRepository) FindBySailing(tenantID, sailingID int64) ([]model.CabinPrice, error) {
	var prices []model.CabinPrice
	err := r.db.Preload("AgeRangePrices").
		Where("tenant_id = ? AND sailing_id = ?", tenantID, sailingID).
		Order("cabin_category_id ASC, guest_ordinal ASC").
		Find(&prices).Error
	return prices, err
}

// FindOne returns a single cabin price by (sailing, cabin_category, guest_ordinal).
func (r *CabinPriceRepository) FindOne(tenantID, sailingID, cabinCategoryID int64, guestOrdinal int16) (*model.CabinPrice, error) {
	var cp model.CabinPrice
	err := r.db.Preload("AgeRangePrices", func(db *gorm.DB) *gorm.DB {
		return db.Order("age_min ASC")
	}).
		Where("tenant_id = ? AND sailing_id = ? AND cabin_category_id = ? AND guest_ordinal = ?",
			tenantID, sailingID, cabinCategoryID, guestOrdinal).
		First(&cp).Error
	if err != nil {
		return nil, err
	}
	return &cp, nil
}

// UpsertAgeRangePrices replaces age range prices for a given cabin_price ID.
func (r *CabinPriceRepository) UpsertAgeRangePrices(tenantID, cabinPriceID int64, ranges []model.CabinPriceAgeRange) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Delete existing age ranges for this cabin price
		if err := tx.Where("tenant_id = ? AND cabin_price_id = ?", tenantID, cabinPriceID).
			Delete(&model.CabinPriceAgeRange{}).Error; err != nil {
			return err
		}
		// Insert new age ranges
		if len(ranges) > 0 {
			if err := tx.Create(&ranges).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// FindAgeRangePrices returns age range prices for a given cabin price.
func (r *CabinPriceRepository) FindAgeRangePrices(tenantID, cabinPriceID int64) ([]model.CabinPriceAgeRange, error) {
	var ranges []model.CabinPriceAgeRange
	err := r.db.Where("tenant_id = ? AND cabin_price_id = ?", tenantID, cabinPriceID).
		Order("age_min ASC").
		Find(&ranges).Error
	return ranges, err
}
