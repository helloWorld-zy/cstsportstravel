package service

import (
	"fmt"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
	"github.com/travel-booking/server/internal/cruise/repository"
)

// CabinPriceService provides business logic for cabin pricing.
// Implements per-guest manual pricing with optional age-range differentiation.
type CabinPriceService struct {
	priceRepo  *repository.CabinPriceRepository
	sailRepo   *repository.SailingRepository
	catRepo    *repository.CabinCategoryRepository
	sailingSvc *SailingService
	logger     *zap.Logger
}

// NewCabinPriceService creates a new CabinPriceService.
func NewCabinPriceService(
	priceRepo *repository.CabinPriceRepository,
	sailRepo *repository.SailingRepository,
	catRepo *repository.CabinCategoryRepository,
	sailingSvc *SailingService,
	logger *zap.Logger,
) *CabinPriceService {
	return &CabinPriceService{
		priceRepo:  priceRepo,
		sailRepo:   sailRepo,
		catRepo:    catRepo,
		sailingSvc: sailingSvc,
		logger:     logger,
	}
}

// SetPricesRequest holds the request body for setting cabin prices.
type SetPricesRequest struct {
	SailingID       int64                  `json:"sailing_id" binding:"required"`
	CabinCategoryID int64                  `json:"cabin_category_id" binding:"required"`
	Prices          []GuestPriceRequest    `json:"prices" binding:"required,min=1,max=4"`
	AgeRangePrices  []AgeRangeGroupRequest `json:"age_range_prices"`
}

// GuestPriceRequest holds the price for a single guest ordinal.
type GuestPriceRequest struct {
	GuestOrdinal    int16 `json:"guest_ordinal" binding:"required,min=1,max=4"`
	PriceCents      int64 `json:"price_cents" binding:"required,min=0"`
	TaxCents        int64 `json:"tax_cents" binding:"min=0"`
	ServiceFeeCents int64 `json:"service_fee_cents" binding:"min=0"`
}

// AgeRangeGroupRequest holds age range prices for a specific guest ordinal.
type AgeRangeGroupRequest struct {
	GuestOrdinal int16             `json:"guest_ordinal" binding:"required,min=2,max=4"`
	Ranges       []AgeRangeRequest `json:"ranges" binding:"required,min=1"`
}

// AgeRangeRequest holds a single age range price override.
type AgeRangeRequest struct {
	AgeMin          int16   `json:"age_min" binding:"required,min=0"`
	AgeMax          int16   `json:"age_max" binding:"required,min=0"`
	PriceCents      int64   `json:"price_cents" binding:"required,min=0"`
	TaxCents        int64   `json:"tax_cents" binding:"min=0"`
	ServiceFeeCents int64   `json:"service_fee_cents" binding:"min=0"`
	Label           *string `json:"label" binding:"omitempty,max=50"`
}

// CalculatePriceRequest holds the request for real-time price calculation.
type CalculatePriceRequest struct {
	CabinCategoryID int64              `json:"cabin_category_id" binding:"required"`
	Guests          []GuestInfoRequest `json:"guests" binding:"required,min=1,max=4"`
}

// GuestInfoRequest holds guest information for price calculation.
type GuestInfoRequest struct {
	Ordinal int16  `json:"ordinal" binding:"required,min=1,max=4"`
	Age     *int16 `json:"age"` // Optional, used for age-range matching
}

// PriceCalculationResult holds the result of a price calculation.
type PriceCalculationResult struct {
	CabinCategoryID int64              `json:"cabin_category_id"`
	Guests          []GuestPriceResult `json:"guests"`
	TotalCents      int64              `json:"total_cents"`
	TotalDisplay    string             `json:"total_display"`
}

// GuestPriceResult holds the calculated price for a single guest.
type GuestPriceResult struct {
	Ordinal         int16   `json:"ordinal"`
	PriceCents      int64   `json:"price_cents"`
	TaxCents        int64   `json:"tax_cents"`
	ServiceFeeCents int64   `json:"service_fee_cents"`
	AgeRangeLabel   *string `json:"age_range_label,omitempty"`
}

