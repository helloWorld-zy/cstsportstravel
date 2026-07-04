package model

import (
	"encoding/json"
	"time"
)

// CruiseFacility represents a facility/amenity on a cruise ship.
// Covers 11 category codes: DIN/BAR/ENT/WEL/POL/SHO/KID/OUT/PUB/MED/SVC.
type CruiseFacility struct {
	ID                 int64           `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID           int64           `gorm:"column:tenant_id;not null;index:idx_cruise_facility_ship" json:"tenant_id"`
	CruiseShipID       int64           `gorm:"column:cruise_ship_id;not null;index:idx_cruise_facility_ship" json:"cruise_ship_id"`
	CategoryCode       string          `gorm:"column:category_code;size:3;not null;index:idx_cruise_facility_category" json:"category_code"`
	NameCN             string          `gorm:"column:name_cn;size:100;not null" json:"name_cn"`
	NameEN             string          `gorm:"column:name_en;size:100;not null" json:"name_en"`
	DeckLocation       *string         `gorm:"column:deck_location;size:50" json:"deck_location,omitempty"`
	MaxCapacity        *int            `gorm:"column:max_capacity" json:"max_capacity,omitempty"`
	OperatingHours     json.RawMessage `gorm:"column:operating_hours;type:jsonb" json:"operating_hours,omitempty"`
	ChargeType         string          `gorm:"column:charge_type;size:20;not null" json:"charge_type"`
	ReservationRequired *bool          `gorm:"column:reservation_required" json:"reservation_required,omitempty"`
	AgeRestriction     *string         `gorm:"column:age_restriction;size:20" json:"age_restriction,omitempty"`
	IsAccessible       *bool           `gorm:"column:is_accessible" json:"is_accessible,omitempty"`
	DescriptionCN      *string         `gorm:"column:description_cn;type:text" json:"description_cn,omitempty"`
	DescriptionEN      *string         `gorm:"column:description_en;type:text" json:"description_en,omitempty"`
	Images             json.RawMessage `gorm:"column:images;type:jsonb" json:"images,omitempty"`
	CreatedAt          time.Time       `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt          time.Time       `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

// TableName overrides the table name.
func (CruiseFacility) TableName() string {
	return "cruise_facility"
}

// Facility category code constants (11 categories).
const (
	FacilityCatDining       = "DIN"
	FacilityCatBar          = "BAR"
	FacilityCatEntertainment = "ENT"
	FacilityCatWellness     = "WEL"
	FacilityCatPool         = "POL"
	FacilityCatShopping     = "SHO"
	FacilityCatKids         = "KID"
	FacilityCatOutdoor      = "OUT"
	FacilityCatPublic       = "PUB"
	FacilityCatMedical      = "MED"
	FacilityCatService      = "SVC"
)

// Charge type constants.
const (
	ChargeTypeFree         = "free"
	ChargeTypePaid         = "paid"
	ChargeTypeIncluded     = "included"
	ChargeTypeMembersOnly  = "members_only"
)

// Age restriction constants.
const (
	AgeRestrictionAll      = "all"
	AgeRestrictionAdult    = "adult_18+"
	AgeRestrictionChildren = "children_only"
)

// FacilityCategories returns all valid facility category codes.
func FacilityCategories() []string {
	return []string{
		FacilityCatDining, FacilityCatBar, FacilityCatEntertainment,
		FacilityCatWellness, FacilityCatPool, FacilityCatShopping,
		FacilityCatKids, FacilityCatOutdoor, FacilityCatPublic,
		FacilityCatMedical, FacilityCatService,
	}
}
