package model

import (
	"time"
)

// SupplierWithdrawal status constants.
const (
	WithdrawalStatusPending  = "pending"
	WithdrawalStatusApproved = "approved"
	WithdrawalStatusRejected = "rejected"
	WithdrawalStatusPaid     = "paid"
)

// SupplierWithdrawal represents a supplier's withdrawal application.
type SupplierWithdrawal struct {
	ID            int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID      int64      `gorm:"column:tenant_id;not null;index:idx_withdrawal_supplier" json:"tenant_id"`
	SupplierID    int64      `gorm:"column:supplier_id;not null;index:idx_withdrawal_supplier" json:"supplier_id"`
	WithdrawalNo  string     `gorm:"column:withdrawal_no;size:32;not null;uniqueIndex" json:"withdrawal_no"`
	Amount        int64      `gorm:"column:amount;not null" json:"amount"` // cents
	BankAccountID int64      `gorm:"column:bank_account_id;not null" json:"bank_account_id"`
	Status        string     `gorm:"column:status;size:20;not null;default:pending;index:idx_withdrawal_status" json:"status"`
	ReviewDeadline *time.Time `gorm:"column:review_deadline" json:"review_deadline,omitempty"`
	AppliedAt     time.Time  `gorm:"column:applied_at;not null" json:"applied_at"`
	ApprovedAt    *time.Time `gorm:"column:approved_at" json:"approved_at,omitempty"`
	PaidAt        *time.Time `gorm:"column:paid_at" json:"paid_at,omitempty"`
	RejectReason  string     `gorm:"column:reject_reason;size:500" json:"reject_reason,omitempty"`
	CreatedAt     time.Time  `gorm:"column:created_at;not null;autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"column:updated_at;not null;autoUpdateTime" json:"updated_at"`
}

// TableName overrides the table name.
func (SupplierWithdrawal) TableName() string {
	return "supplier_withdrawal"
}

// SupplierBalance represents the real-time balance of a supplier.
type SupplierBalance struct {
	ID              int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID        int64     `gorm:"column:tenant_id;not null;index:idx_balance_supplier" json:"tenant_id"`
	SupplierID      int64     `gorm:"column:supplier_id;not null;uniqueIndex:idx_balance_supplier" json:"supplier_id"`
	AvailableAmount int64     `gorm:"column:available_amount;not null;default:0" json:"available_amount"` // cents
	CreatedAt       time.Time `gorm:"column:created_at;not null;autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at;not null;autoUpdateTime" json:"updated_at"`
}

// TableName overrides the table name.
func (SupplierBalance) TableName() string {
	return "supplier_balance"
}
