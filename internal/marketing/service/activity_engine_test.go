package service

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/travel-booking/server/internal/marketing/domain"
)

func TestCalculateFlashSaleDiscount(t *testing.T) {
	engine := &ActivityEngine{}

	rule := domain.FlashSaleRule{
		FlashPriceCents: 9990,
		ActivityStock:   50,
		PerUserLimit:    2,
	}
	ruleJSON, _ := json.Marshal(rule)

	activity := &domain.PromotionActivity{
		ID:           1,
		ActivityName: "Flash Sale",
		ActivityType: domain.ActivityTypeFlashSale,
		Rules:        domain.JSONB(ruleJSON),
	}

	result, err := engine.CalculateFlashSaleDiscount(activity, 29990)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedDiscount := int64(20000)
	if result.DiscountAmount != expectedDiscount {
		t.Errorf("Expected discount %d, got %d", expectedDiscount, result.DiscountAmount)
	}
	if result.FlashPrice != 9990 {
		t.Errorf("Expected flash price 9990, got %d", result.FlashPrice)
	}
}

func TestCalculateFullReductionDiscount(t *testing.T) {
	engine := &ActivityEngine{}

	rule := domain.FullReductionRule{
		Tiers: []domain.ReductionTier{
			{ThresholdCents: 20000, DiscountCents: 2000},
			{ThresholdCents: 50000, DiscountCents: 6000},
			{ThresholdCents: 100000, DiscountCents: 15000},
		},
	}
	ruleJSON, _ := json.Marshal(rule)

	activity := &domain.PromotionActivity{
		ID:           2,
		ActivityName: "满减活动",
		ActivityType: domain.ActivityTypeFullReduction,
		Rules:        domain.JSONB(ruleJSON),
	}

	// Order 30000 → tier 20000-2000
	result, err := engine.CalculateFullReductionDiscount(activity, 30000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.DiscountAmount != 2000 {
		t.Errorf("Expected discount 2000, got %d", result.DiscountAmount)
	}

	// Order 60000 → tier 50000-6000
	result, err = engine.CalculateFullReductionDiscount(activity, 60000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.DiscountAmount != 6000 {
		t.Errorf("Expected discount 6000, got %d", result.DiscountAmount)
	}

	// Order 120000 → tier 100000-15000
	result, err = engine.CalculateFullReductionDiscount(activity, 120000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.DiscountAmount != 15000 {
		t.Errorf("Expected discount 15000, got %d", result.DiscountAmount)
	}

	// Order 10000 → no tier
	result, err = engine.CalculateFullReductionDiscount(activity, 10000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.DiscountAmount != 0 {
		t.Errorf("Expected discount 0, got %d", result.DiscountAmount)
	}
}

func TestCalculateEarlyBirdDiscount(t *testing.T) {
	engine := &ActivityEngine{}

	rule := domain.EarlyBirdRule{
		Tiers: []domain.EarlyBirdTier{
			{DaysBeforeDeparture: 60, Rate: 80}, // 8折
			{DaysBeforeDeparture: 30, Rate: 90}, // 9折
		},
	}
	ruleJSON, _ := json.Marshal(rule)

	activity := &domain.PromotionActivity{
		ID:           3,
		ActivityName: "早鸟优惠",
		ActivityType: domain.ActivityTypeEarlyBird,
		Rules:        domain.JSONB(ruleJSON),
	}

	// Order amount 100000, departure 70 days from now → 8折 → discount 20000
	departureDate := time.Now().Add(70 * 24 * time.Hour)
	result, err := engine.CalculateEarlyBirdDiscount(activity, 100000, departureDate)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.DiscountAmount != 20000 {
		t.Errorf("Expected discount 20000, got %d", result.DiscountAmount)
	}

	// Order amount 100000, departure 40 days from now → 9折 → discount 10000
	departureDate2 := time.Now().Add(40 * 24 * time.Hour)
	result, err = engine.CalculateEarlyBirdDiscount(activity, 100000, departureDate2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.DiscountAmount != 10000 {
		t.Errorf("Expected discount 10000, got %d", result.DiscountAmount)
	}

	// Order amount 100000, departure 20 days from now → no tier
	departureDate3 := time.Now().Add(20 * 24 * time.Hour)
	result, err = engine.CalculateEarlyBirdDiscount(activity, 100000, departureDate3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.DiscountAmount != 0 {
		t.Errorf("Expected discount 0, got %d", result.DiscountAmount)
	}
}

func TestDeductActivityStock(t *testing.T) {
	// DeductActivityStock requires a real DB; this test documents the contract.
	engine := &ActivityEngine{}
	err := engine.DeductActivityStock(nil, 1, 0)
	if err != nil {
		t.Errorf("expected no error for zero quantity, got %v", err)
	}
}
