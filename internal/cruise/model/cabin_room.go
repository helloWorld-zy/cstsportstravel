package model

import (
	"encoding/json"
	"time"
)

// CabinRoom represents a specific room number on a cruise ship.
// Each room belongs to a cabin category and has physical location attributes.
type CabinRoom struct {
	ID                   int64           `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID             int64           `gorm:"column:tenant_id;not null;uniqueIndex:uk_cabin_room_number" json:"tenant_id"`
	CruiseShipID         int64           `gorm:"column:cruise_ship_id;not null;uniqueIndex:uk_cabin_room_number;index:idx_cabin_room_ship" json:"cruise_ship_id"`
	CabinCategoryID      int64           `gorm:"column:cabin_category_id;not null;index:idx_cabin_room_category" json:"cabin_category_id"`
	RoomNumber           string          `gorm:"column:room_number;size:20;not null;uniqueIndex:uk_cabin_room_number" json:"room_number"`
	DeckLevel            int             `gorm:"column:deck_level;not null" json:"deck_level"`
	PositionForeAft      *string         `gorm:"column:position_fore_aft;size:10" json:"position_fore_aft,omitempty"`
	PositionPortStarboard *string        `gorm:"column:position_port_starboard;size:10" json:"position_port_starboard,omitempty"`
	SpecialAttributes    json.RawMessage `gorm:"column:special_attributes;type:jsonb" json:"special_attributes,omitempty"`
	OrderID              *int64          `gorm:"column:order_id" json:"order_id,omitempty"`
	CreatedAt            time.Time       `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt            time.Time       `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

// TableName overrides the table name.
func (CabinRoom) TableName() string {
	return "cabin_room"
}

// Position constants for cabin location.
const (
	PositionFore     = "fore"
	PositionMid      = "mid"
	PositionAft      = "aft"
	PositionPort     = "port"
	PositionStarboard = "starboard"
)
