// Package service provides business logic for the Cruise domain.
package service

import (
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
	"github.com/travel-booking/server/internal/cruise/repository"
)

// CruiseSearchService provides C端 search and browsing logic.
type CruiseSearchService struct {
	db           *gorm.DB
	sailRepo     *repository.SailingRepository
	shipRepo     *repository.CruiseShipRepository
	catRepo      *repository.CabinCategoryRepository
	priceRepo    *repository.CabinPriceRepository
	invRepo      *repository.CabinInventoryRepository
	facilityRepo *repository.CruiseFacilityRepository
	logger       *zap.Logger
}

// NewCruiseSearchService creates a new CruiseSearchService.
func NewCruiseSearchService(
	db *gorm.DB,
	sailRepo *repository.SailingRepository,
	shipRepo *repository.CruiseShipRepository,
	catRepo *repository.CabinCategoryRepository,
	priceRepo *repository.CabinPriceRepository,
	invRepo *repository.CabinInventoryRepository,
	facilityRepo *repository.CruiseFacilityRepository,
	logger *zap.Logger,
) *CruiseSearchService {
	return &CruiseSearchService{
		db:           db,
		sailRepo:     sailRepo,
		shipRepo:     shipRepo,
		catRepo:      catRepo,
		priceRepo:    priceRepo,
		invRepo:      invRepo,
		facilityRepo: facilityRepo,
		logger:       logger,
	}
}

// SearchFilter holds C端 search filter criteria.
type SearchFilter struct {
	RouteArea     string `form:"route_area"`
	DeparturePort string `form:"departure_port"`
	DateFrom      string `form:"date_from"`
	DateTo        string `form:"date_to"`
	DurationDays  int    `form:"duration_days"`
	CruiseLineID  int64  `form:"cruise_line_id"`
	PriceMin      int64  `form:"price_min"`
	PriceMax      int64  `form:"price_max"`
	SortBy        string `form:"sort_by"` // price_asc, price_desc, date_asc, date_desc, duration_asc, duration_desc
	Page          int    `form:"page"`
	PageSize      int    `form:"page_size"`
}

// SetDefaults applies default values and bounds to the filter.
func (f *SearchFilter) SetDefaults() {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 || f.PageSize > 100 {
		f.PageSize = 20
	}
}

// SearchResultItem represents a single sailing in search results.
type SearchResultItem struct {
	SailingID       int64   `json:"sailing_id"`
	SailingNumber   string  `json:"sailing_number"`
	RouteName       string  `json:"route_name"`
	ShipNameCN      string  `json:"ship_name_cn"`
	ShipNameEN      string  `json:"ship_name_en"`
	DepartureDate   string  `json:"departure_date"`
	ReturnDate      string  `json:"return_date"`
	DurationDays    int     `json:"duration_days"`
	DeparturePort   string  `json:"departure_port"`
	MinPriceCents   int64   `json:"min_price_cents"`
	MinPriceDisplay string  `json:"min_price_display"`
	RouteMapURL     *string `json:"route_map_url,omitempty"`
	PromoTag        *string `json:"promo_tag,omitempty"`
}

// SearchResponse is the paginated search result.
type SearchResponse struct {
	Items    []SearchResultItem `json:"items"`
	Total    int64              `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"page_size"`
}

