// Package service provides business logic for the Marketing domain.
package service

import (
	"context"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/marketing/domain"
	"github.com/travel-booking/server/internal/marketing/repository"
)

// ActivityEngine provides promotion activity calculation and matching.
type ActivityEngine struct {
	activityRepo *repository.PromotionActivityRepository
	db           *gorm.DB
	logger       *zap.Logger
}

// NewActivityEngine creates a new ActivityEngine.
func NewActivityEngine(
	activityRepo *repository.PromotionActivityRepository,
	db *gorm.DB,
	logger *zap.Logger,
) *ActivityEngine {
	return &ActivityEngine{
		activityRepo: activityRepo,
		db:           db,
		logger:       logger,
	}
}

// DiscountResult represents the result of activity discount calculation. All
// monetary amounts are in integer cents.
type DiscountResult struct {
	ActivityID     int64  `json:"activity_id"`
	ActivityName   string `json:"activity_name"`
	ActivityType   string `json:"activity_type"`
	DiscountAmount int64  `json:"discount_amount"`
	FlashPrice     int64  `json:"flash_price,omitempty"`     // For flash sale
	Message        string `json:"message"`
}

// CalculateFlashSaleDiscount calculates the discount for a flash sale activity.
func (e *ActivityEngine) CalculateFlashSaleDiscount(
	activity *domain.PromotionActivity,
	originalPriceCents int64,
) (*DiscountResult, error) {
	rule, err := activity.ParseFlashSaleRule()
	if err != nil {
		return nil, err
	}

	discount := originalPriceCents - rule.FlashPriceCents
	if discount < 0 {
		discount = 0
	}

	return &DiscountResult{
		ActivityID:     activity.ID,
		ActivityName:   activity.ActivityName,
		ActivityType:   activity.ActivityType,
		DiscountAmount: discount,
		FlashPrice:     rule.FlashPriceCents,
		Message:        "Flash sale discount applied",
	}, nil
}

// CalculateFullReductionDiscount calculates the discount for a full-reduction activity.
func (e *ActivityEngine) CalculateFullReductionDiscount(
	activity *domain.PromotionActivity,
	orderAmountCents int64,
) (*DiscountResult, error) {
	rule, err := activity.ParseFullReductionRule()
	if err != nil {
		return nil, err
	}

	// Find the best applicable tier (highest discount for the order amount)
	var bestDiscount int64
	for _, tier := range rule.Tiers {
		if orderAmountCents >= tier.ThresholdCents && tier.DiscountCents > bestDiscount {
			bestDiscount = tier.DiscountCents
		}
	}

	if bestDiscount == 0 {
		return &DiscountResult{
			ActivityID:   activity.ID,
			ActivityName: activity.ActivityName,
			ActivityType: activity.ActivityType,
			Message:      "Order does not meet any reduction tier",
		}, nil
	}

	return &DiscountResult{
		ActivityID:     activity.ID,
		ActivityName:   activity.ActivityName,
		ActivityType:   activity.ActivityType,
		DiscountAmount: bestDiscount,
		Message:        "Full reduction discount applied",
	}, nil
}

// CalculateEarlyBirdDiscount calculates the discount for an early-bird activity.
func (e *ActivityEngine) CalculateEarlyBirdDiscount(
	activity *domain.PromotionActivity,
	orderAmountCents int64,
	departureDate time.Time,
) (*DiscountResult, error) {
	rule, err := activity.ParseEarlyBirdRule()
	if err != nil {
		return nil, err
	}

	// Calculate days before departure
	now := time.Now()
	daysBefore := int(departureDate.Sub(now).Hours() / 24)
	if daysBefore < 0 {
		return &DiscountResult{
			ActivityID:   activity.ID,
			ActivityName: activity.ActivityName,
			ActivityType: activity.ActivityType,
			Message:      "Departure date has passed",
		}, nil
	}

	// Find the best matching tier (most days before departure that applies)
	var bestRate int64
	var bestDays int
	for _, tier := range rule.Tiers {
		if daysBefore >= tier.DaysBeforeDeparture && tier.DaysBeforeDeparture > bestDays {
			bestRate = tier.Rate
			bestDays = tier.DaysBeforeDeparture
		}
	}

	if bestRate == 0 || bestRate >= 100 {
		return &DiscountResult{
			ActivityID:   activity.ID,
			ActivityName: activity.ActivityName,
			ActivityType: activity.ActivityType,
			Message:      "No early bird tier matches",
		}, nil
	}

	discount := orderAmountCents * (100 - bestRate) / 100

	return &DiscountResult{
		ActivityID:     activity.ID,
		ActivityName:   activity.ActivityName,
		ActivityType:   activity.ActivityType,
		DiscountAmount: discount,
		Message:        "Early bird discount applied",
	}, nil
}

// CalculateBestDiscount finds the best discount across all active activities for a product.
func (e *ActivityEngine) CalculateBestDiscount(
	tenantID, productID int64,
	orderAmountCents int64,
	departureDate *time.Time,
) (*DiscountResult, error) {
	now := time.Now()
	activities, err := e.activityRepo.FindActiveByProduct(tenantID, productID, now)
	if err != nil {
		return nil, err
	}

	var bestResult *DiscountResult
	for _, activity := range activities {
		var result *DiscountResult

		switch activity.ActivityType {
		case domain.ActivityTypeFlashSale:
			result, err = e.CalculateFlashSaleDiscount(&activity, orderAmountCents)
		case domain.ActivityTypeFullReduction:
			result, err = e.CalculateFullReductionDiscount(&activity, orderAmountCents)
		case domain.ActivityTypeEarlyBird:
			if departureDate != nil {
				result, err = e.CalculateEarlyBirdDiscount(&activity, orderAmountCents, *departureDate)
			}
		}

		if err != nil {
			e.logger.Warn("failed to calculate activity discount",
				zap.Int64("activity_id", activity.ID),
				zap.Error(err))
			continue
		}

		if result != nil && result.DiscountAmount > 0 {
			if bestResult == nil || result.DiscountAmount > bestResult.DiscountAmount {
				bestResult = result
			}
		}
	}

	return bestResult, nil
}

// DeductActivityStock atomically deducts (or pre-deducts) promotion activity
// stock. It returns ErrNoActivityStock if no stock remains.
func (e *ActivityEngine) DeductActivityStock(ctx context.Context, activityID int64, quantity int) error {
	if quantity <= 0 {
		return nil
	}
	result := e.db.WithContext(ctx).Model(&domain.PromotionActivity{}).
		Where("id = ? AND (activity_stock IS NULL OR activity_stock - used_stock >= ?)", activityID, quantity).
		Updates(map[string]interface{}{
			"used_stock": gorm.Expr("used_stock + ?", quantity),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNoActivityStock
	}
	return nil
}

// ReturnActivityStock returns previously deducted promotion activity stock.
func (e *ActivityEngine) ReturnActivityStock(ctx context.Context, activityID int64, quantity int) error {
	if quantity <= 0 {
		return nil
	}
	return e.db.WithContext(ctx).Model(&domain.PromotionActivity{}).
		Where("id = ?", activityID).
		UpdateColumn("used_stock", gorm.Expr("GREATEST(used_stock - ?, 0)", quantity)).Error
}
