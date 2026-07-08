// Package model defines GORM models for the Payment domain.
package model

import "time"

// ReconciliationRecord represents a daily reconciliation summary.
type ReconciliationRecord struct {
	ID                int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID          int64     `gorm:"column:tenant_id;not null;index:idx_reconciliation_record_tenant_date" json:"tenant_id"`
	ReconDate         string    `gorm:"column:recon_date;not null" json:"recon_date"`
	Channel           string    `gorm:"column:channel;size:20;not null" json:"channel"`
	TotalOrders       int       `gorm:"column:total_orders;not null;default:0" json:"total_orders"`
	MatchedCount      int       `gorm:"column:matched_count;not null;default:0" json:"matched_count"`
	MismatchedCount   int       `gorm:"column:mismatched_count;not null;default:0" json:"mismatched_count"`
	ChannelOnlyCount  int       `gorm:"column:channel_only_count;not null;default:0" json:"channel_only_count"`
	LocalOnlyCount    int       `gorm:"column:local_only_count;not null;default:0" json:"local_only_count"`
	Status            string    `gorm:"column:status;size:20;not null;default:pending" json:"status"`
	CreatedAt         time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt         time.Time `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

// TableName overrides the table name.
func (ReconciliationRecord) TableName() string {
	return "reconciliation_record"
}

// ReconciliationDifference represents a single difference found during reconciliation.
type ReconciliationDifference struct {
	ID            int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID      int64     `gorm:"column:tenant_id;not null;index" json:"tenant_id"`
	RecordID      int64     `gorm:"column:record_id;not null;index:idx_reconciliation_difference_record_id" json:"record_id"`
	OrderNo       string    `gorm:"column:order_no;size:30;not null;index:idx_reconciliation_difference_order_no" json:"order_no"`
	Channel       string    `gorm:"column:channel;size:20;not null" json:"channel"`
	DiffType      string    `gorm:"column:diff_type;size:30;not null" json:"diff_type"`
	LocalAmount   int64     `gorm:"column:local_amount;not null;default:0" json:"local_amount"`
	ChannelAmount int64     `gorm:"column:channel_amount;not null;default:0" json:"channel_amount"`
	LocalStatus   string    `gorm:"column:local_status;size:20;not null;default:''" json:"local_status"`
	ChannelStatus string    `gorm:"column:channel_status;size:20;not null;default:''" json:"channel_status"`
	Status        string    `gorm:"column:status;size:20;not null;default:pending" json:"status"`
	Resolution    string    `gorm:"column:resolution;type:text;not null;default:''" json:"resolution"`
	CreatedAt     time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

// TableName overrides the table name.
func (ReconciliationDifference) TableName() string {
	return "reconciliation_difference"
}
