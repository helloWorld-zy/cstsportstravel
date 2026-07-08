// Package domain defines GORM models for the Marketing domain.
package domain

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"time"
)

// Campaign page status constants.
const (
	CampaignPageStatusDraft     = "draft"     // 草稿
	CampaignPageStatusPublished = "published" // 已发布
	CampaignPageStatusOffline   = "offline"   // 已下线
)

// Component type constants for campaign page visual editor.
const (
	ComponentTypeBanner     = "banner"       // 顶部Banner
	ComponentTypeCouponClaim = "coupon_claim" // 优惠券领取
	ComponentTypeProductList = "product_list" // 产品列表
	ComponentTypeCountdown  = "countdown"    // 倒计时
	ComponentTypeRules      = "rules"        // 规则说明
	ComponentTypeShare      = "share"        // 分享配置
)

// EscapeComponentStrings recursively HTML-escapes all string values in component props.
// This prevents XSS when component props are rendered on public pages.
func EscapeComponentStrings(props map[string]interface{}) map[string]interface{} {
	if props == nil {
		return nil
	}
	escaped := make(map[string]interface{}, len(props))
	for k, v := range props {
		switch val := v.(type) {
		case string:
			escaped[k] = html.EscapeString(val)
		case map[string]interface{}:
			escaped[k] = EscapeComponentStrings(val)
		case []interface{}:
			escaped[k] = escapeSliceStrings(val)
		default:
			escaped[k] = v
		}
	}
	return escaped
}

func escapeSliceStrings(items []interface{}) []interface{} {
	if items == nil {
		return nil
	}
	escaped := make([]interface{}, len(items))
	for i, v := range items {
		switch val := v.(type) {
		case string:
			escaped[i] = html.EscapeString(val)
		case map[string]interface{}:
			escaped[i] = EscapeComponentStrings(val)
		case []interface{}:
			escaped[i] = escapeSliceStrings(val)
		default:
			escaped[i] = v
		}
	}
	return escaped
}

var validComponentTypes = map[string]bool{
	ComponentTypeBanner:      true,
	ComponentTypeCouponClaim: true,
	ComponentTypeProductList: true,
	ComponentTypeCountdown:   true,
	ComponentTypeRules:       true,
	ComponentTypeShare:       true,
}

// Errors for campaign page operations.
var (
	ErrCampaignPageNotFound     = errors.New("campaign page not found")
	ErrCampaignPageNotDraft     = errors.New("campaign page is not in draft status")
	ErrCampaignPageNotPublished = errors.New("campaign page is not published")
	ErrNoComponents             = errors.New("campaign page has no components")
	ErrInvalidComponentType     = errors.New("invalid component type")
	ErrMissingComponentProps    = errors.New("component props is required")
	ErrInvalidComponentOrder    = errors.New("component order must be > 0")
	ErrInvalidSlug              = errors.New("invalid slug format")
)

// ComponentConfig represents a single component in the campaign page.
// Stored as JSONB array in the campaign_page.components field.
type ComponentConfig struct {
	Type  string                 `json:"type"`
	Order int                    `json:"order"`
	Props map[string]interface{} `json:"props"`
}

// Validate checks if the component configuration is valid.
func (c *ComponentConfig) Validate() error {
	if !validComponentTypes[c.Type] {
		return fmt.Errorf("%w: %s", ErrInvalidComponentType, c.Type)
	}
	if c.Props == nil {
		return ErrMissingComponentProps
	}
	if c.Order <= 0 {
		return ErrInvalidComponentOrder
	}
	return nil
}

// ComponentConfigArray is a JSONB-compatible type for storing component configurations.
type ComponentConfigArray []ComponentConfig

// Value implements the driver.Valuer interface for database storage.
func (a ComponentConfigArray) Value() (driver.Value, error) {
	if a == nil {
		return "[]", nil
	}
	escaped := make(ComponentConfigArray, len(a))
	for i, comp := range a {
		escaped[i] = ComponentConfig{
			Type:  comp.Type,
			Order: comp.Order,
			Props: EscapeComponentStrings(comp.Props),
		}
	}
	return json.Marshal(escaped)
}

// Scan implements the sql.Scanner interface for database retrieval.
func (a *ComponentConfigArray) Scan(src interface{}) error {
	if src == nil {
		*a = ComponentConfigArray{}
		return nil
	}
	switch v := src.(type) {
	case []byte:
		return json.Unmarshal(v, a)
	case string:
		return json.Unmarshal([]byte(v), a)
	default:
		return fmt.Errorf("cannot scan %T into ComponentConfigArray", src)
	}
}

// CampaignPage represents a marketing campaign page.
// Components are stored as a JSONB array of ComponentConfig.
// Supports scheduled publish/offline via Asynq delayed tasks.
type CampaignPage struct {
	ID          int64                `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID    int64                `json:"tenant_id" gorm:"not null;index:idx_campaign_page_tenant_status,priority:1"`
	Name        string               `json:"name" gorm:"type:varchar(200);not null"`
	Slug        string               `json:"slug" gorm:"type:varchar(100);uniqueIndex"`
	Components  ComponentConfigArray `json:"components" gorm:"type:jsonb;not null;default:'[]'"`
	H5URL       string               `json:"h5_url" gorm:"type:varchar(500)"`
	QRCodeURL   string               `json:"qr_code_url" gorm:"type:varchar(500)"`
	Status      string               `json:"status" gorm:"type:varchar(20);not null;default:'draft';index:idx_campaign_page_tenant_status,priority:2"`
	PublishAt   *time.Time           `json:"publish_at"`
	OfflineAt   *time.Time           `json:"offline_at"`
	PublishedAt *time.Time           `json:"published_at"`
	CreatedBy   int64                `json:"created_by" gorm:"not null"`
	CreatedAt   time.Time            `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time            `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName returns the table name for GORM.
func (CampaignPage) TableName() string {
	return "campaign_page"
}

// ValidateComponentType checks if the given component type is valid.
func ValidateComponentType(compType string) error {
	if !validComponentTypes[compType] {
		return fmt.Errorf("%w: %s", ErrInvalidComponentType, compType)
	}
	return nil
}

// IsPublishable checks if the campaign page can be published.
// A page is publishable when it's in draft status and has at least one component.
func (cp *CampaignPage) IsPublishable() bool {
	return cp.Status == CampaignPageStatusDraft && len(cp.Components) > 0
}

// IsOnline checks if the campaign page is currently online.
// A page is online when:
// 1. Status is "published"
// 2. OfflineAt is nil or in the future
func (cp *CampaignPage) IsOnline() bool {
	if cp.Status != CampaignPageStatusPublished {
		return false
	}
	if cp.OfflineAt != nil && time.Now().After(*cp.OfflineAt) {
		return false
	}
	return true
}

// CampaignPageListRequest holds query parameters for listing campaign pages.
type CampaignPageListRequest struct {
	Status   string `form:"status"`
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=20"`
}

// PublishRequest is the request body for publishing a campaign page.
type PublishRequest struct {
	PublishAt *time.Time `json:"publish_at"` // nil means publish immediately
}

// CampaignPageSEO holds SEO metadata for the campaign page.
type CampaignPageSEO struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Image       string `json:"image"`
}

// CampaignPagePublicResponse is the public API response for a campaign page.
type CampaignPagePublicResponse struct {
	Name       string               `json:"name"`
	Components ComponentConfigArray `json:"components"`
	SEO        CampaignPageSEO      `json:"seo"`
}
