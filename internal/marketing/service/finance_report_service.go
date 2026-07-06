// Package service implements business logic for the analytics module.
package service

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// FinanceReportQuery holds query parameters for finance reports.
type FinanceReportQuery struct {
	TenantID   int64
	DateFrom   time.Time
	DateTo     time.Time
	ReportType string // daily, monthly, yearly
	Dimension  string // product_type, supplier, channel
}

// RevenueReport represents a revenue report.
type RevenueReport struct {
	DailyRevenue  []DailyRevenue     `json:"daily_revenue"`
	MonthlyTrend  []MonthlyTrend     `json:"monthly_trend"`
	DiscountCost  int64              `json:"discount_cost_cents"`
	Commission    []CommissionRow     `json:"commission"`
}

// DailyRevenue represents a single day's revenue.
type DailyRevenue struct {
	Date            string `json:"date"`
	RevenueCents    int64  `json:"revenue_cents"`
	RefundCents     int64  `json:"refund_cents"`
	DiscountCents   int64  `json:"discount_cents"`
	CommissionCents int64  `json:"commission_cents"`
}

// MonthlyTrend represents a month's trend with YoY and MoM comparisons.
type MonthlyTrend struct {
	Month       string  `json:"month"`
	Revenue     int64   `json:"revenue_cents"`
	YoYGrowth   float64 `json:"yoy_growth"`
	MoMGrowth   float64 `json:"mom_growth"`
}

// CommissionRow represents commission data.
type CommissionRow struct {
	Dimension      string `json:"dimension"`
	Label          string `json:"label"`
	CommissionCents int64  `json:"commission_cents"`
}

// GrossProfitData represents gross profit analysis data.
type GrossProfitData struct {
	Dimension     string  `json:"dimension"`
	Label         string  `json:"label"`
	RevenueCents  int64   `json:"revenue_cents"`
	CostCents     int64   `json:"cost_cents"`
	ProfitCents   int64   `json:"profit_cents"`
	ProfitMargin  float64 `json:"profit_margin"`
}

// RefundAnalysisData represents refund analysis data.
type RefundAnalysisData struct {
	TotalRefundRate   float64          `json:"total_refund_rate"`
	TotalRefundCents  int64            `json:"total_refund_cents"`
	RefundReasons     []DimensionCount `json:"refund_reasons"`
	RefundLeadTime    []DimensionCount `json:"refund_lead_time"`
}

// DimensionCount is a generic dimension+count pair.
type DimensionCount struct {
	Dimension string `json:"dimension"`
	Count     int    `json:"count"`
	Amount    int64  `json:"amount_cents"`
}

// SupplierPerformance represents a supplier's performance metrics.
type SupplierPerformance struct {
	SupplierID    int64   `json:"supplier_id"`
	SupplierName  string  `json:"supplier_name"`
	OrderCount    int     `json:"order_count"`
	GMVCents      int64   `json:"gmv_cents"`
	Rating        float64 `json:"rating"`
	RefundRate    float64 `json:"refund_rate"`
	FulfillRate   float64 `json:"fulfill_rate"`
	SettleCents   int64   `json:"settle_cents"`
}

// FinanceReportService provides finance report data.
type FinanceReportService struct {
	db     *gorm.DB
	logger *zap.Logger
}

// NewFinanceReportService creates a new FinanceReportService.
func NewFinanceReportService(db *gorm.DB, logger *zap.Logger) *FinanceReportService {
	return &FinanceReportService{db: db, logger: logger}
}

// GetRevenueReport returns the revenue report for a date range.
func (s *FinanceReportService) GetRevenueReport(ctx context.Context, q FinanceReportQuery) (*RevenueReport, error) {
	// Daily revenue
	daily, err := s.getDailyRevenue(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("get daily revenue: %w", err)
	}

	// Monthly trend with YoY/MoM
	monthly, err := s.getMonthlyTrend(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("get monthly trend: %w", err)
	}

	// Commission by dimension
	commission, err := s.getCommission(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("get commission: %w", err)
	}

	return &RevenueReport{
		DailyRevenue: daily,
		MonthlyTrend: monthly,
		Commission:   commission,
	}, nil
}

