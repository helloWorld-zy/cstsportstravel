// Package domain defines GORM models for the Marketing domain.
package domain

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// Recommendation type constants.
const (
	RecommendationTypeProduct  = "product"  // 产品推荐
	RecommendationTypeCategory = "category" // 分类推荐
	RecommendationTypeActivity = "activity" // 活动推荐
	RecommendationTypeSmart    = "smart"    // 智能推荐
)

// Valid recommendation types.
var validRecommendationTypes = map[string]bool{
	RecommendationTypeProduct:  true,
	RecommendationTypeCategory: true,
	RecommendationTypeActivity: true,
	RecommendationTypeSmart:    true,
}

// Errors for recommendation operations.
var (
	ErrRecommendationNotFound    = errors.New("recommendation not found")
	ErrInvalidRecommendationType = errors.New("invalid recommendation type")
)

// RecommendationIDList is a JSONB-compatible type for storing []int64.
type RecommendationIDList []int64

// Value implements the driver.Valuer interface for database storage.
func (a RecommendationIDList) Value() (driver.Value, error) {
	if a == nil {
		return "[]", nil
	}
	return json.Marshal(a)
}

// Scan implements the sql.Scanner interface for database retrieval.
func (a *RecommendationIDList) Scan(src interface{}) error {
	if src == nil {
		*a = RecommendationIDList{}
		return nil
	}
	switch v := src.(type) {
	case []byte:
		return json.Unmarshal(v, a)
	case string:
		return json.Unmarshal([]byte(v), a)
	default:
		return fmt.Errorf("cannot scan %T into RecommendationIDList", src)
	}
}

// Recommendation represents a recommendation slot on the homepage/category page.
// Supports four types: product, category, activity, smart.
type Recommendation struct {
	ID        int64                `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID  int64                `json:"tenant_id" gorm:"not null;index:idx_recommendation_tenant"`
	Type      string               `json:"type" gorm:"type:varchar(20);not null"`
	Name      string               `json:"name" gorm:"type:varchar(200);not null"`
	TargetIDs RecommendationIDList `json:"target_ids" gorm:"type:jsonb;not null;default:'[]'"`
	MaxItems  int                  `json:"max_items" gorm:"not null;default:6"`
	SortOrder int                  `json:"sort_order" gorm:"not null;default:0"`
	Status    string               `json:"status" gorm:"type:varchar(20);not null;default:'active'"`
	CreatedAt time.Time            `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time            `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName returns the table name for GORM.
func (Recommendation) TableName() string {
	return "recommendation"
}

// ValidateRecommendationType checks if the given recommendation type is valid.
func ValidateRecommendationType(recType string) error {
	if !validRecommendationTypes[recType] {
		return ErrInvalidRecommendationType
	}
	return nil
}

// RecommendationListRequest holds query parameters for listing recommendations.
type RecommendationListRequest struct {
	Type     string `form:"type"`
	Status   string `form:"status"`
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"page_size,default=20"`
}
