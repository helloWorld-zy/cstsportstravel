package model

import (
	"encoding/json"
	"time"
)

// CabinCategory represents a cabin type on a cruise ship.
// Supports sub-types (e.g., standard/premium) within each main type (INT/OCV/BAL/SUI).
// Unique index: (tenant_id, cruise_ship_id, code, sub_type_code).
type CabinCategory struct {
	ID              int64           `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID        int64           `gorm:"column:tenant_id;not null;uniqueIndex:uk_cabin_category_ship_code" json:"tenant_id"`
	CruiseShipID    int64           `gorm:"column:cruise_ship_id;not null;uniqueIndex:uk_cabin_category_ship_code;index:idx_cabin_category_ship" json:"cruise_ship_id"`
	Code            string          `gorm:"column:code;size:3;not null;uniqueIndex:uk_cabin_category_ship_code" json:"code"`
	SubTypeCode     *string         `gorm:"column:sub_type_code;size:5;uniqueIndex:uk_cabin_category_ship_code" json:"sub_type_code,omitempty"`
	SubTypeNameCN   *string         `gorm:"column:sub_type_name_cn;size:50" json:"sub_type_name_cn,omitempty"`
	SubTypeNameEN   *string         `gorm:"column:sub_type_name_en;size:50" json:"sub_type_name_en,omitempty"`
	NameCN          string          `gorm:"column:name_cn;size:50;not null" json:"name_cn"`
	NameEN          string          `gorm:"column:name_en;size:50;not null" json:"name_en"`
	MinAreaSQM      float64         `gorm:"column:min_area_sqm;type:decimal(5,1);not null" json:"min_area_sqm"`
	MaxAreaSQM      float64         `gorm:"column:max_area_sqm;type:decimal(5,1);not null" json:"max_area_sqm"`
	HasBalcony      bool            `gorm:"column:has_balcony;not null;default:false" json:"has_balcony"`
	BalconyAreaSQM  *float64        `gorm:"column:balcony_area_sqm;type:decimal(5,1)" json:"balcony_area_sqm,omitempty"`
	HasObstruction  *bool           `gorm:"column:has_obstruction" json:"has_obstruction,omitempty"`
	ObstructionType *string         `gorm:"column:obstruction_type;size:50" json:"obstruction_type,omitempty"`
	MaxOccupancy    int             `gorm:"column:max_occupancy;not null" json:"max_occupancy"`
	BedConfig       json.RawMessage `gorm:"column:bed_config;type:jsonb;not null" json:"bed_config"`
	Facilities      json.RawMessage `gorm:"column:facilities;type:jsonb;not null" json:"facilities"`
	ViewType        string          `gorm:"column:view_type;size:20;not null" json:"view_type"`
	IsAccessible    *bool           `gorm:"column:is_accessible" json:"is_accessible,omitempty"`
	PriceModifier   *float64        `gorm:"column:price_modifier;type:decimal(4,3)" json:"price_modifier,omitempty"`
	CreatedAt       time.Time       `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt       time.Time       `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

// TableName overrides the table name.
func (CabinCategory) TableName() string {
	return "cabin_category"
}

// Cabin type code constants.
const (
	CabinTypeInterior = "INT"
	CabinTypeOceanView = "OCV"
	CabinTypeBalcony  = "BAL"
	CabinTypeSuite    = "SUI"
)

// View type constants.
const (
	ViewTypeNone      = "none"
	ViewTypeWindow    = "window"
	ViewTypeBalcony   = "balcony"
	ViewTypePanoramic = "panoramic"
)

// BedConfig represents the bed configuration JSONB.
type BedConfig struct {
	Type         string `json:"type"`         // king/queen/twin/sofa
	Count        int    `json:"count"`
	Convertible  bool   `json:"convertible"`  // can convert between configurations
}