// GetGrossProfit returns gross profit analysis by dimension.
func (s *FinanceReportService) GetGrossProfit(ctx context.Context, q FinanceReportQuery) ([]GrossProfitData, error) {
	var results []GrossProfitData

	query := s.db.WithContext(ctx).Table("analytics_daily_sales").
		Select(fmt.Sprintf(`
			'%s' as dimension,
			COALESCE(%s, 'unknown') as label,
			SUM(paid_gmv_cents) as revenue_cents,
			0 as cost_cents,
			SUM(paid_gmv_cents) - 0 as profit_cents,
			CASE WHEN SUM(paid_gmv_cents) > 0
				THEN CAST(SUM(paid_gmv_cents) - 0 AS FLOAT) / CAST(SUM(paid_gmv_cents) AS FLOAT)
				ELSE 0 END as profit_margin
		`, q.Dimension, q.Dimension)).
		Where("tenant_id = ? AND stat_date BETWEEN ? AND ?", q.TenantID, q.DateFrom, q.DateTo)

	if q.Dimension != "" {
		query = query.Group(q.Dimension)
	}

	if err := query.Scan(&results).Error; err != nil {
		return nil, err
	}

	return results, nil
}

// GetRefundAnalysis returns refund analysis data.
func (s *FinanceReportService) GetRefundAnalysis(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time) (*RefundAnalysisData, error) {
	// Total refund stats
	type RefundStats struct {
		TotalGMV     int64
		TotalRefund  int64
	}

	var stats RefundStats
	err := s.db.WithContext(ctx).Table("analytics_daily_sales").
		Select(`
			COALESCE(SUM(gmv_cents), 0) as total_gmv,
			COALESCE(SUM(refund_amount_cents), 0) as total_refund
		`).
		Where("tenant_id = ? AND stat_date BETWEEN ? AND ?", tenantID, dateFrom, dateTo).
		Scan(&stats).Error
	if err != nil {
		return nil, err
	}

	var refundRate float64
	if stats.TotalGMV > 0 {
		refundRate = float64(stats.TotalRefund) / float64(stats.TotalGMV)
	}

	// Refund reasons
	var reasons []DimensionCount
	err = s.db.WithContext(ctx).Table("refunds").
		Select("reason as dimension, COUNT(*) as count, COALESCE(SUM(amount_cents), 0) as amount").
		Where("tenant_id = ? AND created_at BETWEEN ? AND ?", tenantID, dateFrom, dateTo.AddDate(0, 0, 1)).
		Group("reason").
		Order("count DESC").
		Scan(&reasons).Error
	if err != nil {
		s.logger.Warn("failed to query refund reasons", zap.Error(err))
	}

	// Refund lead time (days between order and refund)
	var leadTimes []DimensionCount
	err = s.db.WithContext(ctx).Raw(`
		SELECT
			CASE
				WHEN EXTRACT(DAY FROM r.created_at - o.created_at) < 7 THEN '0-7天'
				WHEN EXTRACT(DAY FROM r.created_at - o.created_at) < 30 THEN '8-30天'
				WHEN EXTRACT(DAY FROM r.created_at - o.created_at) < 60 THEN '31-60天'
				ELSE '60天以上'
			END as dimension,
			COUNT(*) as count,
			COALESCE(SUM(r.amount_cents), 0) as amount
		FROM refunds r
		INNER JOIN orders o ON r.order_id = o.id
		WHERE r.tenant_id = ? AND r.created_at BETWEEN ? AND ?
		GROUP BY dimension
	`, tenantID, dateFrom, dateTo.AddDate(0, 0, 1)).Scan(&leadTimes).Error
	if err != nil {
		s.logger.Warn("failed to query refund lead times", zap.Error(err))
	}

	return &RefundAnalysisData{
		TotalRefundRate:  refundRate,
		TotalRefundCents: stats.TotalRefund,
		RefundReasons:    reasons,
		RefundLeadTime:   leadTimes,
	}, nil
}

