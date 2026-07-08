// Package model defines GORM models for the Platform Governance / Tenant domain.
package model

import (
	"time"
)

// Tenant represents a multi-tenant entity with lifecycle management.
// Lifecycle states: initializing → active → expired → suspended → cancelled.
// Supports shared and dedicated database modes for data isolation.
type Tenant struct {
	ID                  int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	Name                string     `gorm:"column:name;size:100;not null" json:"name"`
	Code                string     `gorm:"column:code;size:50;not null;uniqueIndex:uk_tenant_code" json:"code"`
	Industry            *string    `gorm:"column:industry;size:50" json:"industry,omitempty"`
	ContactName         string     `gorm:"column:contact_name;size:50;not null" json:"contact_name"`
	ContactPhone        string     `gorm:"column:contact_phone;size:20;not null" json:"contact_phone"`
	ContactEmail        *string    `gorm:"column:contact_email;size:100" json:"contact_email,omitempty"`
	PlanType            string     `gorm:"column:plan_type;size:20;not null" json:"plan_type"`
	Domain              *string    `gorm:"column:domain;size:200;uniqueIndex:uk_tenant_domain" json:"domain,omitempty"`
	EffectiveFrom       time.Time  `gorm:"column:effective_from;not null;type:date" json:"effective_from"`
	EffectiveUntil      *time.Time `gorm:"column:effective_until;type:date" json:"effective_until,omitempty"`
	Status              string     `gorm:"column:status;size:20;not null;default:initializing;index:idx_tenant_status" json:"status"`
	DBMode              string     `gorm:"column:db_mode;size:20;not null;default:shared" json:"db_mode"`
	DBConnectionString  *string    `gorm:"column:db_connection_string;type:text" json:"-"`
	JWTPrivateKeyPEM    *string    `gorm:"column:jwt_private_key;type:text" json:"-"`
	JWTPublicKeyPEM     *string    `gorm:"column:jwt_public_key;type:text" json:"-"`
	CancelledAt         *time.Time `gorm:"column:cancelled_at" json:"cancelled_at,omitempty"`
	FreezeUntil         *time.Time `gorm:"column:freeze_until" json:"freeze_until,omitempty"`
	CreatedAt           time.Time  `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt           time.Time  `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

// TableName overrides the table name.
func (Tenant) TableName() string {
	return "tenant"
}

// Tenant lifecycle status constants.
const (
	TenantStatusInitializing = "initializing"
	TenantStatusActive       = "active"
	TenantStatusFailed       = "failed"
	TenantStatusExpired      = "expired"
	TenantStatusSuspended    = "suspended"
	TenantStatusCancelled    = "cancelled"
)

// Tenant plan type constants.
const (
	TenantPlanBasic     = "basic"
	TenantPlanStandard  = "standard"
	TenantPlanEnterprise = "enterprise"
)

// Tenant database mode constants.
const (
	TenantDBModeShared    = "shared"
	TenantDBModeDedicated = "dedicated"
)

// FreezeDuration is the data retention period after tenant cancellation.
const FreezeDuration = 90 * 24 * time.Hour // 90 days

// AppealPeriod is the appeal period before suspension/cancellation takes effect.
const AppealPeriod = 7 * 24 * time.Hour // 7 days

// IsValidStatusTransition checks if a status transition is allowed.
func IsValidStatusTransition(from, to string) bool {
	transitions := map[string][]string{
		TenantStatusInitializing: {TenantStatusActive, TenantStatusFailed},
		TenantStatusFailed:       {TenantStatusActive},
		TenantStatusActive:       {TenantStatusExpired, TenantStatusSuspended, TenantStatusCancelled},
		TenantStatusExpired:      {TenantStatusActive},
		TenantStatusSuspended:    {TenantStatusActive},
		TenantStatusCancelled:    {}, // terminal state
	}
	allowed, ok := transitions[from]
	if !ok {
		return false
	}
	for _, s := range allowed {
		if s == to {
			return true
		}
	}
	return false
}

// RequiresAppealPeriod checks if a status transition requires an appeal period.
func RequiresAppealPeriod(from, to string) bool {
	return from == TenantStatusActive && (to == TenantStatusSuspended || to == TenantStatusCancelled)
}
