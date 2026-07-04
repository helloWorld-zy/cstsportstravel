package service

import (
	"fmt"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// AddonType constants
const (
	AddonTypeDrinkPackage    = "drink_package"
	AddonTypeWiFi            = "wifi"
	AddonTypeShoreExcursion  = "shore_excursion"
	AddonTypeSpecialtyDining = "specialty_dining"
)

// Addon represents a cruise add-on service.
type Addon struct {
	ID          int64  `json:"id"`
	TenantID    int64  `json:"tenant_id"`
	SailingID   int64  `json:"sailing_id"`
	Type        string `json:"type"`
	NameCN      string `json:"name_cn"`
	NameEN      string `json:"name_en"`
	Description string `json:"description"`
	PriceCents  int64  `json:"price_cents"`
	IsActive    bool   `json:"is_active"`
}

// AddonService provides business logic for add-on services.
type AddonService struct {
	db     *gorm.DB
	logger *zap.Logger
}

func NewAddonService(db *gorm.DB, logger *zap.Logger) *AddonService {
	return &AddonService{db: db, logger: logger}
}

// ListBySailing returns active add-ons for a sailing.
func (s *AddonService) ListBySailing(tenantID, sailingID int64) ([]Addon, error) {
	var addons []Addon
	// Query from a cruise_addon table (to be created in migration)
	// For now, query using raw SQL against a future table
	err := s.db.Table("cruise_addon").
		Where("tenant_id = ? AND sailing_id = ? AND is_active = true", tenantID, sailingID).
		Order("type ASC, price_cents ASC").
		Find(&addons).Error
	if err != nil {
		return nil, fmt.Errorf("list addons: %w", err)
	}
	return addons, nil
}

// CalculateAddonsTotal calculates the total price for selected add-ons.
func (s *AddonService) CalculateAddonsTotal(tenantID int64, addonIDs []int64) (int64, error) {
	if len(addonIDs) == 0 {
		return 0, nil
	}
	var total int64
	err := s.db.Table("cruise_addon").
		Where("tenant_id = ? AND id IN ? AND is_active = true", tenantID, addonIDs).
		Select("COALESCE(SUM(price_cents), 0)").
		Scan(&total).Error
	if err != nil {
		return 0, fmt.Errorf("calculate addons total: %w", err)
	}
	return total, nil
}
