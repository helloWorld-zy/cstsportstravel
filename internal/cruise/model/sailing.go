// Package model defines GORM models for the Cruise domain.
package model

import (
	"time"
)

// SailingStatus constants define the lifecycle states of a sailing.
const (
	SailingStatusPlanned   = "planned"   // 计划中
	SailingStatusOnSale    = "on_sale"   // 销售中
	SailingStatusBoarding  = "boarding"  // 即将出航
	SailingStatusCompleted = "completed" // 已完成
	SailingStatusCancelled = "cancelled" // 取消
)

// SalesStatus constants define the booking availability of a sailing.
const (
	SalesStatusOpen     = "open"     // 开放预订
	SalesStatusClosed   = "closed"   // 关闭预订
	SalesStatusWaitlist = "waitlist" // 仅候补
)

// ValidStatusTransitions defines allowed sailing status transitions.
var ValidStatusTransitions = map[string][]string{
	SailingStatusPlanned:   {SailingStatusOnSale, SailingStatusCancelled},
	SailingStatusOnSale:    {SailingStatusBoarding, SailingStatusCancelled},
	SailingStatusBoarding:  {SailingStatusCompleted, SailingStatusCancelled},
	SailingStatusCompleted: {},
	SailingStatusCancelled: {},
}

// Sailing represents a cruise sailing (voyage) with route and schedule information.
type Sailing struct {
	ID             int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID       int64     `gorm:"column:tenant_id;not null;uniqueIndex:uk_sailing_number" json:"tenant_id"`
	CruiseShipID   int64     `gorm:"column:cruise_ship_id;not null;index:idx_sailing_ship_date" json:"cruise_ship_id"`
	SailingNumber  string    `gorm:"column:sailing_number;size:20;not null;uniqueIndex:uk_sailing_number" json:"sailing_number"`
	RouteName      string    `gorm:"column:route_name;size:200;not null" json:"route_name"`
	DepartureDate  time.Time `gorm:"column:departure_date;type:date;not null;index:idx_sailing_ship_date" json:"departure_date"`
	ReturnDate     time.Time `gorm:"column:return_date;type:date;not null" json:"return_date"`
	DurationDays   int       `gorm:"column:duration_days;not null" json:"duration_days"`
	DeparturePort  string    `gorm:"column:departure_port;size:100;not null" json:"departure_port"`
	ArrivalPort    string    `gorm:"column:arrival_port;size:100;not null" json:"arrival_port"`
	RouteMapURL    *string   `gorm:"column:route_map_url;size:500" json:"route_map_url,omitempty"`
	MinPriceCents  int64     `gorm:"column:min_price_cents;not null" json:"min_price_cents"`
	Status         string    `gorm:"column:status;size:20;not null;default:planned" json:"status"`
	SalesStatus    string    `gorm:"column:sales_status;size:20;not null;default:open" json:"sales_status"`
	CreatedAt      time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`

	// Associations (not persisted directly, loaded via repository)
	PortsOfCall  []PortOfCall  `gorm:"foreignKey:SailingID" json:"ports_of_call,omitempty"`
	CabinPrices  []CabinPrice  `gorm:"foreignKey:SailingID" json:"cabin_prices,omitempty"`
	CabinInventory []CabinInventory `gorm:"foreignKey:SailingID" json:"cabin_inventory,omitempty"`
}

// TableName overrides the table name.
func (Sailing) TableName() string {
	return "sailing"
}

// CanTransitionTo checks if the sailing can transition to the given status.
func (s *Sailing) CanTransitionTo(newStatus string) bool {
	allowed, ok := ValidStatusTransitions[s.Status]
	if !ok {
		return false
	}
	for _, st := range allowed {
		if st == newStatus {
			return true
		}
	}
	return false
}

// IsBookable returns true if the sailing is available for booking.
func (s *Sailing) IsBookable() bool {
	return s.Status == SailingStatusOnSale && s.SalesStatus == SalesStatusOpen
}
