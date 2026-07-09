// Package service implements business logic for the analytics module.
package service

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/marketing/domain"
)

// UserAnalyticsService provides user analytics data.
type UserAnalyticsService struct {
	db     *gorm.DB
	logger *zap.Logger
}

// NewUserAnalyticsService creates a new UserAnalyticsService.
func NewUserAnalyticsService(db *gorm.DB, logger *zap.Logger) *UserAnalyticsService {
	return &UserAnalyticsService{db: db, logger: logger}
}

// GetUserDashboard returns user dashboard data including registration, DAU/MAU, repurchase rate.
func (s *UserAnalyticsService) GetUserDashboard(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time) (*domain.UserDashboardResponse, error) {
	// Registration count
	var registerCount int64
	err := s.db.WithContext(ctx).Table("users").
		Where("tenant_id = ? AND created_at BETWEEN ? AND ?", tenantID, dateFrom, dateTo.AddDate(0, 0, 1)).
		Count(&registerCount).Error
	if err != nil {
		return nil, fmt.Errorf("count registrations: %w", err)
	}

	// DAU (distinct users with orders today)
	today := time.Now().Format("2006-01-02")
	var dau int64
	err = s.db.WithContext(ctx).Table("orders").
		Where("tenant_id = ? AND DATE(created_at) = ? AND deleted_at IS NULL", tenantID, today).
		Distinct("user_id").
		Count(&dau).Error
	if err != nil {
		return nil, fmt.Errorf("count DAU: %w", err)
	}

	// MAU (distinct users with orders in last 30 days)
	monthAgo := time.Now().AddDate(0, 0, -30)
	var mau int64
	err = s.db.WithContext(ctx).Table("orders").
		Where("tenant_id = ? AND created_at >= ? AND deleted_at IS NULL", tenantID, monthAgo).
		Distinct("user_id").
		Count(&mau).Error
	if err != nil {
		return nil, fmt.Errorf("count MAU: %w", err)
	}

	// Repurchase rate (users with 2+ orders / users with 1+ orders)
	var repurchaseAgg struct {
		TotalUsers  int64
		RepeatUsers int64
	}
	err = s.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) as total_users,
			   COUNT(CASE WHEN order_count > 1 THEN 1 END) as repeat_users
		FROM (
			SELECT user_id, COUNT(*) as order_count
			FROM orders
			WHERE tenant_id = ? AND created_at >= ? AND deleted_at IS NULL
			GROUP BY user_id
		) t
	`, tenantID, dateFrom).Scan(&repurchaseAgg).Error
	if err != nil {
		s.logger.Warn("failed to calculate repurchase rate", zap.Error(err))
	}
	totalUsers := repurchaseAgg.TotalUsers
	repeatUsers := repurchaseAgg.RepeatUsers

	var repurchaseRate float64
	if totalUsers > 0 {
		repurchaseRate = float64(repeatUsers) / float64(totalUsers)
	}

	// User profile distribution
	profile := domain.UserProfileData{
		GenderDistribution: s.getDistribution(ctx, tenantID, "users", "gender", dateFrom, dateTo),
		AgeDistribution:    s.getAgeDistribution(ctx, tenantID, dateFrom, dateTo),
		CityDistribution:   s.getDistribution(ctx, tenantID, "users", "city", dateFrom, dateTo),
	}

	return &domain.UserDashboardResponse{
		RegisterCount:  int(registerCount),
		DAU:            int(dau),
		MAU:            int(mau),
		RepurchaseRate: repurchaseRate,
		UserProfile:    profile,
	}, nil
}

// GetRFMAnalysis returns RFM user segmentation data.
func (s *UserAnalyticsService) GetRFMAnalysis(ctx context.Context, tenantID int64) (*domain.RFMAnalysisResponse, error) {
	// Get segment summaries
	type SegmentAgg struct {
		Segment          string
		UserCount        int
		AvgRecencyDays   float64
		AvgFrequency     float64
		AvgMonetaryCents int64
	}

	var segmentAggs []SegmentAgg
	err := s.db.WithContext(ctx).Table("user_rfm").
		Select(`
			segment,
			COUNT(*) as user_count,
			AVG(recency_days) as avg_recency_days,
			AVG(frequency_90d) as avg_frequency,
			AVG(monetary_cents_90d) as avg_monetary_cents
		`).
		Where("tenant_id = ?", tenantID).
		Group("segment").
		Scan(&segmentAggs).Error
	if err != nil {
		return nil, fmt.Errorf("query RFM segments: %w", err)
	}

	// Calculate total for percentages
	totalUsers := 0
	for _, s := range segmentAggs {
		totalUsers += s.UserCount
	}

	segments := make([]domain.RFMSegmentSummary, len(segmentAggs))
	for i, agg := range segmentAggs {
		var pct float64
		if totalUsers > 0 {
			pct = float64(agg.UserCount) / float64(totalUsers)
		}
		segments[i] = domain.RFMSegmentSummary{
			Segment:          agg.Segment,
			UserCount:        agg.UserCount,
			Percentage:       pct,
			AvgRecencyDays:   agg.AvgRecencyDays,
			AvgFrequency:     agg.AvgFrequency,
			AvgMonetaryCents: agg.AvgMonetaryCents,
		}
	}

	// Get RFM matrix data
	var matrix []domain.RFMMatrixPoint
	err = s.db.WithContext(ctx).Table("user_rfm").
		Select("r_score, f_score, m_score, COUNT(*) as count").
		Where("tenant_id = ?", tenantID).
		Group("r_score, f_score, m_score").
		Order("r_score DESC, f_score DESC, m_score DESC").
		Scan(&matrix).Error
	if err != nil {
		return nil, fmt.Errorf("query RFM matrix: %w", err)
	}

	return &domain.RFMAnalysisResponse{
		Segments: segments,
		Matrix:   matrix,
	}, nil
}

// GetRetention returns user retention analysis (cohort analysis).
func (s *UserAnalyticsService) GetRetention(ctx context.Context, tenantID int64, cohortDateFrom, cohortDateTo time.Time, retentionDays int) (*domain.RetentionResponse, error) {
	type CohortRow struct {
		CohortDate string
		CohortSize int64
	}

	// Get cohort sizes (users who registered on each date)
	var cohorts []CohortRow
	err := s.db.WithContext(ctx).Raw(`
		SELECT DATE(created_at) as cohort_date, COUNT(*) as cohort_size
		FROM users
		WHERE tenant_id = ? AND created_at BETWEEN ? AND ?
		GROUP BY DATE(created_at)
		ORDER BY cohort_date
	`, tenantID, cohortDateFrom, cohortDateTo.AddDate(0, 0, 1)).Scan(&cohorts).Error
	if err != nil {
		return nil, fmt.Errorf("query cohorts: %w", err)
	}

	var retention []domain.RetentionData
	for _, cohort := range cohorts {
		cohortDay, _ := time.Parse("2006-01-02", cohort.CohortDate)

		// Count retained users (users who placed orders N days after registration)
		retentionDaysList := []int{1, 7, 30}
		retentionRates := make(map[int]float64)

		for _, days := range retentionDaysList {
			if days > retentionDays {
				continue
			}
			targetDate := cohortDay.AddDate(0, 0, days)

			var retainedCount int64
			err = s.db.WithContext(ctx).Raw(`
				SELECT COUNT(DISTINCT o.user_id)
				FROM orders o
				INNER JOIN users u ON o.user_id = u.id AND u.tenant_id = o.tenant_id
				WHERE o.tenant_id = ? AND DATE(u.created_at) = ? AND DATE(o.created_at) = ?
			`, tenantID, cohort.CohortDate, targetDate.Format("2006-01-02")).Scan(&retainedCount).Error
			if err != nil {
				s.logger.Warn("failed to count retained users",
					zap.String("cohort", cohort.CohortDate),
					zap.Int("days", days),
					zap.Error(err),
				)
				continue
			}

			if cohort.CohortSize > 0 {
				retentionDaysList_rate := float64(retainedCount) / float64(cohort.CohortSize)
				retentionRates[days] = retentionDaysList_rate
			}
		}

		retention = append(retention, domain.RetentionData{
			CohortDate:   cohort.CohortDate,
			CohortSize:   int(cohort.CohortSize),
			Retention1D:  retentionRates[1],
			Retention7D:  retentionRates[7],
			Retention30D: retentionRates[30],
		})
	}

	return &domain.RetentionResponse{Retention: retention}, nil
}

// getDistribution returns dimension distribution from user profiles.
func (s *UserAnalyticsService) getDistribution(ctx context.Context, tenantID int64, table, field string, dateFrom, dateTo time.Time) []domain.DimensionCount {
	type Row struct {
		Dimension string
		Count     int
	}

	var rows []Row
	err := s.db.WithContext(ctx).Table(table).
		Select(fmt.Sprintf("COALESCE(%s, 'unknown') as dimension, COUNT(*) as count", field)).
		Where("tenant_id = ? AND created_at BETWEEN ? AND ?", tenantID, dateFrom, dateTo.AddDate(0, 0, 1)).
		Group(field).
		Order("count DESC").
		Limit(10).
		Scan(&rows).Error
	if err != nil {
		s.logger.Warn("failed to get distribution", zap.String("field", field), zap.Error(err))
		return nil
	}

	total := 0
	for _, r := range rows {
		total += r.Count
	}

	result := make([]domain.DimensionCount, len(rows))
	for i, r := range rows {
		var pct float64
		if total > 0 {
			pct = float64(r.Count) / float64(total)
		}
		result[i] = domain.DimensionCount{
			Dimension:  r.Dimension,
			Count:      r.Count,
			Percentage: pct,
		}
	}
	return result
}

// getAgeDistribution returns age group distribution.
func (s *UserAnalyticsService) getAgeDistribution(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time) []domain.DimensionCount {
	type Row struct {
		AgeGroup string
		Count    int
	}

	var rows []Row
	err := s.db.WithContext(ctx).Raw(`
		SELECT
			CASE
				WHEN age < 18 THEN '0-17'
				WHEN age BETWEEN 18 AND 24 THEN '18-24'
				WHEN age BETWEEN 25 AND 34 THEN '25-34'
				WHEN age BETWEEN 35 AND 44 THEN '35-44'
				WHEN age BETWEEN 45 AND 54 THEN '45-54'
				WHEN age >= 55 THEN '55+'
				ELSE 'unknown'
			END as age_group,
			COUNT(*) as count
		FROM users
		WHERE tenant_id = ? AND created_at BETWEEN ? AND ?
		GROUP BY age_group
		ORDER BY count DESC
	`, tenantID, dateFrom, dateTo.AddDate(0, 0, 1)).Scan(&rows).Error
	if err != nil {
		s.logger.Warn("failed to get age distribution", zap.Error(err))
		return nil
	}

	total := 0
	for _, r := range rows {
		total += r.Count
	}

	result := make([]domain.DimensionCount, len(rows))
	for i, r := range rows {
		var pct float64
		if total > 0 {
			pct = float64(r.Count) / float64(total)
		}
		result[i] = domain.DimensionCount{
			Dimension:  r.AgeGroup,
			Count:      r.Count,
			Percentage: pct,
		}
	}
	return result
}
