package unit

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/travel-booking/server/internal/cruise/model"
)

func TestCruiseRefundRule_Validate(t *testing.T) {
	tests := []struct {
		name    string
		rule    model.CruiseRefundRule
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid rule - full refund tier",
			rule: model.CruiseRefundRule{
				DaysBeforeDepartureMin: 91,
				DaysBeforeDepartureMax: 9999,
				RefundPercentage:       100.00,
			},
			wantErr: false,
		},
		{
			name: "valid rule - partial refund tier",
			rule: model.CruiseRefundRule{
				DaysBeforeDepartureMin: 61,
				DaysBeforeDepartureMax: 90,
				RefundPercentage:       75.00,
			},
			wantErr: false,
		},
		{
			name: "valid rule - zero refund tier",
			rule: model.CruiseRefundRule{
				DaysBeforeDepartureMin: 0,
				DaysBeforeDepartureMax: 30,
				RefundPercentage:       0.00,
			},
			wantErr: false,
		},
		{
			name: "invalid - negative days_before_departure_min",
			rule: model.CruiseRefundRule{
				DaysBeforeDepartureMin: -1,
				DaysBeforeDepartureMax: 30,
				RefundPercentage:       50.00,
			},
			wantErr: true,
			errMsg:  "days_before_departure_min must be >= 0",
		},
		{
			name: "invalid - max <= min",
			rule: model.CruiseRefundRule{
				DaysBeforeDepartureMin: 60,
				DaysBeforeDepartureMax: 60,
				RefundPercentage:       50.00,
			},
			wantErr: true,
			errMsg:  "days_before_departure_max",
		},
		{
			name: "invalid - max < min",
			rule: model.CruiseRefundRule{
				DaysBeforeDepartureMin: 90,
				DaysBeforeDepartureMax: 61,
				RefundPercentage:       50.00,
			},
			wantErr: true,
			errMsg:  "days_before_departure_max",
		},
		{
			name: "invalid - negative percentage",
			rule: model.CruiseRefundRule{
				DaysBeforeDepartureMin: 0,
				DaysBeforeDepartureMax: 30,
				RefundPercentage:       -10.00,
			},
			wantErr: true,
			errMsg:  "refund_percentage must be between 0 and 100",
		},
		{
			name: "invalid - percentage over 100",
			rule: model.CruiseRefundRule{
				DaysBeforeDepartureMin: 0,
				DaysBeforeDepartureMax: 30,
				RefundPercentage:       150.00,
			},
			wantErr: true,
			errMsg:  "refund_percentage must be between 0 and 100",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.rule.Validate()
			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestCruiseRefundRule_DaysBeforeDepartureRangeLabel(t *testing.T) {
	tests := []struct {
		name string
		rule model.CruiseRefundRule
		want string
	}{
		{
			name: "91+ days tier",
			rule: model.CruiseRefundRule{DaysBeforeDepartureMin: 91, DaysBeforeDepartureMax: 9999},
			want: "出发前91天以上",
		},
		{
			name: "61-90 days tier",
			rule: model.CruiseRefundRule{DaysBeforeDepartureMin: 61, DaysBeforeDepartureMax: 90},
			want: "出发前61-90天",
		},
		{
			name: "0-30 days tier",
			rule: model.CruiseRefundRule{DaysBeforeDepartureMin: 0, DaysBeforeDepartureMax: 30},
			want: "出发前0-30天",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.rule.DaysBeforeDepartureRangeLabel()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestDefaultCruiseRefundRules(t *testing.T) {
	sailingID := int64(42)
	rules := model.DefaultCruiseRefundRules(sailingID)

	require.Len(t, rules, 4, "default rules should have 4 tiers")

	// Verify all rules reference the correct sailing
	for _, r := range rules {
		assert.Equal(t, sailingID, r.SailingID)
		assert.Equal(t, model.RefundRuleStatusActive, r.Status)
	}

	// Verify tier 1: 91+ days → 100%
	assert.Equal(t, 91, rules[0].DaysBeforeDepartureMin)
	assert.Equal(t, 9999, rules[0].DaysBeforeDepartureMax)
	assert.Equal(t, 100.00, rules[0].RefundPercentage)
	assert.Equal(t, 1, rules[0].SortOrder)

	// Verify tier 2: 61-90 days → 75%
	assert.Equal(t, 61, rules[1].DaysBeforeDepartureMin)
	assert.Equal(t, 90, rules[1].DaysBeforeDepartureMax)
	assert.Equal(t, 75.00, rules[1].RefundPercentage)
	assert.Equal(t, 2, rules[1].SortOrder)

	// Verify tier 3: 31-60 days → 50%
	assert.Equal(t, 31, rules[2].DaysBeforeDepartureMin)
	assert.Equal(t, 60, rules[2].DaysBeforeDepartureMax)
	assert.Equal(t, 50.00, rules[2].RefundPercentage)
	assert.Equal(t, 3, rules[2].SortOrder)

	// Verify tier 4: 0-30 days → 0%
	assert.Equal(t, 0, rules[3].DaysBeforeDepartureMin)
	assert.Equal(t, 30, rules[3].DaysBeforeDepartureMax)
	assert.Equal(t, 0.00, rules[3].RefundPercentage)
	assert.Equal(t, 4, rules[3].SortOrder)
}

func TestMatchRefundRule(t *testing.T) {
	rules := model.DefaultCruiseRefundRules(1)

	tests := []struct {
		name                string
		daysBeforeDeparture int
		wantPercentage      float64
		wantNil             bool
	}{
		{
			name:                "120 days before - matches 91+ tier",
			daysBeforeDeparture: 120,
			wantPercentage:      100.00,
		},
		{
			name:                "exactly 91 days - matches 91+ tier boundary",
			daysBeforeDeparture: 91,
			wantPercentage:      100.00,
		},
		{
			name:                "90 days - matches 61-90 tier upper boundary",
			daysBeforeDeparture: 90,
			wantPercentage:      75.00,
		},
		{
			name:                "75 days - matches 61-90 tier",
			daysBeforeDeparture: 75,
			wantPercentage:      75.00,
		},
		{
			name:                "61 days - matches 61-90 tier lower boundary",
			daysBeforeDeparture: 61,
			wantPercentage:      75.00,
		},
		{
			name:                "60 days - matches 31-60 tier upper boundary",
			daysBeforeDeparture: 60,
			wantPercentage:      50.00,
		},
		{
			name:                "45 days - matches 31-60 tier",
			daysBeforeDeparture: 45,
			wantPercentage:      50.00,
		},
		{
			name:                "31 days - matches 31-60 tier lower boundary",
			daysBeforeDeparture: 31,
			wantPercentage:      50.00,
		},
		{
			name:                "30 days - matches 0-30 tier upper boundary",
			daysBeforeDeparture: 30,
			wantPercentage:      0.00,
		},
		{
			name:                "15 days - matches 0-30 tier",
			daysBeforeDeparture: 15,
			wantPercentage:      0.00,
		},
		{
			name:                "0 days - matches 0-30 tier lower boundary (day of departure)",
			daysBeforeDeparture: 0,
			wantPercentage:      0.00,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := model.MatchRefundRule(rules, tt.daysBeforeDeparture)
			if tt.wantNil {
				assert.Nil(t, rule)
			} else {
				require.NotNil(t, rule, "expected a matching rule for %d days", tt.daysBeforeDeparture)
				assert.Equal(t, tt.wantPercentage, rule.RefundPercentage)
			}
		})
	}
}

func TestMatchRefundRule_InactiveRulesSkipped(t *testing.T) {
	rules := []model.CruiseRefundRule{
		{DaysBeforeDepartureMin: 91, DaysBeforeDepartureMax: 9999, RefundPercentage: 100, Status: model.RefundRuleStatusInactive},
		{DaysBeforeDepartureMin: 61, DaysBeforeDepartureMax: 90, RefundPercentage: 75, Status: model.RefundRuleStatusActive},
	}

	// 120 days: the 91+ tier is inactive, so no match
	rule := model.MatchRefundRule(rules, 120)
	assert.Nil(t, rule, "inactive rules should not match")

	// 75 days: the 61-90 tier is active
	rule = model.MatchRefundRule(rules, 75)
	require.NotNil(t, rule)
	assert.Equal(t, 75.00, rule.RefundPercentage)
}

func TestMatchRefundRule_EmptyRules(t *testing.T) {
	rule := model.MatchRefundRule(nil, 30)
	assert.Nil(t, rule, "empty rules should return nil")

	rule = model.MatchRefundRule([]model.CruiseRefundRule{}, 30)
	assert.Nil(t, rule, "empty rules slice should return nil")
}
