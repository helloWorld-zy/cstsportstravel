package model

import (
	"time"
)

// StopType constants define the type of port stop.
const (
	StopTypeSeaDay  = "sea_day"   // 海上航行日
	StopTypePortDay = "port_day"  // 停靠港口日
	StopTypeHalfDay = "half_day"  // 半天停靠
)

// PortOfCall represents a port stop in a sailing itinerary.
// Arrival/departure times are stored in local port time with timezone.
type PortOfCall struct {
	ID            int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID      int64      `gorm:"column:tenant_id;not null;index:idx_port_of_call_sailing" json:"tenant_id"`
	SailingID     int64      `gorm:"column:sailing_id;not null;index:idx_port_of_call_sailing" json:"sailing_id"`
	PortOrder     int        `gorm:"column:port_order;not null" json:"port_order"`
	PortName      string     `gorm:"column:port_name;size:100;not null" json:"port_name"`
	PortCode      *string    `gorm:"column:port_code;size:10" json:"port_code,omitempty"`
	Country       string     `gorm:"column:country;size:50;not null" json:"country"`
	ArrivalTime   time.Time  `gorm:"column:arrival_time;type:timestamptz;not null" json:"arrival_time"`
	DepartureTime time.Time  `gorm:"column:departure_time;type:timestamptz;not null" json:"departure_time"`
	StayHours     *float64   `gorm:"column:stay_hours;type:decimal(4,1)" json:"stay_hours,omitempty"`
	StopType      string     `gorm:"column:stop_type;size:20;not null" json:"stop_type"`
	Timezone      *string    `gorm:"column:timezone;size:50" json:"timezone,omitempty"`
}

// TableName overrides the table name.
func (PortOfCall) TableName() string {
	return "port_of_call"
}
