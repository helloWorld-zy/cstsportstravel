package model

import "time"

// TenantDomain represents a custom domain bound to a tenant.
// A tenant may have multiple domains; at most one can be marked primary.
type TenantDomain struct {
	ID         int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID   int64     `gorm:"column:tenant_id;not null;index:idx_tenant_domain_tenant_id" json:"tenant_id"`
	Domain     string    `gorm:"column:domain;size:200;not null" json:"domain"`
	IsPrimary  bool      `gorm:"column:is_primary;not null;default:false" json:"is_primary"`
	SSLEnabled bool      `gorm:"column:ssl_enabled;not null;default:false" json:"ssl_enabled"`
	Status     string    `gorm:"column:status;size:20;not null;default:active" json:"status"`
	CreatedAt  time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

// TableName overrides the table name.
func (TenantDomain) TableName() string {
	return "tenant_domain"
}

// TenantDomain status constants.
const (
	TenantDomainStatusActive   = "active"
	TenantDomainStatusInactive = "inactive"
)
