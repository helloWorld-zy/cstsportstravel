// Package domain defines GORM models for the Marketing domain.
package domain

import (
	"errors"
	"time"
)

// Banner position constants.
const (
	BannerPositionHomeTop  = "home_top"  // 首页顶部
	BannerPositionCategory = "category"  // 分类页
	BannerPositionChannel  = "channel"   // 频道页
)

// Banner status constants.
const (
	BannerStatusActive   = "active"   // 启用
	BannerStatusInactive = "inactive" // 停用
)

// Valid banner positions.
var validBannerPositions = map[string]bool{
	BannerPositionHomeTop:  true,
	BannerPositionCategory: true,
	BannerPositionChannel:  true,
}

// Errors for banner operations.
var (
	ErrBannerNotFound    = errors.New("banner not found")
	ErrInvalidPosition   = errors.New("invalid banner position")
	ErrInvalidSortItems  = errors.New("invalid sort items")
)

// Banner represents a homepage/category/channel banner.
// Supports multi-position configuration with display time range and sort order.
type Banner struct {
	ID        int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID  int64      `json:"tenant_id" gorm:"not null;index:idx_banner_tenant_position,priority:1"`
	Position  string     `json:"position" gorm:"type:varchar(20);not null;index:idx_banner_tenant_position,priority:2"`
	Title     string     `json:"title" gorm:"type:varchar(200)"`
	ImageURL  string     `json:"image_url" gorm:"type:varchar(500);not null"`
	LinkURL   string     `json:"link_url" gorm:"type:varchar(500)"`
	StartTime *time.Time `json:"start_time"`
	EndTime   *time.Time `json:"end_time"`
	SortOrder int        `json:"sort_order" gorm:"not null;default:0"`
	Status    string     `json:"status" gorm:"type:varchar(20);not null;default:'active'"`
	CreatedAt time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName returns the table name for GORM.
func (Banner) TableName() string {
	return "banner"
}

// ValidateBannerPosition checks if the given position is valid.
func ValidateBannerPosition(position string) error {
	if !validBannerPositions[position] {
		return ErrInvalidPosition
	}
	return nil
}

// IsActiveAt checks if the banner is active at the given time.
// A banner is active when:
// 1. Status is "active"
// 2. Current time is after StartTime (if set)
// 3. Current time is before EndTime (if set)
func (b *Banner) IsActiveAt(checkAt time.Time) bool {
	if b.Status != BannerStatusActive {
		return false
	}
	if b.StartTime != nil && checkAt.Before(*b.StartTime) {
		return false
	}
	if b.EndTime != nil && checkAt.After(*b.EndTime) {
		return false
	}
	return true
}

// BannerSortItem represents a single item in a batch sort operation.
type BannerSortItem struct {
	ID        int64 `json:"id"`
	SortOrder int   `json:"sort_order"`
}

// BannerSortRequest is the request body for batch sort operation.
type BannerSortRequest struct {
	Items []BannerSortItem `json:"items"`
}

// BannerListRequest holds query parameters for listing banners.
type BannerListRequest struct {
	Position string `form:"position"`
	Status   string `form:"status"`
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=20"`
}
