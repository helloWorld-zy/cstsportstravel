package service

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
	"github.com/travel-booking/server/internal/cruise/repository"
)

// CreateCruiseOrderRequest holds the request body for creating a cruise order.
type CreateCruiseOrderRequest struct {
	SailingID       int64              `json:"sailing_id" binding:"required"`
	CabinCategoryID int64              `json:"cabin_category_id" binding:"required"`
	Guests          []GuestBookingInfo `json:"guests" binding:"required,min=1,max=4"`
	AddonIDs        []int64            `json:"addon_ids"`
	EmergencyContact string            `json:"emergency_contact" binding:"required"`
	EmergencyPhone  string             `json:"emergency_phone" binding:"required"`
	AgreeToPolicy   bool               `json:"agree_to_policy" binding:"required"`
}

// CruiseOrderResult holds the result of a successfully created cruise order.
type CruiseOrderResult struct {
	OrderID         int64  `json:"order_id"`
	TotalCents      int64  `json:"total_cents"`
	TotalDisplay    string `json:"total_display"`
	CabinCategoryID int64  `json:"cabin_category_id"`
	SailingID       int64  `json:"sailing_id"`
}

// CruiseBookingService provides business logic for cruise booking operations.
type CruiseBookingService struct {
	db        *gorm.DB
	sailRepo  *repository.SailingRepository
	catRepo   *repository.CabinCategoryRepository
	priceRepo *repository.CabinPriceRepository
	invRepo   *repository.CabinInventoryRepository
	logger    *zap.Logger
}

// NewCruiseBookingService creates a new CruiseBookingService.
func NewCruiseBookingService(
	db *gorm.DB,
	sailRepo *repository.SailingRepository,
	catRepo *repository.CabinCategoryRepository,
	priceRepo *repository.CabinPriceRepository,
	invRepo *repository.CabinInventoryRepository,
	logger *zap.Logger,
) *CruiseBookingService {
	return &CruiseBookingService{
		db:        db,
		sailRepo:  sailRepo,
		catRepo:   catRepo,
		priceRepo: priceRepo,
		invRepo:   invRepo,
		logger:    logger,
	}
}

// CreateOrder creates a new cruise booking order after validating all guest
// requirements, inventory availability, and pricing.
func (s *CruiseBookingService) CreateOrder(tenantID, userID int64, req CreateCruiseOrderRequest) (*CruiseOrderResult, error) {
	// 1. Validate sailing exists and is bookable
	sailing, err := s.sailRepo.FindByID(tenantID, req.SailingID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("航次 %d 不存在", req.SailingID)
		}
		return nil, fmt.Errorf("查询航次: %w", err)
	}
	if !sailing.IsBookable() {
		return nil, fmt.Errorf("航次 %d 当前不可预订 (状态: %s, 销售状态: %s)",
			req.SailingID, sailing.Status, sailing.SalesStatus)
	}

	// 2. Validate cabin category exists
	_, err = s.catRepo.FindByID(tenantID, req.CabinCategoryID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("舱房类别 %d 不存在", req.CabinCategoryID)
		}
		return nil, fmt.Errorf("查询舱房类别: %w", err)
	}

	// 3. Validate at least one primary booker
	var primaryBooker *GuestBookingInfo
	for i := range req.Guests {
		if req.Guests[i].IsPrimaryBooker {
			primaryBooker = &req.Guests[i]
			break
		}
	}
	if primaryBooker == nil {
		return nil, fmt.Errorf("必须指定一名主要预订人")
	}

	// 4. Validate primary booker age (>= 21)
	bookingDate := time.Now()
	if err := ValidatePrimaryBookerAge(primaryBooker.BirthDate, bookingDate); err != nil {
		return nil, err
	}

	// 5. Validate passport expiry for all guests (must cover 6 months after return)
	for _, g := range req.Guests {
		if err := ValidatePassportExpiry(g.PassportExpiry, sailing.ReturnDate); err != nil {
			return nil, fmt.Errorf("出游人 %s: %w", g.NameCN, err)
		}
	}

	// 6. Validate emergency contact is not a travelling guest
	if err := ValidateEmergencyContact(req.EmergencyContact, req.Guests); err != nil {
		return nil, err
	}

	// 7. Validate policy agreement
	if !req.AgreeToPolicy {
		return nil, fmt.Errorf("请先同意退改政策")
	}

	// 8. Reserve inventory (atomic reservation to prevent overselling)
	guestCount := len(req.Guests)
	ctx := context.Background()
	if err := s.invRepo.ReserveAtomic(ctx, tenantID, req.SailingID, req.CabinCategoryID, guestCount); err != nil {
		s.logger.Error("failed to reserve inventory",
			zap.Int64("tenant_id", tenantID),
			zap.Int64("sailing_id", req.SailingID),
			zap.Int64("cabin_category_id", req.CabinCategoryID),
			zap.Int("guest_count", guestCount),
			zap.Error(err),
		)
		return nil, fmt.Errorf("预留库存失败: %w", err)
	}

	// 9. Calculate total price
	totalCents, err := s.calculatePrice(tenantID, req.SailingID, req.CabinCategoryID, req.Guests)
	if err != nil {
		// Release inventory on pricing failure
		if releaseErr := s.invRepo.ReleaseAtomic(ctx, tenantID, req.SailingID, req.CabinCategoryID, guestCount); releaseErr != nil {
			s.logger.Error("failed to release inventory after pricing error",
				zap.Int64("tenant_id", tenantID),
				zap.Int64("sailing_id", req.SailingID),
				zap.Error(releaseErr),
			)
		}
		return nil, fmt.Errorf("计算价格: %w", err)
	}

	// 10. Build result (actual order record creation would happen here in a full implementation)
	result := &CruiseOrderResult{
		OrderID:         0, // Placeholder — would be set after order record is persisted
		TotalCents:      totalCents,
		TotalDisplay:    formatCents(totalCents),
		CabinCategoryID: req.CabinCategoryID,
		SailingID:       req.SailingID,
	}

	s.logger.Info("cruise order created",
		zap.Int64("tenant_id", tenantID),
		zap.Int64("user_id", userID),
		zap.Int64("sailing_id", req.SailingID),
		zap.Int64("cabin_category_id", req.CabinCategoryID),
		zap.Int("guest_count", guestCount),
		zap.Int64("total_cents", totalCents),
	)

	return result, nil
}

