package domain

import "time"

// Punishment type constants.
const (
	PunishmentWarning     = "warning"
	PunishmentDeductComm  = "commission_deduct"
	PunishmentFreeze      = "freeze"
	PunishmentDeactivate  = "deactivate"
)

// DistributorViolationRecord tracks anti-fraud violations for escalation.
type DistributorViolationRecord struct {
	ID              int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID        int64     `gorm:"column:tenant_id;not null" json:"tenant_id"`
	DistributorID   int64     `gorm:"column:distributor_id;not null;index" json:"distributor_id"`
	ViolationType   string    `gorm:"column:violation_type;size:50;not null" json:"violation_type"`
	Punishment      string    `gorm:"column:punishment;size:50;not null" json:"punishment"`
	Evidence        string    `gorm:"column:evidence;type:text" json:"evidence,omitempty"`
	PunishedAt      time.Time `gorm:"column:punished_at;not null" json:"punished_at"`
	CreatedAt       time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
}

// TableName overrides the table name.
func (DistributorViolationRecord) TableName() string {
	return "distributor_violation_record"
}
