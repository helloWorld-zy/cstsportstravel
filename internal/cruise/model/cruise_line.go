// Package model defines GORM models for the Cruise domain.
package model

import (
	"time"
)

// CruiseLine represents a cruise company/brand with hierarchical parent support.
// Supports group → brand → sub-brand hierarchy via parent_id self-reference.
type CruiseLine struct {
	ID                   int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID             int64     `gorm:"column:tenant_id;not null;uniqueIndex:uk_cruise_line_tenant_name" json:"tenant_id"`
	NameCN               string    `gorm:"column:name_cn;size:100;not null;uniqueIndex:uk_cruise_line_tenant_name" json:"name_cn"`
	NameEN               string    `gorm:"column:name_en;size:100;not null" json:"name_en"`
	BrandColor           *string   `gorm:"column:brand_color;size:7" json:"brand_color,omitempty"`
	LogoURL              *string   `gorm:"column:logo_url;size:500" json:"logo_url,omitempty"`
	ParentID             *int64    `gorm:"column:parent_id;index:idx_cruise_line_parent" json:"parent_id,omitempty"`
	IMONumber            *string   `gorm:"column:imo_number;size:20" json:"imo_number,omitempty"`
	CustomerServicePhone *string   `gorm:"column:customer_service_phone;size:20" json:"customer_service_phone,omitempty"`
	CustomerServiceEmail *string   `gorm:"column:customer_service_email;size:100" json:"customer_service_email,omitempty"`
	Status               string    `gorm:"column:status;size:20;not null;default:enabled;index:idx_cruise_line_status" json:"status"`
	CreatedAt            time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt            time.Time `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

// TableName overrides the table name.
func (CruiseLine) TableName() string {
	return "cruise_line"
}

// CruiseLine status constants.
const (
	CruiseLineStatusEnabled  = "enabled"
	CruiseLineStatusDisabled = "disabled"
)
