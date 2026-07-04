package model

import (
	"time"
)

// CabinInventory represents the inventory matrix for a cabin category on a specific sailing.
// Tracks total, sold, reserved, and maintenance counts.
// available_count is a generated column: total_count - sold_count - reserved_count - maintenance_count.
type CabinInventory struct {
	ID                int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID          int64     `gorm:"column:tenant_id;not null;uniqueIndex:uk_cabin_inventory_sailing_cat" json:"tenant_id"`
	SailingID         int64     `gorm:"column:sailing_id;not null;uniqueIndex:uk_cabin_inventory_sailing_cat" json:"sailing_id"`
	CabinCategoryID   int64     `gorm:"column:cabin_category_id;not null;uniqueIndex:uk_cabin_inventory_sailing_cat" json:"cabin_category_id"`
	TotalCount        int       `gorm:"column:total_count;not null" json:"total_count"`
	SoldCount         int       `gorm:"column:sold_count;not null;default:0" json:"sold_count"`
	ReservedCount     int       `gorm:"column:reserved_count;not null;default:0" json:"reserved_count"`
	MaintenanceCount  int       `gorm:"column:maintenance_count;not null;default:0" json:"maintenance_count"`
	AvailableCount    int       `gorm:"column:available_count;->;type:INTEGER GENERATED ALWAYS AS (total_count - sold_count - reserved_count - maintenance_count) STORED" json:"available_count"`
	CreatedAt         time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt         time.Time `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

// TableName overrides the table name.
func (CabinInventory) TableName() string {
	return "cabin_inventory"
}

// IsAvailable returns true if there are available cabins.
func (ci *CabinInventory) IsAvailable() bool {
	return ci.AvailableCount > 0
}

// Redis key patterns for atomic inventory operations.
const (
	// RedisKeyCabinReserved is the key pattern for reserved cabin count in Redis.
	// Format: cabin:reserved:{tenant_id}:{sailing_id}:{cabin_category_id}
	RedisKeyCabinReserved = "cabin:reserved:%d:%d:%d"
)

// GetStockStatus returns a stock status string based on available cabin count.
// Used by the C端 calendar view to indicate availability.
func GetStockStatus(available int) string {
	switch {
	case available <= 0:
		return "sold_out"
	case available <= 5:
		return "tight"
	default:
		return "sufficient"
	}
}

// CabinReservedEntry represents a single reserved entry stored in Redis.
// Used for timeout-based auto-release via Asynq delayed task.
type CabinReservedEntry struct {
	SailingID       int64  `json:"sailing_id"`
	CabinCategoryID int64  `json:"cabin_category_id"`
	TenantID        int64  `json:"tenant_id"`
	ReservedAt      int64  `json:"reserved_at"` // Unix timestamp
}
