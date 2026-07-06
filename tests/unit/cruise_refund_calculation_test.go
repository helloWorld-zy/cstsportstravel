package unit

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/travel-booking/server/internal/cruise/model"
)

// TestRefundCalculation_StandardTiers tests the refund calculation logic
// using the four standard tiers defined in the business rules.
//
// Business rule (PRD §4.4.3):
//   - 91+ days: 100% refund (only deposit forfeited)
//   - 90-61 days: 75% refund
//   - 60-31 days: 50% refund
//   - 30-0 days: 0% refund
func TestRefundCalculation_StandardTiers(t *testing.T) {
	rules := model.DefaultCruiseRefundRules(1)
	originalAmount := int64(100000) // ¥1000.00

	tests := []struct {
		name             string
		daysBefore       int
		wantPercentage   float64
		wantRefundCents  int64
		wantDeductCents  int64
	}{
		{
			name:            "120 days before → 100% refund",
			daysBefore:      120,
			wantPercentage:  100.00,
			wantRefundCents: 100000,
			wantDeductCents: 0,
		},
		{
			name:            "91 days before → 100% refund (boundary)",
			daysBefore:      91,
			wantPercentage:  100.00,
			wantRefundCents: 100000,
			wantDeductCents: 0,
		},
		{
			name:            "90 days before → 75% refund (upper boundary of tier 2)",
			daysBefore:      90,
			wantPercentage:  75.00,
			wantRefundCents: 75000,
			wantDeductCents: 25000,
		},
		{
			name:            "75 days before → 75% refund",
			daysBefore:      75,
			wantPercentage:  75.00,
			wantRefundCents: 75000,
			wantDeductCents: 25000,
		},
		{
			name:            "61 days before → 75% refund (lower boundary of tier 2)",
			daysBefore:      61,
			wantPercentage:  75.00,
			wantRefundCents: 75000,
			wantDeductCents: 25000,
		},
		{
			name:            "60 days before → 50% refund (upper boundary of tier 3)",
			daysBefore:      60,
			wantPercentage:  50.00,
			wantRefundCents: 50000,
			wantDeductCents: 50000,
		},
		{
			name:            "45 days before → 50% refund",
			daysBefore:      45,
			wantPercentage:  50.00,
			wantRefundCents: 50000,
			wantDeductCents: 50000,
		},
		{
			name:            "31 days before → 50% refund (lower boundary of tier 3)",
			daysBefore:      31,
			wantPercentage:  50.00,
			wantRefundCents: 50000,
			wantDeductCents: 50000,
		},
		{
			name:            "30 days before → 0% refund (upper boundary of tier 4)",
			daysBefore:      30,
			wantPercentage:  0.00,
			wantRefundCents: 0,
			wantDeductCents: 100000,
		},
		{
			name:            "15 days before → 0% refund",
			daysBefore:      15,
			wantPercentage:  0.00,
			wantRefundCents: 0,
			wantDeductCents: 100000,
		},
		{
			name:            "0 days before → 0% refund (day of departure)",
			daysBefore:      0,
			wantPercentage:  0.00,
			wantRefundCents: 0,
			wantDeductCents: 100000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matched := model.MatchRefundRule(rules, tt.daysBefore)
			require.NotNil(t, matched, "should match a rule for %d days", tt.daysBefore)

			// Simulate the same calculation as CruiseRefundRuleService.CalculateRefund
			refundAmount := int64(float64(originalAmount) * matched.RefundPercentage / 100.0)
			deductedAmount := originalAmount - refundAmount

			assert.Equal(t, tt.wantPercentage, matched.RefundPercentage, "refund percentage mismatch")
			assert.Equal(t, tt.wantRefundCents, refundAmount, "refund amount mismatch")
			assert.Equal(t, tt.wantDeductCents, deductedAmount, "deducted amount mismatch")
		})
	}
}

// TestRefundCalculation_HighValueOrder tests refund calculation with a high-value order.
func TestRefundCalculation_HighValueOrder(t *testing.T) {
	rules := model.DefaultCruiseRefundRules(1)
	originalAmount := int64(5000000) // ¥50,000.00

	// 75 days before → 75% refund
	matched := model.MatchRefundRule(rules, 75)
	require.NotNil(t, matched)

	refundAmount := int64(float64(originalAmount) * matched.RefundPercentage / 100.0)
	deductedAmount := originalAmount - refundAmount

	assert.Equal(t, int64(3750000), refundAmount, "75%% of ¥50,000 should be ¥37,500")
	assert.Equal(t, int64(1250000), deductedAmount, "25%% deduction should be ¥12,500")
}

// TestRefundCalculation_CustomRules tests refund calculation with non-standard rules.
func TestRefundCalculation_CustomRules(t *testing.T) {
	// Custom rules: non-refundable product
	customRules := []model.CruiseRefundRule{
		{DaysBeforeDepartureMin: 30, DaysBeforeDepartureMax: 9999, RefundPercentage: 50.00, Status: model.RefundRuleStatusActive},
		{DaysBeforeDepartureMin: 0, DaysBeforeDepartureMax: 29, RefundPercentage: 0.00, Status: model.RefundRuleStatusActive},
	}

	originalAmount := int64(200000) // ¥2,000.00

	// 60 days before → 50%
	matched := model.MatchRefundRule(customRules, 60)
	require.NotNil(t, matched)
	refundAmount := int64(float64(originalAmount) * matched.RefundPercentage / 100.0)
	assert.Equal(t, int64(100000), refundAmount)

	// 10 days before → 0%
	matched = model.MatchRefundRule(customRules, 10)
	require.NotNil(t, matched)
	refundAmount = int64(float64(originalAmount) * matched.RefundPercentage / 100.0)
	assert.Equal(t, int64(0), refundAmount)
}

// TestRefundCalculation_DaysBeforeDeparture tests the days calculation logic.
func TestRefundCalculation_DaysBeforeDeparture(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name          string
		departureDate time.Time
		wantMinDays   int
		wantMaxDays   int
	}{
		{
			name:          "departure in 120 days",
			departureDate: now.AddDate(0, 0, 120),
			wantMinDays:   119,
			wantMaxDays:   121,
		},
		{
			name:          "departure tomorrow",
			departureDate: now.AddDate(0, 0, 1),
			wantMinDays:   0,
			wantMaxDays:   1,
		},
		{
			name:          "already departed",
			departureDate: now.AddDate(0, 0, -5),
			wantMinDays:   -6,
			wantMaxDays:   -4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			days := int(tt.departureDate.Sub(now).Hours() / 24)
			assert.GreaterOrEqual(t, days, tt.wantMinDays)
			assert.LessOrEqual(t, days, tt.wantMaxDays)
		})
	}
}