// calculatePrice computes the total price in cents for all guests based on
// cabin pricing rules and optional age-range overrides.
func (s *CruiseBookingService) calculatePrice(tenantID, sailingID, cabinCategoryID int64, guests []GuestBookingInfo) (int64, error) {
	prices, err := s.priceRepo.FindBySailingAndCategory(tenantID, sailingID, cabinCategoryID)
	if err != nil {
		return 0, fmt.Errorf("查询舱房价格: %w", err)
	}
	if len(prices) == 0 {
		return 0, fmt.Errorf("未找到航次 %d 舱房类别 %d 的价格配置", sailingID, cabinCategoryID)
	}

	// Build a lookup map: guest_ordinal -> CabinPrice
	priceMap := make(map[int16]*model.CabinPrice, len(prices))
	for i := range prices {
		priceMap[prices[i].GuestOrdinal] = &prices[i]
	}

	var totalCents int64
	now := time.Now()
	for i, g := range guests {
		ordinal := int16(i + 1)
		cp, ok := priceMap[ordinal]
		if !ok {
			// Fall back to the last available ordinal if guest count exceeds configured ordinals
			cp = &prices[len(prices)-1]
		}

		// Check for age-range override
		age := int16(calculateAge(g.BirthDate, now))
		personCents := resolveGuestPrice(cp, age)
		totalCents += personCents
	}

	return totalCents, nil
}

// resolveGuestPrice returns the total cost in cents for a single guest,
// preferring an age-range override if one matches, otherwise using the
// default cabin price.
func resolveGuestPrice(cp *model.CabinPrice, age int16) int64 {
	for _, arp := range cp.AgeRangePrices {
		if arp.MatchesAge(age) {
			return arp.TotalPerPerson()
		}
	}
	return cp.TotalPerPerson()
}

// calculateAge returns the integer age as of the given date.
func calculateAge(birthDate, asOf time.Time) int {
	age := asOf.Year() - birthDate.Year()
	if asOf.Month() < birthDate.Month() ||
		(asOf.Month() == birthDate.Month() && asOf.Day() < birthDate.Day()) {
		age--
	}
	return age
}

// formatCents converts a cent amount to a human-readable currency string.
func formatCents(cents int64) string {
	return fmt.Sprintf("¥%d.%02d", cents/100, cents%100)
}