// SetPrices sets cabin prices for a (sailing, cabin_category) combination.
// All 4 guest ordinals must be provided with manually set prices.
func (s *CabinPriceService) SetPrices(tenantID int64, req SetPricesRequest) error {
	// Validate sailing exists
	_, err := s.sailRepo.FindByID(tenantID, req.SailingID)
	if err != nil {
		return fmt.Errorf("sailing not found: %w", err)
	}

	// Validate cabin category exists
	_, err = s.catRepo.FindByID(tenantID, req.CabinCategoryID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("cabin category %d not found", req.CabinCategoryID)
		}
		return err
	}

	// R130: All four guest ordinals must be provided for a cabin category.
	if len(req.Prices) != 4 {
		return fmt.Errorf("cabin prices must contain all 4 guest ordinals, got %d", len(req.Prices))
	}
	ordinals := make(map[int16]struct{}, len(req.Prices))
	for _, p := range req.Prices {
		if p.GuestOrdinal < 1 || p.GuestOrdinal > 4 {
			return fmt.Errorf("invalid guest ordinal %d, must be between 1 and 4", p.GuestOrdinal)
		}
		if _, exists := ordinals[p.GuestOrdinal]; exists {
			return fmt.Errorf("duplicate guest ordinal %d", p.GuestOrdinal)
		}
		ordinals[p.GuestOrdinal] = struct{}{}
	}

	// Build cabin price models
	prices := make([]model.CabinPrice, len(req.Prices))
	for i, p := range req.Prices {
		prices[i] = model.CabinPrice{
			TenantID:        tenantID,
			SailingID:       req.SailingID,
			CabinCategoryID: req.CabinCategoryID,
			GuestOrdinal:    p.GuestOrdinal,
			PriceCents:      p.PriceCents,
			TaxCents:        p.TaxCents,
			ServiceFeeCents: p.ServiceFeeCents,
		}
	}

	// Upsert prices
	if err := s.priceRepo.UpsertPrices(tenantID, req.SailingID, req.CabinCategoryID, prices); err != nil {
		s.logger.Error("failed to upsert cabin prices", zap.Error(err))
		return err
	}

	// Handle age range prices if provided
	if len(req.AgeRangePrices) > 0 {
		// Reload prices to get IDs
		savedPrices, err := s.priceRepo.FindBySailingAndCategory(tenantID, req.SailingID, req.CabinCategoryID)
		if err != nil {
			return err
		}

		// Build map of guest_ordinal -> cabin_price_id
		priceIDMap := make(map[int16]int64)
		for _, sp := range savedPrices {
			priceIDMap[sp.GuestOrdinal] = sp.ID
		}

		for _, ag := range req.AgeRangePrices {
			cabinPriceID, ok := priceIDMap[ag.GuestOrdinal]
			if !ok {
				return fmt.Errorf("guest_ordinal %d not found in prices", ag.GuestOrdinal)
			}

			ageRanges := make([]model.CabinPriceAgeRange, len(ag.Ranges))
			for j, r := range ag.Ranges {
				if r.AgeMin > r.AgeMax {
					return fmt.Errorf("age_min (%d) must be <= age_max (%d)", r.AgeMin, r.AgeMax)
				}
				ageRanges[j] = model.CabinPriceAgeRange{
					TenantID:        tenantID,
					CabinPriceID:    cabinPriceID,
					AgeMin:          r.AgeMin,
					AgeMax:          r.AgeMax,
					PriceCents:      r.PriceCents,
					TaxCents:        r.TaxCents,
					ServiceFeeCents: r.ServiceFeeCents,
					Label:           r.Label,
				}
			}

			if err := s.priceRepo.UpsertAgeRangePrices(tenantID, cabinPriceID, ageRanges); err != nil {
				s.logger.Error("failed to upsert age range prices", zap.Error(err))
				return err
			}
		}
	}

	// Update min price on the sailing
	if err := s.sailRepo.UpdateMinPrice(tenantID, req.SailingID); err != nil {
		s.logger.Warn("failed to update sailing min price", zap.Error(err))
	}

	return nil
}

// GetPrices returns cabin prices for a (sailing, cabin_category) combination.
func (s *CabinPriceService) GetPrices(tenantID, sailingID, cabinCategoryID int64) ([]model.CabinPrice, error) {
	return s.priceRepo.FindBySailingAndCategory(tenantID, sailingID, cabinCategoryID)
}

// GetPricesBySailing returns all cabin prices for a sailing.
func (s *CabinPriceService) GetPricesBySailing(tenantID, sailingID int64) ([]model.CabinPrice, error) {
	return s.priceRepo.FindBySailing(tenantID, sailingID)
}

// CalculatePrice calculates the total price for a set of guests in a cabin category.
// Supports optional age-based price matching when age-range pricing is configured.
func (s *CabinPriceService) CalculatePrice(tenantID, sailingID int64, req CalculatePriceRequest) (*PriceCalculationResult, error) {
	prices, err := s.priceRepo.FindBySailingAndCategory(tenantID, sailingID, req.CabinCategoryID)
	if err != nil {
		return nil, fmt.Errorf("load prices: %w", err)
	}

	if len(prices) == 0 {
		return nil, fmt.Errorf("no prices configured for sailing=%d, category=%d", sailingID, req.CabinCategoryID)
	}

	// Build map of guest_ordinal -> CabinPrice
	priceMap := make(map[int16]*model.CabinPrice)
	for i := range prices {
		priceMap[prices[i].GuestOrdinal] = &prices[i]
	}

	result := &PriceCalculationResult{
		CabinCategoryID: req.CabinCategoryID,
	}

	for _, guest := range req.Guests {
		cp, ok := priceMap[guest.Ordinal]
		if !ok {
			return nil, fmt.Errorf("no price for guest_ordinal %d", guest.Ordinal)
		}

		gpr := GuestPriceResult{
			Ordinal:         guest.Ordinal,
			PriceCents:      cp.PriceCents,
			TaxCents:        cp.TaxCents,
			ServiceFeeCents: cp.ServiceFeeCents,
		}

		// Check age-range pricing if age is provided and ranges exist
		if guest.Age != nil && len(cp.AgeRangePrices) > 0 {
			for _, ar := range cp.AgeRangePrices {
				if ar.MatchesAge(*guest.Age) {
					gpr.PriceCents = ar.PriceCents
					gpr.TaxCents = ar.TaxCents
					gpr.ServiceFeeCents = ar.ServiceFeeCents
					gpr.AgeRangeLabel = ar.Label
					break
				}
			}
		}

		result.Guests = append(result.Guests, gpr)
		result.TotalCents += gpr.PriceCents + gpr.TaxCents + gpr.ServiceFeeCents
	}

	// Format total display
	yuan := result.TotalCents / 100
	fen := result.TotalCents % 100
	result.TotalDisplay = fmt.Sprintf("¥%d.%02d", yuan, fen)

	return result, nil
}