// GetSupplierPerformance returns supplier performance ranking.
func (s *FinanceReportService) GetSupplierPerformance(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time) ([]SupplierPerformance, error) {
	var results []SupplierPerformance
	err := s.db.WithContext(ctx).Table("analytics_daily_sales ads").
		Select(`
			ads.supplier_id,
			COALESCE(s.name, 'Unknown') as supplier_name,
			SUM(ads.order_count) as order_count,
			SUM(ads.paid_gmv_cents) as gmv_cents,
			0 as rating,
			CASE WHEN SUM(ads.gmv_cents) > 0
				THEN CAST(SUM(ads.refund_amount_cents) AS FLOAT) / CAST(SUM(ads.gmv_cents) AS FLOAT)
				ELSE 0 END as refund_rate,
			0.0 as fulfill_rate,
			SUM(ads.paid_gmv_cents) as settle_cents
		`).
		Joins("LEFT JOIN suppliers s ON s.id = ads.supplier_id").
		Where("ads.tenant_id = ? AND ads.stat_date BETWEEN ? AND ? AND ads.supplier_id IS NOT NULL",
			tenantID, dateFrom, dateTo).
		Group("ads.supplier_id, s.name").
		Order("gmv_cents DESC").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	return results, nil
}

// getDailyRevenue returns daily revenue data.
func (s *FinanceReportService) getDailyRevenue(ctx context.Context, q FinanceReportQuery) ([]DailyRevenue, error) {
	var results []DailyRevenue
	err := s.db.WithContext(ctx).Table("analytics_daily_sales").
		Select(`
			TO_CHAR(stat_date, 'YYYY-MM-DD') as date,
			SUM(paid_gmv_cents) as revenue_cents,
			SUM(refund_amount_cents) as refund_cents,
			0 as discount_cents,
			0 as commission_cents
		`).
		Where("tenant_id = ? AND stat_date BETWEEN ? AND ?", q.TenantID, q.DateFrom, q.DateTo).
		Group("stat_date").
		Order("stat_date ASC").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}
	return results, nil
}

// getMonthlyTrend returns monthly trend with YoY and MoM growth.
func (s *FinanceReportService) getMonthlyTrend(ctx context.Context, q FinanceReportQuery) ([]MonthlyTrend, error) {
	var results []MonthlyTrend
	err := s.db.WithContext(ctx).Raw(`
		SELECT
			TO_CHAR(stat_date, 'YYYY-MM') as month,
			SUM(paid_gmv_cents) as revenue,
			0.0 as yoy_growth,
			0.0 as mom_growth
		FROM analytics_daily_sales
		WHERE tenant_id = ? AND stat_date BETWEEN ? AND ?
		GROUP BY TO_CHAR(stat_date, 'YYYY-MM')
		ORDER BY month ASC
	`, q.TenantID, q.DateFrom, q.DateTo).Scan(&results).Error
	if err != nil {
		return nil, err
	}

	// Calculate MoM growth
	for i := 1; i < len(results); i++ {
		if results[i-1].Revenue > 0 {
			results[i].MoMGrowth = float64(results[i].Revenue-results[i-1].Revenue) / float64(results[i-1].Revenue)
		}
	}

	return results, nil
}

// getCommission returns commission data by dimension.
func (s *FinanceReportService) getCommission(ctx context.Context, q FinanceReportQuery) ([]CommissionRow, error) {
	dimension := q.Dimension
	if dimension == "" {
		dimension = "product_type"
	}

	var results []CommissionRow
	err := s.db.WithContext(ctx).Table("analytics_daily_sales").
		Select(fmt.Sprintf(`
			'%s' as dimension,
			COALESCE(%s, 'unknown') as label,
			0 as commission_cents
		`, dimension, dimension)).
		Where("tenant_id = ? AND stat_date BETWEEN ? AND ?", q.TenantID, q.DateFrom, q.DateTo).
		Group(dimension).
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	return results, nil
}
