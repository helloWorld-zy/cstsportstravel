// Package model defines GORM models for the Cruise domain.
package model

import (
	"fmt"
	"time"
)

// RefundRuleStatus constants define the lifecycle states of a refund rule.
const (
	RefundRuleStatusActive   = "active"   // 启用
	RefundRuleStatusInactive = "inactive" // 停用
)

// CruiseRefundRule represents a tiered refund policy for a specific sailing.
// Each rule defines one time-window tier with its refund percentage.
// Multiple tiers form a complete refund policy for a sailing.
//
// Example tiers for a sailing departing on 2026-09-01:
//   - Tier 1: 91+ days before departure → 100% refund (only deposit forfeited)
//   - Tier 2: 61-90 days before departure → 75% refund
//   - Tier 3: 31-60 days before departure → 50% refund
//   - Tier 4: 0-30 days before departure → 0% refund
type CruiseRefundRule struct {
	ID                     int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID               int64     `gorm:"column:tenant_id;not null;index:idx_refund_rule_tenant_sailing" json:"tenant_id"`
	SailingID              int64     `gorm:"column:sailing_id;not null;index:idx_refund_rule_tenant_sailing" json:"sailing_id"`
	DaysBeforeDepartureMin int       `gorm:"column:days_before_departure_min;not null" json:"days_before_departure_min"`
	DaysBeforeDepartureMax int       `gorm:"column:days_before_departure_max;not null" json:"days_before_departure_max"`
	RefundPercentage       float64   `gorm:"column:refund_percentage;type:decimal(5,2);not null" json:"refund_percentage"`
	Description            string    `gorm:"column:description;size:200" json:"description"`
	SortOrder              int       `gorm:"column:sort_order;not null;default:0" json:"sort_order"`
	Status                 string    `gorm:"column:status;size:20;not null;default:active" json:"status"`
	CreatedAt              time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt              time.Time `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

// TableName overrides the table name.
func (CruiseRefundRule) TableName() string {
	return "cruise_refund_rule"
}

// Validate checks that the rule's time window is logically consistent.
func (r *CruiseRefundRule) Validate() error {
	if r.DaysBeforeDepartureMin < 0 {
		return fmt.Errorf("days_before_departure_min must be >= 0, got %d", r.DaysBeforeDepartureMin)
	}
	if r.DaysBeforeDepartureMax <= r.DaysBeforeDepartureMin {
		return fmt.Errorf("days_before_departure_max (%d) must be > days_before_departure_min (%d)", r.DaysBeforeDepartureMax, r.DaysBeforeDepartureMin)
	}
	if r.RefundPercentage < 0 || r.RefundPercentage > 100 {
		return fmt.Errorf("refund_percentage must be between 0 and 100, got %.2f", r.RefundPercentage)
	}
	return nil
}

// DaysBeforeDepartureRangeLabel returns a human-readable label for the time window.
func (r *CruiseRefundRule) DaysBeforeDepartureRangeLabel() string {
	if r.DaysBeforeDepartureMax >= 9999 {
		return fmt.Sprintf("出发前%d天以上", r.DaysBeforeDepartureMin)
	}
	return fmt.Sprintf("出发前%d-%d天", r.DaysBeforeDepartureMin, r.DaysBeforeDepartureMax)
}

// DefaultCruiseRefundRules returns the standard four-tier refund policy template.
// These are industry-standard tiers for cruise products.
func DefaultCruiseRefundRules(sailingID int64) []CruiseRefundRule {
	return []CruiseRefundRule{
		{
			SailingID:              sailingID,
			DaysBeforeDepartureMin: 91,
			DaysBeforeDepartureMax: 9999,
			RefundPercentage:       100.00,
			Description:            "出发前91天以上取消，全额退款（仅损失定金）",
			SortOrder:              1,
			Status:                 RefundRuleStatusActive,
		},
		{
			SailingID:              sailingID,
			DaysBeforeDepartureMin: 61,
			DaysBeforeDepartureMax: 90,
			RefundPercentage:       75.00,
			Description:            "出发前90-61天取消，退还75%",
			SortOrder:              2,
			Status:                 RefundRuleStatusActive,
		},
		{
			SailingID:              sailingID,
			DaysBeforeDepartureMin: 31,
			DaysBeforeDepartureMax: 60,
			RefundPercentage:       50.00,
			Description:            "出发前60-31天取消，退还50%",
			SortOrder:              3,
			Status:                 RefundRuleStatusActive,
		},
		{
			SailingID:              sailingID,
			DaysBeforeDepartureMin: 0,
			DaysBeforeDepartureMax: 30,
			RefundPercentage:       0.00,
			Description:            "出发前30天以内取消，不可退款",
			SortOrder:              4,
			Status:                 RefundRuleStatusActive,
		},
	}
}

// MatchRefundRule finds the applicable refund rule for the given days before departure.
// Returns nil if no rule matches.
func MatchRefundRule(rules []CruiseRefundRule, daysBeforeDeparture int) *CruiseRefundRule {
	for _, rule := range rules {
		if rule.Status != RefundRuleStatusActive {
			continue
		}
		if daysBeforeDeparture >= rule.DaysBeforeDepartureMin && daysBeforeDeparture <= rule.DaysBeforeDepartureMax {
			return &rule
		}
	}
	return nil
}
