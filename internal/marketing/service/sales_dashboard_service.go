// Package service implements business logic for the analytics module.
package service

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/marketing/domain"
	"github.com/travel-booking/server/internal/marketing/event"
)

// SalesDashboardQuery holds query parameters for the sales dashboard.
type SalesDashboardQuery struct {
	TenantID      int64
	DateFrom      time.Time
	DateTo        time.Time
	ProductType   string
	DestinationID *int64
	SupplierID    *int64
	Granularity   string // day, week, month, quarter
}

// SalesDashboardService provides sales dashboard data.
type SalesDashboardService struct {
	db         *gorm.DB
	aggregator *event.SalesAggregator
	logger     *zap.Logger
}

// NewSalesDashboardService creates a new SalesDashboardService.
func NewSalesDashboardService(db *gorm.DB, aggregator *event.SalesAggregator, logger *zap.Logger) *SalesDashboardService {
	return &SalesDashboardService{db: db, aggregator: aggregator, logger: logger}
}

// GetDashboard returns the sales dashboard data with summary, trend, and breakdown by product type.
func (s *SalesDashboardService) GetDashboard(ctx context.Context, q SalesDashboardQuery) (*domain.SalesDashboardResponse, error) {
	// Get summary from T+1 data
	summary, err := s.getSummary(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("get summary: %w", err)
	}

	// Get trend data
	trend, err := s.getTrend(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("get trend: %w", err)
	}

	// Get breakdown by product type
	byProductType, err := s.getByDimension(ctx, q, "product_type")
	if err != nil {
		return nil, fmt.Errorf("get by product type: %w", err)
	}

	return &domain.SalesDashboardResponse{
		Summary:       *summary,
		Trend:         trend,
		ByProductType: byProductType,
	}, nil
}

// getSummary calculates the aggregated summary for the date range.
func (s *SalesDashboardService) getSummary(ctx context.Context, q SalesDashboardQuery) (*domain.SalesSummary, error) {
	query := s.db.WithContext(ctx).Table("analytics_daily_sales").
		Select(`
			COALESCE(SUM(order_count), 0) as order_count,
			COALESCE(SUM(gmv_cents), 0) as gmv_cents,
			COALESCE(SUM(paid_gmv_cents), 0) as paid_gmv_cents,
			COALESCE(SUM(refund_amount_cents), 0) as refund_amount_cents
		`).
		Where("tenant_id = ? AND stat_date BETWEEN ? AND ?", q.TenantID, q.DateFrom, q.DateTo)

	query = s.applyFilters(query, q)

	var summary domain.SalesSummary
	if err := query.Scan(&summary).Error; err != nil {
		return nil, err
	}

	if summary.GMVCents > 0 {
		summary.RefundRate = float64(summary.RefundAmountCents) / float64(summary.GMVCents)
	}
	if summary.OrderCount > 0 {
		summary.AvgOrderCents = summary.GMVCents / int64(summary.OrderCount)
	}

	return &summary, nil
}

// getTrend returns daily/weekly/monthly trend data.
func (s *SalesDashboardService) getTrend(ctx context.Context, q SalesDashboardQuery) ([]domain.SalesTrendPoint, error) {
	dateExpr := s.getDateTruncExpr(q.Granularity)

	query := s.db.WithContext(ctx).Table("analytics_daily_sales").
		Select(fmt.Sprintf(`
			%s as date,
			SUM(order_count) as order_count,
			SUM(gmv_cents) as gmv_cents
		`, dateExpr)).
		Where("tenant_id = ? AND stat_date BETWEEN ? AND ?", q.TenantID, q.DateFrom, q.DateTo)

	query = s.applyFilters(query, q)

	var trend []domain.SalesTrendPoint
	if err := query.Group(dateExpr).Order("date ASC").Scan(&trend).Error; err != nil {
		return nil, err
	}

	return trend, nil
}

// getByDimension returns data grouped by a specific dimension.
func (s *SalesDashboardService) getByDimension(ctx context.Context, q SalesDashboardQuery, dimension string) ([]domain.SalesByDimension, error) {
	query := s.db.WithContext(ctx).Table("analytics_daily_sales").
		Select(fmt.Sprintf(`
			'%s' as dimension,
			COALESCE(%s, '') as label,
			SUM(order_count) as order_count,
			SUM(gmv_cents) as gmv_cents
		`, dimension, dimension)).
		Where("tenant_id = ? AND stat_date BETWEEN ? AND ?", q.TenantID, q.DateFrom, q.DateTo).
		Where("%s IS NOT NULL AND %s != ''", dimension, dimension)

	query = s.applyFilters(query, q)

	var results []domain.SalesByDimension
	if err := query.Group(dimension).Order("gmv_cents DESC").Scan(&results).Error; err != nil {
		return nil, err
	}

	return results, nil
}

// GetHotProducts returns hot/cold product rankings.
func (s *SalesDashboardService) GetHotProducts(ctx context.Context, tenantID int64, days, limit int) ([]domain.HotProduct, error) {
	if days <= 0 {
		days = 30
	}
	if limit <= 0 {
		limit = 10
	}

	dateFrom := time.Now().AddDate(0, 0, -days)

	var products []domain.HotProduct
	err := s.db.WithContext(ctx).Table("analytics_daily_sales").
		Select(`
			COALESCE(supplier_id, 0) as product_id,
			product_type as product_name,
			product_type,
			SUM(order_count) as order_count,
			SUM(gmv_cents) as gmv_cents,
			0.0 as convert_rate,
			CASE WHEN SUM(gmv_cents) > 0
				THEN CAST(SUM(refund_amount_cents) AS FLOAT) / CAST(SUM(gmv_cents) AS FLOAT)
				ELSE 0 END as refund_rate,
			CAST(SUM(order_count) AS FLOAT) * 0.6 + CAST(SUM(gmv_cents) AS FLOAT) / 1000000.0 * 0.4 as score
		`).
		Where("tenant_id = ? AND stat_date >= ?", tenantID, dateFrom).
		Group("product_type, supplier_id").
		Order("score DESC").
		Limit(limit).
		Scan(&products).Error
	if err != nil {
		return nil, err
	}

	return products, nil
}

// applyFilters applies optional filters to the query.
func (s *SalesDashboardService) applyFilters(query *gorm.DB, q SalesDashboardQuery) *gorm.DB {
	if q.ProductType != "" {
		query = query.Where("product_type = ?", q.ProductType)
	}
	if q.DestinationID != nil {
		query = query.Where("destination_id = ?", *q.DestinationID)
	}
	if q.SupplierID != nil {
		query = query.Where("supplier_id = ?", *q.SupplierID)
	}
	return query
}

// getDateTruncExpr returns the SQL expression for date truncation.
func (s *SalesDashboardService) getDateTruncExpr(granularity string) string {
	switch granularity {
	case "week":
		return "TO_CHAR(DATE_TRUNC('week', stat_date), 'YYYY-MM-DD')"
	case "month":
		return "TO_CHAR(DATE_TRUNC('month', stat_date), 'YYYY-MM-DD')"
	case "quarter":
		return "TO_CHAR(DATE_TRUNC('quarter', stat_date), 'YYYY-MM-DD')"
	default: // day
		return "TO_CHAR(stat_date, 'YYYY-MM-DD')"
	}
}