// Search performs a cruise product search with filters.
func (s *CruiseSearchService) Search(tenantID int64, filter SearchFilter) (*SearchResponse, error) {
	filter.SetDefaults()

	query := s.db.Table("sailing AS s").
		Select(`s.id AS sailing_id, s.sailing_number, s.route_name,
			cs.name_cn AS ship_name_cn, cs.name_en AS ship_name_en,
			s.departure_date, s.return_date, s.duration_days,
			s.departure_port, s.min_price_cents, s.route_map_url`).
		Joins("JOIN cruise_ship cs ON cs.id = s.cruise_ship_id AND cs.tenant_id = s.tenant_id").
		Where("s.tenant_id = ?", tenantID).
		Where("s.status = ?", model.SailingStatusOnSale).
		Where("s.sales_status = ?", model.SalesStatusOpen)

	// Apply filters
	if filter.DeparturePort != "" {
		query = query.Where("s.departure_port = ?", filter.DeparturePort)
	}
	if filter.DateFrom != "" {
		query = query.Where("s.departure_date >= ?", filter.DateFrom)
	}
	if filter.DateTo != "" {
		query = query.Where("s.departure_date <= ?", filter.DateTo)
	}
	if filter.DurationDays > 0 {
		query = query.Where("s.duration_days = ?", filter.DurationDays)
	}
	if filter.CruiseLineID > 0 {
		query = query.Where("cs.cruise_line_id = ?", filter.CruiseLineID)
	}
	if filter.PriceMin > 0 {
		query = query.Where("s.min_price_cents >= ?", filter.PriceMin)
	}
	if filter.PriceMax > 0 {
		query = query.Where("s.min_price_cents <= ?", filter.PriceMax)
	}

	// Route area filter — matches against route_name
	if filter.RouteArea != "" {
		query = query.Where("s.route_name LIKE ?", "%"+filter.RouteArea+"%")
	}

	// Count total
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("count search results: %w", err)
	}

	// Sort
	switch filter.SortBy {
	case "price_asc":
		query = query.Order("s.min_price_cents ASC")
	case "price_desc":
		query = query.Order("s.min_price_cents DESC")
	case "date_asc":
		query = query.Order("s.departure_date ASC")
	case "duration_asc":
		query = query.Order("s.duration_days ASC")
	case "duration_desc":
		query = query.Order("s.duration_days DESC")
	default: // date_desc
		query = query.Order("s.departure_date DESC")
	}

	// Paginate
	offset := (filter.Page - 1) * filter.PageSize
	query = query.Offset(offset).Limit(filter.PageSize)

	var items []SearchResultItem
	if err := query.Scan(&items).Error; err != nil {
		return nil, fmt.Errorf("execute search: %w", err)
	}

	// Format price display
	for i := range items {
		items[i].MinPriceDisplay = FormatCents(items[i].MinPriceCents)
	}

	return &SearchResponse{
		Items:    items,
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.PageSize,
	}, nil
}

// CalendarEntry represents one day in the sailing calendar.
type CalendarEntry struct {
	Date            string `json:"date"`
	MinPriceCents   int64  `json:"min_price_cents"`
	MinPriceDisplay string `json:"min_price_display"`
	StockStatus     string `json:"stock_status"` // sufficient, tight, sold_out
	SailingID       int64  `json:"sailing_id"`
}

// GetCalendar returns calendar view data for a cruise ship's upcoming sailings.
func (s *CruiseSearchService) GetCalendar(tenantID, cruiseShipID int64) ([]CalendarEntry, error) {
	var sailings []model.Sailing
	err := s.db.Where("tenant_id = ? AND cruise_ship_id = ? AND status = ? AND departure_date >= ?",
		tenantID, cruiseShipID, model.SailingStatusOnSale, time.Now()).
		Order("departure_date ASC").
		Find(&sailings).Error
	if err != nil {
		return nil, fmt.Errorf("load sailings for calendar: %w", err)
	}

	var entries []CalendarEntry

	// R134: Batch-load inventory for all sailings to avoid N+1 queries.
	sailingIDs := make([]int64, 0, len(sailings))
	for _, sl := range sailings {
		sailingIDs = append(sailingIDs, sl.ID)
	}
	type invRow struct {
		SailingID      int64
		AvailableCount int
	}
	var invRows []invRow
	s.db.Table("cabin_inventory").
		Select("sailing_id, COALESCE(SUM(total_count - sold_count - reserved_count - maintenance_count), 0) AS available_count").
		Where("tenant_id = ? AND sailing_id IN ?", tenantID, sailingIDs).
		Group("sailing_id").
		Scan(&invRows)
	availableBySailing := make(map[int64]int, len(invRows))
	for _, row := range invRows {
		availableBySailing[row.SailingID] = row.AvailableCount
	}

	for _, sl := range sailings {
		stockStatus := model.GetStockStatus(availableBySailing[sl.ID])

		entries = append(entries, CalendarEntry{
			Date:            sl.DepartureDate.Format("2006-01-02"),
			MinPriceCents:   sl.MinPriceCents,
			MinPriceDisplay: FormatCents(sl.MinPriceCents),
			StockStatus:     stockStatus,
			SailingID:       sl.ID,
		})
	}

	return entries, nil
}

