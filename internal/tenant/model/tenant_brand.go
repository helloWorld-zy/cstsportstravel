package model

import (
	"encoding/json"
	"time"
)

// TenantBrand represents brand customization configuration for a tenant.
// Includes global styles, header, homepage modules, and footer settings.
type TenantBrand struct {
	ID                   int64           `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID             int64           `gorm:"column:tenant_id;not null;uniqueIndex" json:"tenant_id"`
	LogoURL              *string         `gorm:"column:logo_url;size:500" json:"logo_url,omitempty"`
	FaviconURL           *string         `gorm:"column:favicon_url;size:500" json:"favicon_url,omitempty"`
	PrimaryColor         *string         `gorm:"column:primary_color;size:7" json:"primary_color,omitempty"`
	SecondaryColor       *string         `gorm:"column:secondary_color;size:7" json:"secondary_color,omitempty"`
	ButtonBorderRadius   *int            `gorm:"column:button_border_radius" json:"button_border_radius,omitempty"`
	FontFamily           *string         `gorm:"column:font_family;size:100" json:"font_family,omitempty"`
	BannerConfig         json.RawMessage `gorm:"column:banner_config;type:jsonb" json:"banner_config,omitempty"`
	RecommendationConfig json.RawMessage `gorm:"column:recommendation_config;type:jsonb" json:"recommendation_config,omitempty"`
	FooterConfig         json.RawMessage `gorm:"column:footer_config;type:jsonb" json:"footer_config,omitempty"`
	MiniprogramTheme     json.RawMessage `gorm:"column:miniprogram_theme;type:jsonb" json:"miniprogram_theme,omitempty"`
	CreatedAt            time.Time       `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt            time.Time       `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

// TableName overrides the table name.
func (TenantBrand) TableName() string {
	return "tenant_brand"
}

// BannerConfigItem represents a single banner configuration entry.
type BannerConfigItem struct {
	ImageURL  string `json:"image_url"`
	Title     string `json:"title,omitempty"`
	LinkURL   string `json:"link_url,omitempty"`
	SortOrder int    `json:"sort_order"`
}

// RecommendationConfig represents recommendation slot configuration.
type RecommendationConfig struct {
	Type     string `json:"type"`      // smart/product/category/activity
	MaxItems int    `json:"max_items"`
}

// FooterConfig represents footer information configuration.
type FooterConfig struct {
	CompanyName string `json:"company_name,omitempty"`
	ICPNumber   string `json:"icp_number,omitempty"`
	Phone       string `json:"phone,omitempty"`
	Address     string `json:"address,omitempty"`
}
