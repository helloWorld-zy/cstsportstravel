package model

import (
	"time"
)

// AuditLog represents an audit trail entry for tenant operations.
// Records all status changes and critical configuration changes.
type AuditLog struct {
	ID            int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID      int64     `gorm:"column:tenant_id;not null;index:idx_audit_log_tenant" json:"tenant_id"`
	ActionType    string    `gorm:"column:action_type;size:50;not null" json:"action_type"`
	ResourceType  string    `gorm:"column:resource_type;size:50;not null" json:"resource_type"`
	ResourceID    *int64    `gorm:"column:resource_id" json:"resource_id,omitempty"`
	BeforeState   *string   `gorm:"column:before_state;type:text" json:"before_state,omitempty"`
	AfterState    *string   `gorm:"column:after_state;type:text" json:"after_state,omitempty"`
	OperatorID    int64     `gorm:"column:operator_id;not null" json:"operator_id"`
	OperatorName  *string   `gorm:"column:operator_name;size:100" json:"operator_name,omitempty"`
	Reason        *string   `gorm:"column:reason;type:text" json:"reason,omitempty"`
	CreatedAt     time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
}

// TableName overrides the table name.
func (AuditLog) TableName() string {
	return "tenant_audit_log"
}

// Audit action type constants.
const (
	AuditActionCreate       = "create"
	AuditActionUpdate       = "update"
	AuditActionStatusChange = "status_change"
	AuditActionQuotaChange  = "quota_change"
	AuditActionBrandUpdate  = "brand_update"
	AuditActionPaymentUpdate = "payment_update"
	AuditActionDomainUpdate = "domain_update"
	AuditActionReview       = "review"
)