// ShipDetailResponse is the C端 ship detail response.
type ShipDetailResponse struct {
	ID                int64                `json:"id"`
	NameCN            string               `json:"name_cn"`
	NameEN            string               `json:"name_en"`
	GrossTonnage      int                  `json:"gross_tonnage"`
	PassengerCapacity int                  `json:"passenger_capacity"`
	CrewCount         int                  `json:"crew_count"`
	CabinCount        int                  `json:"cabin_count"`
	MaidenYear        int                  `json:"maiden_year"`
	DeckCount         int                  `json:"deck_count"`
	LengthMeters      *float64             `json:"length_meters,omitempty"`
	SpeedKnots        *float64             `json:"speed_knots,omitempty"`
	HeroMedia         json.RawMessage      `json:"hero_media,omitempty"`
	PromoHeadline     *string              `json:"promo_headline,omitempty"`
	PromoSubheadline  *string              `json:"promo_subheadline,omitempty"`
	CompanyBackground *string              `json:"company_background,omitempty"`
	Highlights        json.RawMessage      `json:"highlights,omitempty"`
	DeckPlanURL       *string              `json:"deck_plan_url,omitempty"`
	Facilities        []FacilityByCategory `json:"facilities"`
	UpcomingSailings  []SearchResultItem   `json:"upcoming_sailings"`
}

// FacilityByCategory groups facilities by category.
type FacilityByCategory struct {
	CategoryCode string                 `json:"category_code"`
	CategoryName string                 `json:"category_name"`
	Facilities   []model.CruiseFacility `json:"facilities"`
}

// GetShipDetail returns full ship detail for C端 display.
func (s *CruiseSearchService) GetShipDetail(tenantID, shipID int64) (*ShipDetailResponse, error) {
	var ship model.CruiseShip
	if err := s.db.Where("tenant_id = ? AND id = ?", tenantID, shipID).First(&ship).Error; err != nil {
		return nil, fmt.Errorf("ship not found: %w", err)
	}

	// Load facilities grouped by category
	var facilities []model.CruiseFacility
	s.db.Where("tenant_id = ? AND cruise_ship_id = ?", tenantID, shipID).
		Order("category_code ASC, name_cn ASC").
		Find(&facilities)

	facilityGroups := groupFacilitiesByCategory(facilities)

	// Load upcoming sailings
	var sailings []model.Sailing
	s.db.Where("tenant_id = ? AND cruise_ship_id = ? AND status = ? AND departure_date >= ?",
		tenantID, shipID, model.SailingStatusOnSale, time.Now()).
		Order("departure_date ASC").
		Limit(20).
		Find(&sailings)

	var upcomingItems []SearchResultItem
	for _, sl := range sailings {
		upcomingItems = append(upcomingItems, SearchResultItem{
			SailingID:       sl.ID,
			SailingNumber:   sl.SailingNumber,
			RouteName:       sl.RouteName,
			DepartureDate:   sl.DepartureDate.Format("2006-01-02"),
			ReturnDate:      sl.ReturnDate.Format("2006-01-02"),
			DurationDays:    sl.DurationDays,
			DeparturePort:   sl.DeparturePort,
			MinPriceCents:   sl.MinPriceCents,
			MinPriceDisplay: FormatCents(sl.MinPriceCents),
			RouteMapURL:     sl.RouteMapURL,
		})
	}

	return &ShipDetailResponse{
		ID:                ship.ID,
		NameCN:            ship.NameCN,
		NameEN:            ship.NameEN,
		GrossTonnage:      ship.GrossTonnage,
		PassengerCapacity: ship.PassengerCapacity,
		CrewCount:         ship.CrewCount,
		CabinCount:        ship.CabinCount,
		MaidenYear:        ship.MaidenYear,
		DeckCount:         ship.DeckCount,
		LengthMeters:      ship.LengthMeters,
		SpeedKnots:        ship.SpeedKnots,
		HeroMedia:         ship.HeroMedia,
		PromoHeadline:     ship.PromoHeadline,
		PromoSubheadline:  ship.PromoSubheadline,
		CompanyBackground: ship.CompanyBackground,
		Highlights:        ship.Highlights,
		DeckPlanURL:       ship.DeckPlanURL,
		Facilities:        facilityGroups,
		UpcomingSailings:  upcomingItems,
	}, nil
}

