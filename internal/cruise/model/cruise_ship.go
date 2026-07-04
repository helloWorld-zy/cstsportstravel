package model

import (
	"encoding/json"
	"time"
)

// CruiseShip represents a cruise vessel with operational parameters and display profile fields.
// Profile fields (hero_media, company_background, highlights, promo_headline, promo_subheadline,
// deck_plan_url) are managed separately via PUT /cruise-ships/:id/profile endpoint.
type CruiseShip struct {
	ID                int64           `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID          int64           `gorm:"column:tenant_id;not null;index:idx_cruise_ship_tenant_line" json:"tenant_id"`
	CruiseLineID      int64           `gorm:"column:cruise_line_id;not null;index:idx_cruise_ship_tenant_line" json:"cruise_line_id"`
	NameCN            string          `gorm:"column:name_cn;size:100;not null" json:"name_cn"`
	NameEN            string          `gorm:"column:name_en;size:100;not null" json:"name_en"`
	GrossTonnage      int             `gorm:"column:gross_tonnage;not null" json:"gross_tonnage"`
	PassengerCapacity int             `gorm:"column:passenger_capacity;not null" json:"passenger_capacity"`
	CrewCount         int             `gorm:"column:crew_count;not null" json:"crew_count"`
	CabinCount        int             `gorm:"column:cabin_count;not null" json:"cabin_count"`
	MaidenYear        int             `gorm:"column:maiden_year;not null" json:"maiden_year"`
	DeckCount         int             `gorm:"column:deck_count;not null" json:"deck_count"`
	LengthMeters      *float64        `gorm:"column:length_meters;type:decimal(6,1)" json:"length_meters,omitempty"`
	SpeedKnots        *float64        `gorm:"column:speed_knots;type:decimal(4,1)" json:"speed_knots,omitempty"`
	PortOfRegistry    *string         `gorm:"column:port_of_registry;size:50" json:"port_of_registry,omitempty"`
	Status            string          `gorm:"column:status;size:20;not null;default:active;index:idx_cruise_ship_status" json:"status"`
	NeedOnlineCheckin bool            `gorm:"column:need_online_checkin;not null;default:false" json:"need_online_checkin"`
	NeedManualTicket  bool            `gorm:"column:need_manual_ticket;not null;default:false" json:"need_manual_ticket"`

	// Profile display fields (managed via PUT /cruise-ships/:id/profile)
	HeroMedia          json.RawMessage `gorm:"column:hero_media;type:jsonb" json:"hero_media,omitempty"`
	CompanyBackground  *string         `gorm:"column:company_background;type:text" json:"company_background,omitempty"`
	Highlights         json.RawMessage `gorm:"column:highlights;type:jsonb" json:"highlights,omitempty"`
	PromoHeadline      *string         `gorm:"column:promo_headline;size:100" json:"promo_headline,omitempty"`
	PromoSubheadline   *string         `gorm:"column:promo_subheadline;size:200" json:"promo_subheadline,omitempty"`
	DeckPlanURL        *string         `gorm:"column:deck_plan_url;size:500" json:"deck_plan_url,omitempty"`

	CreatedAt time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

// TableName overrides the table name.
func (CruiseShip) TableName() string {
	return "cruise_ship"
}

// CruiseShip status constants.
const (
	CruiseShipStatusActive       = "active"
	CruiseShipStatusDryDock      = "dry_dock"
	CruiseShipStatusDecommissioned = "decommissioned"
	CruiseShipStatusBuilding     = "building"
)

// IsBookable returns true if the ship can be referenced by sailings.
// Ships in dry_dock or decommissioned status cannot be referenced.
func (s *CruiseShip) IsBookable() bool {
	return s.Status == CruiseShipStatusActive
}

// HeroMediaData represents the hero_media JSONB structure.
type HeroMediaData struct {
	Images   []string `json:"images"`
	VideoURL string   `json:"video_url,omitempty"`
}

// HighlightCard represents a single highlight card in the highlights JSONB array.
type HighlightCard struct {
	Icon  string `json:"icon"`
	Label string `json:"label"`
	Value string `json:"value"`
}
