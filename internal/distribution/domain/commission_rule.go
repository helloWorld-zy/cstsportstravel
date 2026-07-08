package domain

import (
	"time"
)

// Commission rule scope type constants (three-tier priority: product > category > global).
const (
	CommissionRuleScopeGlobal   = "global"
	CommissionRuleScopeCategory = "category"
	CommissionRuleScopeProduct  = "product"
)

// Commission rule status constants.
const (
	CommissionRuleStatusActive   = "active"
	CommissionRuleStatusInactive = "inactive"
)

// CommissionRule represents a tenant-configured level1/level2 commission rate
// for the two-level distribution system (R046). Priority: product > category > global.
type CommissionRule struct {
	ID             int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID       int64      `gorm:"column:tenant_id;not null" json:"tenant_id"`
	ScopeType      string     `gorm:"column:scope_type;size:20;not null" json:"scope_type"`
	ScopeID        *int64     `gorm:"column:scope_id" json:"scope_id,omitempty"`
	Level1Rate     float64    `gorm:"column:level1_rate;type:decimal(5,2);not null" json:"level1_rate"`
	Level2Rate     float64    `gorm:"column:level2_rate;type:decimal(5,2);not null" json:"level2_rate"`
	EffectiveFrom  time.Time  `gorm:"column:effective_from;not null" json:"effective_from"`
	EffectiveTo    *time.Time `gorm:"column:effective_to" json:"effective_to,omitempty"`
	Status         string     `gorm:"column:status;size:20;not null;default:active" json:"status"`
	CreatedBy      int64      `gorm:"column:created_by;not null" json:"created_by"`
	CreatedAt      time.Time  `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

// TableName overrides the table name.
func (CommissionRule) TableName() string {
	return "distribution_commission_rule"
}