// CabinComparisonCategory represents a main cabin type with sub-types for comparison.
type CabinComparisonCategory struct {
	Code     string                   `json:"code"`
	NameCN   string                   `json:"name_cn"`
	NameEN   string                   `json:"name_en"`
	SubTypes []CabinComparisonSubType `json:"sub_types"`
}

// CabinComparisonSubType is a single cabin sub-type in comparison.
type CabinComparisonSubType struct {
	SubTypeCode      string          `json:"sub_type_code"`
	SubTypeNameCN    string          `json:"sub_type_name_cn"`
	SubTypeNameEN    string          `json:"sub_type_name_en"`
	AreaSQM          float64         `json:"area_sqm"`
	HasBalcony       bool            `json:"has_balcony"`
	BalconyAreaSQM   *float64        `json:"balcony_area_sqm,omitempty"`
	ViewType         string          `json:"view_type"`
	MaxOccupancy     int             `json:"max_occupancy"`
	BedConfig        json.RawMessage `json:"bed_config"`
	Facilities       json.RawMessage `json:"facilities"`
	PriceFromCents   int64           `json:"price_from_cents"`
	PriceFromDisplay string          `json:"price_from_display"`
}

// GetCabinComparison returns cabin categories grouped by main type for comparison.
func (s *CruiseSearchService) GetCabinComparison(tenantID, sailingID int64) ([]CabinComparisonCategory, error) {
	// Get sailing to find ship ID
	sailing, err := s.sailRepo.FindByID(tenantID, sailingID)
	if err != nil {
		return nil, fmt.Errorf("sailing not found: %w", err)
	}

	// Load cabin categories for this ship
	categories, err := s.catRepo.ListByShip(tenantID, sailing.CruiseShipID)
	if err != nil {
		return nil, fmt.Errorf("load categories: %w", err)
	}

	// Load prices for this sailing
	prices, err := s.priceRepo.FindBySailing(tenantID, sailingID)
	if err != nil {
		return nil, fmt.Errorf("load prices: %w", err)
	}

	// Build price map: cabin_category_id → min price (ordinal 1)
	priceMap := make(map[int64]int64)
	for _, p := range prices {
		if p.GuestOrdinal == 1 {
			if existing, ok := priceMap[p.CabinCategoryID]; !ok || p.PriceCents < existing {
				priceMap[p.CabinCategoryID] = p.PriceCents
			}
		}
	}

	// Group by main type code
	groupMap := make(map[string]*CabinComparisonCategory)
	for _, cat := range categories {
		code := cat.Code
		if _, ok := groupMap[code]; !ok {
			groupMap[code] = &CabinComparisonCategory{
				Code:   code,
				NameCN: cat.NameCN,
				NameEN: cat.NameEN,
			}
		}

		subTypeCode := ""
		subTypeNameCN := cat.NameCN
		subTypeNameEN := cat.NameEN
		if cat.SubTypeCode != nil {
			subTypeCode = *cat.SubTypeCode
		}
		if cat.SubTypeNameCN != nil {
			subTypeNameCN = *cat.SubTypeNameCN
		}
		if cat.SubTypeNameEN != nil {
			subTypeNameEN = *cat.SubTypeNameEN
		}

		priceFrom := priceMap[cat.ID]
		st := CabinComparisonSubType{
			SubTypeCode:      subTypeCode,
			SubTypeNameCN:    subTypeNameCN,
			SubTypeNameEN:    subTypeNameEN,
			AreaSQM:          cat.MinAreaSQM,
			HasBalcony:       cat.HasBalcony,
			BalconyAreaSQM:   cat.BalconyAreaSQM,
			ViewType:         cat.ViewType,
			MaxOccupancy:     cat.MaxOccupancy,
			BedConfig:        cat.BedConfig,
			Facilities:       cat.Facilities,
			PriceFromCents:   priceFrom,
			PriceFromDisplay: FormatCents(priceFrom),
		}

		groupMap[code].SubTypes = append(groupMap[code].SubTypes, st)
	}

	// Convert map to ordered slice
	var result []CabinComparisonCategory
	for _, code := range []string{model.CabinTypeInterior, model.CabinTypeOceanView, model.CabinTypeBalcony, model.CabinTypeSuite} {
		if group, ok := groupMap[code]; ok {
			result = append(result, *group)
		}
	}

	return result, nil
}

