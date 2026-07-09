// Package domain defines GORM models for the Marketing domain.
package domain

import "time"

// RFM segment constants.
const (
	RFMSegmentHighValue   = "high_value"
	RFMSegmentMediumValue = "medium_value"
	RFMSegmentLowValue    = "low_value"
)

// UserRFM represents the RFM (Recency/Frequency/Monetary) analysis for a user.
// Calculated daily by Asynq batch task.
type UserRFM struct {
	ID              int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID        int64     `json:"tenant_id" gorm:"not null;index:idx_rfm_tenant_user,priority:1"`
	UserID          int64     `json:"user_id" gorm:"not null;index:idx_rfm_tenant_user,priority:2"`
	RecencyDays      int   `json:"recency_days" gorm:"column:recency_days;not null"`
	Frequency90D     int   `json:"frequency_90d" gorm:"column:frequency_90d;not null"`
	MonetaryCents90D int64 `json:"monetary_cents_90d" gorm:"column:monetary_cents_90d;not null"`
	RScore          int       `json:"r_score" gorm:"type:smallint;not null"`
	FScore          int       `json:"f_score" gorm:"type:smallint;not null"`
	MScore          int       `json:"m_score" gorm:"type:smallint;not null"`
	Segment         string    `json:"segment" gorm:"type:varchar(20);not null;index:idx_rfm_segment"`
	CalculatedAt    time.Time `json:"calculated_at" gorm:"not null"`
}

// TableName returns the table name for GORM.
func (UserRFM) TableName() string {
	return "user_rfm"
}

// RFMSegmentSummary holds aggregated data for an RFM segment.
type RFMSegmentSummary struct {
	Segment           string  `json:"segment"`
	UserCount         int     `json:"user_count"`
	Percentage        float64 `json:"percentage"`
	AvgRecencyDays    float64 `json:"avg_recency_days"`
	AvgFrequency      float64 `json:"avg_frequency"`
	AvgMonetaryCents  int64   `json:"avg_monetary_cents"`
}

// RFMMatrixPoint represents a point in the RFM matrix visualization.
type RFMMatrixPoint struct {
	RScore int `json:"r_score"`
	FScore int `json:"f_score"`
	MScore int `json:"m_score"`
	Count  int `json:"count"`
}

// RFMAnalysisResponse is the response for the RFM analysis API.
type RFMAnalysisResponse struct {
	Segments []RFMSegmentSummary `json:"segments"`
	Matrix   []RFMMatrixPoint    `json:"matrix"`
}

// UserDashboardResponse is the response for the user dashboard API.
type UserDashboardResponse struct {
	RegisterCount  int              `json:"register_count"`
	DAU            int              `json:"dau"`
	MAU            int              `json:"mau"`
	RepurchaseRate float64          `json:"repurchase_rate"`
	UserProfile    UserProfileData  `json:"user_profile"`
}

// UserProfileData holds user profile distribution data.
type UserProfileData struct {
	GenderDistribution   []DimensionCount `json:"gender_distribution"`
	AgeDistribution      []DimensionCount `json:"age_distribution"`
	CityDistribution     []DimensionCount `json:"city_distribution"`
	SpendingPower        []DimensionCount `json:"spending_power"`
	TravelPreference     []DimensionCount `json:"travel_preference"`
	CategoryPreference   []DimensionCount `json:"category_preference"`
}

// DimensionCount is a generic dimension+count pair for distributions.
type DimensionCount struct {
	Dimension string  `json:"dimension"`
	Count     int     `json:"count"`
	Percentage float64 `json:"percentage"`
}

// RetentionData represents user retention analysis data.
type RetentionData struct {
	CohortDate      string    `json:"cohort_date"`
	CohortSize      int       `json:"cohort_size"`
	Retention1D     float64   `json:"retention_1d"`
	Retention7D     float64   `json:"retention_7d"`
	Retention30D    float64   `json:"retention_30d"`
}

// RetentionResponse is the response for the retention analysis API.
type RetentionResponse struct {
	Retention []RetentionData `json:"retention"`
}