// FormatCents formats cents to ¥X.XX display string.
func FormatCents(cents int64) string {
	yuan := cents / 100
	fen := cents % 100
	return fmt.Sprintf("¥%d.%02d", yuan, fen)
}

// GetStockStatus returns stock status string based on available count.
func GetStockStatus(available int) string {
	return model.GetStockStatus(available)
}

// groupFacilitiesByCategory groups facilities by their category code.
func groupFacilitiesByCategory(facilities []model.CruiseFacility) []FacilityByCategory {
	categoryNames := map[string]string{
		"DIN": "餐厅", "BAR": "酒吧", "ENT": "娱乐", "WEL": "健身水疗",
		"POL": "泳池", "SHO": "购物", "KID": "儿童", "OUT": "户外",
		"PUB": "公共", "MED": "医疗", "SVC": "服务",
	}

	groupMap := make(map[string]*FacilityByCategory)
	order := []string{"DIN", "BAR", "ENT", "WEL", "POL", "SHO", "KID", "OUT", "PUB", "MED", "SVC"}

	for _, f := range facilities {
		code := f.CategoryCode
		if _, ok := groupMap[code]; !ok {
			name := categoryNames[code]
			if name == "" {
				name = code
			}
			groupMap[code] = &FacilityByCategory{
				CategoryCode: code,
				CategoryName: name,
			}
		}
		groupMap[code].Facilities = append(groupMap[code].Facilities, f)
	}

	var result []FacilityByCategory
	for _, code := range order {
		if group, ok := groupMap[code]; ok {
			result = append(result, *group)
		}
	}
	return result
}

// CalculatePriceFromData calculates price from pre-loaded data (for testing without DB).
func CalculatePriceFromData(prices []model.CabinPrice, req CalculatePriceRequest) *PriceCalculationResult {
	if len(prices) == 0 {
		return nil
	}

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
			return nil
		}

		gpr := GuestPriceResult{
			Ordinal:         guest.Ordinal,
			PriceCents:      cp.PriceCents,
			TaxCents:        cp.TaxCents,
			ServiceFeeCents: cp.ServiceFeeCents,
		}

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

	yuan := result.TotalCents / 100
	fen := result.TotalCents % 100
	result.TotalDisplay = fmt.Sprintf("¥%d.%02d", yuan, fen)

	return result
}
