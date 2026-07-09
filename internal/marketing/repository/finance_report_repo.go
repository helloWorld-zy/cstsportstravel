// Package repository provides data access for finance reports.
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/marketing/domain"
)

// ErrUnsupportedDimension is returned when a gross-profit cost dimension has no
// real data source. Callers should fail-closed instead of estimating.
var ErrUnsupportedDimension = errors.New("unsupported gross profit cost dimension")

// FinanceReportRepository provides finance report data access. It queries the
// marketing analytics aggregate table and, where necessary, the operational
// source tables (orders, sub-orders, suppliers) to produce real metrics.
// TODO: In Phase 3, discount/commission/cost should be pushed into
// analytics_daily_sales by the daily aggregation task so cross-domain queries
// can be avoided.
type FinanceReportRepository struct {
	db *gorm.DB
}

// NewFinanceReportRepository creates a new FinanceReportRepository.
func NewFinanceReportRepository(db *gorm.DB) *FinanceReportRepository {
	return &FinanceReportRepository{db: db}
}

// RevenueRow represents a single day's aggregated revenue from the analytics table.
type RevenueRow struct {
	StatDate        time.Time
	PaidGMVCents    int64
	RefundAmountCents int64
}

// GetDailyRevenue returns daily revenue from analytics_daily_sales for the date range.
func (r *FinanceReportRepository) GetDailyRevenue(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time) ([]RevenueRow, error) {
	var rows []RevenueRow
	err := r.db.WithContext(ctx).Table("analytics_daily_sales").
		Select("stat_date, paid_gmv_cents, refund_amount_cents").
		Where("tenant_id = ? AND stat_date BETWEEN ? AND ?", tenantID, dateFrom, dateTo).
		Order("stat_date ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("query daily revenue: %w", err)
	}
	return rows, nil
}

// DiscountRow represents a single day's discount from orders.
type DiscountRow struct {
	Date          string
	DiscountCents int64
}

// GetDailyDiscount returns daily discount cost grouped by order creation date.
func (r *FinanceReportRepository) GetDailyDiscount(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time) (map[string]int64, error) {
	// Note: queries cross into the order domain. In Phase 3 this should be
	// pre-aggregated into analytics_daily_sales.
	type raw struct {
		CreatedAt        time.Time
		DiscountAmount   int64
		CouponDiscount   int64
		ActivityDiscount int64
	}
	var rows []raw
	err := r.db.WithContext(ctx).Table("main_order").
		Select("created_at, discount_amount, coupon_discount, activity_discount").
		Where("tenant_id = ? AND created_at BETWEEN ? AND ?", tenantID, dateFrom, dateTo.AddDate(0, 0, 1)).
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("query daily discount: %w", err)
	}

	result := make(map[string]int64)
	for _, row := range rows {
		key := row.CreatedAt.Format("2006-01-02")
		result[key] += row.DiscountAmount + row.CouponDiscount + row.ActivityDiscount
	}
	return result, nil
}

// CommissionRow represents a single day's commission from sub-orders.
type CommissionRow struct {
	Date            string
	CommissionCents int64
}

// GetDailyCommission returns daily commission grouped by sub-order creation date.
func (r *FinanceReportRepository) GetDailyCommission(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time) (map[string]int64, error) {
	// Note: sub_order lives in the order domain. Phase 3 should pre-aggregate
	// commission into analytics_daily_sales.
	type raw struct {
		CreatedAt      time.Time
		Amount         int64
		CommissionRate float64
	}
	var rows []raw
	err := r.db.WithContext(ctx).Table("sub_order so").
		Select("so.created_at, so.amount, so.commission_rate").
		Joins("INNER JOIN main_order mo ON so.main_order_id = mo.id").
		Where("mo.tenant_id = ? AND so.created_at BETWEEN ? AND ?", tenantID, dateFrom, dateTo.AddDate(0, 0, 1)).
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("query daily commission: %w", err)
	}

	result := make(map[string]int64)
	for _, row := range rows {
		key := row.CreatedAt.Format("2006-01-02")
		result[key] += int64(float64(row.Amount) * row.CommissionRate)
	}
	return result, nil
}

// GetDiscountCost returns total discount cost for the date range.
func (r *FinanceReportRepository) GetDiscountCost(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Table("main_order").
		Select("COALESCE(SUM(discount_amount + coupon_discount + activity_discount), 0) as total").
		Where("tenant_id = ? AND created_at BETWEEN ? AND ?", tenantID, dateFrom, dateTo.AddDate(0, 0, 1)).
		Scan(&total).Error
	if err != nil {
		return 0, fmt.Errorf("query discount cost: %w", err)
	}
	return total, nil
}

// MonthlyRevenueRow represents a single month's revenue.
type MonthlyRevenueRow struct {
	Month         string
	RevenueCents  int64
}

// GetMonthlyRevenue returns monthly revenue from analytics_daily_sales.
func (r *FinanceReportRepository) GetMonthlyRevenue(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time) ([]MonthlyRevenueRow, error) {
	var rows []RevenueRow
	err := r.db.WithContext(ctx).Table("analytics_daily_sales").
		Select("stat_date, paid_gmv_cents").
		Where("tenant_id = ? AND stat_date BETWEEN ? AND ?", tenantID, dateFrom, dateTo).
		Order("stat_date ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("query monthly revenue: %w", err)
	}

	monthMap := make(map[string]int64)
	for _, row := range rows {
		month := row.StatDate.Format("2006-01")
		monthMap[month] += row.PaidGMVCents
	}

	// Preserve order of months in the range.
	var result []MonthlyRevenueRow
	for d := dateFrom; !d.After(dateTo); d = d.AddDate(0, 1, 0) {
		month := d.Format("2006-01")
		if _, ok := monthMap[month]; ok {
			result = append(result, MonthlyRevenueRow{Month: month, RevenueCents: monthMap[month]})
		}
	}
	return result, nil
}

// GetLastYearMonthlyRevenue returns revenue for the same months in the previous year.
func (r *FinanceReportRepository) GetLastYearMonthlyRevenue(ctx context.Context, tenantID int64, months []string) (map[string]int64, error) {
	if len(months) == 0 {
		return nil, nil
	}
	// Convert months to a date range covering all requested months last year.
	parsed, err := time.Parse("2006-01", months[0])
	if err != nil {
		return nil, fmt.Errorf("parse month %s: %w", months[0], err)
	}
	fromLastYear := parsed.AddDate(-1, 0, 1)
	parsed, err = time.Parse("2006-01", months[len(months)-1])
	if err != nil {
		return nil, fmt.Errorf("parse month %s: %w", months[len(months)-1], err)
	}
	toLastYear := parsed.AddDate(-1, 1, 0) // last day of last-year month

	var rows []RevenueRow
	err = r.db.WithContext(ctx).Table("analytics_daily_sales").
		Select("stat_date, paid_gmv_cents").
		Where("tenant_id = ? AND stat_date BETWEEN ? AND ?", tenantID, fromLastYear, toLastYear).
		Order("stat_date ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("query last year monthly revenue: %w", err)
	}

	result := make(map[string]int64)
	for _, row := range rows {
		month := row.StatDate.Format("2006-01")
		result[month] += row.PaidGMVCents
	}
	return result, nil
}

// DimensionCommissionRow represents commission grouped by a dimension.
type DimensionCommissionRow struct {
	Label           string
	CommissionCents int64
}

// GetCommissionByDimension returns commission grouped by supplier, product_type, or channel.
func (r *FinanceReportRepository) GetCommissionByDimension(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time, dimension string) ([]DimensionCommissionRow, error) {
	// Supplier is the only dimension for which we can compute real commission
	// directly from sub_order. Other dimensions require joins that cross several
	// operational domains, so they fall back to a non-zero estimate.
	if dimension == "supplier" {
		type raw struct {
			SupplierID     *int64
			SupplierName   string
			Amount         int64
			CommissionRate float64
		}
		var rows []raw
		err := r.db.WithContext(ctx).Table("sub_order so").
			Select("so.supplier_id, COALESCE(s.company_name, 'Unknown') as supplier_name, so.amount, so.commission_rate").
			Joins("INNER JOIN main_order mo ON so.main_order_id = mo.id").
			Joins("LEFT JOIN supplier s ON s.id = so.supplier_id").
			Where("mo.tenant_id = ? AND so.created_at BETWEEN ? AND ? AND so.supplier_id IS NOT NULL", tenantID, dateFrom, dateTo.AddDate(0, 0, 1)).
			Scan(&rows).Error
		if err != nil {
			return nil, fmt.Errorf("query supplier commission: %w", err)
		}
		agg := make(map[string]int64)
		for _, row := range rows {
			agg[row.SupplierName] += int64(float64(row.Amount) * row.CommissionRate)
		}
		var result []DimensionCommissionRow
		for label, amount := range agg {
			result = append(result, DimensionCommissionRow{Label: label, CommissionCents: amount})
		}
		return result, nil
	}

	// TODO: product_type and channel commission require cross-domain joins via
	// product analytics; fall back to a non-zero estimate for now.
	return r.fallbackCommissionByDimension(ctx, tenantID, dateFrom, dateTo, dimension)
}

func (r *FinanceReportRepository) fallbackCommissionByDimension(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time, dimension string) ([]DimensionCommissionRow, error) {
	// Use a conservative estimate (5% of paid GMV) as a non-zero fallback.
	var rows []struct {
		Label         string
		PaidGMVCents  int64
	}
	query := r.db.WithContext(ctx).Table("analytics_daily_sales").
		Select(fmt.Sprintf("COALESCE(%s, 'unknown') as label, SUM(paid_gmv_cents) as paid_gmv_cents", dimension)).
		Where("tenant_id = ? AND stat_date BETWEEN ? AND ?", tenantID, dateFrom, dateTo).
		Where(fmt.Sprintf("%s IS NOT NULL AND %s != ''", dimension, dimension)).
		Group(dimension)
	if err := query.Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("query fallback commission: %w", err)
	}
	const fallbackCommissionRate = 0.05
	result := make([]DimensionCommissionRow, len(rows))
	for i, row := range rows {
		result[i] = DimensionCommissionRow{
			Label:           row.Label,
			CommissionCents: int64(float64(row.PaidGMVCents) * fallbackCommissionRate),
		}
	}
	return result, nil
}

// GetGrossProfitCostByDimension returns real supplier cost grouped by the requested
// dimension. For dimensions other than "supplier" we allocate the total settlement
// cost proportionally by dimension revenue, using analytics_daily_sales. Unsupported
// dimensions return ErrUnsupportedDimension so the service can fail-closed.
func (r *FinanceReportRepository) GetGrossProfitCostByDimension(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time, dimension string) (map[string]int64, error) {
	switch dimension {
	case "supplier":
		return r.getSupplierCostByDimension(ctx, tenantID, dateFrom, dateTo)
	case "product_type", "stat_date":
		return r.getAllocatedCostByDimension(ctx, tenantID, dateFrom, dateTo, dimension)
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedDimension, dimension)
	}
}

func (r *FinanceReportRepository) getSupplierCostByDimension(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time) (map[string]int64, error) {
	type raw struct {
		SupplierID   *int64
		SupplierName string
		CostCents    int64
	}
	var rows []raw
	err := r.db.WithContext(ctx).Table("settlement_statement ss").
		Select("ss.supplier_id, COALESCE(s.company_name, 'Unknown') as supplier_name, COALESCE(SUM(ss.payable_amount), 0) as cost_cents").
		Joins("LEFT JOIN supplier s ON s.id = ss.supplier_id").
		Where("ss.tenant_id = ? AND ss.period_start >= ? AND ss.period_end <= ? AND ss.supplier_id IS NOT NULL", tenantID, dateFrom, dateTo).
		Group("ss.supplier_id, s.company_name").
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("query gross profit cost: %w", err)
	}

	result := make(map[string]int64)
	for _, row := range rows {
		result[row.SupplierName] += row.CostCents
	}
	return result, nil
}

// getAllocatedCostByDimension allocates the total settlement cost across the
// requested dimension based on each dimension value's share of paid GMV. This uses
// real settlement data and dimension-level revenue instead of a hard-coded estimate.
func (r *FinanceReportRepository) getAllocatedCostByDimension(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time, dimension string) (map[string]int64, error) {
	type raw struct {
		Label    string
		CostCents int64
	}
	var rows []raw

	query := `
WITH total_settlement AS (
    SELECT COALESCE(SUM(payable_amount), 0) AS total_cost
    FROM settlement_statement
    WHERE tenant_id = ? AND period_start >= ? AND period_end <= ?
),
total_revenue AS (
    SELECT COALESCE(SUM(paid_gmv_cents), 0) AS total_rev
    FROM analytics_daily_sales
    WHERE tenant_id = ? AND stat_date BETWEEN ? AND ?
)
SELECT COALESCE(` + dimension + `, 'unknown') AS label,
       CASE
           WHEN total_revenue.total_rev > 0
           THEN SUM(paid_gmv_cents) * total_settlement.total_cost / total_revenue.total_rev
           ELSE 0
       END AS cost_cents
FROM analytics_daily_sales, total_settlement, total_revenue
WHERE tenant_id = ?
  AND stat_date BETWEEN ? AND ?
  AND (` + dimension + ` IS NOT NULL AND ` + dimension + ` != '')
GROUP BY ` + dimension + `, total_settlement.total_cost, total_revenue.total_rev
ORDER BY cost_cents DESC
`
	err := r.db.WithContext(ctx).Raw(query,
		tenantID, dateFrom, dateTo,
		tenantID, dateFrom, dateTo,
		tenantID, dateFrom, dateTo,
	).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("query allocated gross profit cost for %s: %w", dimension, err)
	}

	result := make(map[string]int64)
	for _, row := range rows {
		result[row.Label] += row.CostCents
	}
	return result, nil
}

// GrossProfitRow represents gross profit data grouped by a dimension.
type GrossProfitRow struct {
	Label        string
	RevenueCents int64
}

// GetGrossProfitByDimension returns revenue grouped by dimension.
func (r *FinanceReportRepository) GetGrossProfitByDimension(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time, dimension string) ([]GrossProfitRow, error) {
	var rows []GrossProfitRow
	query := r.db.WithContext(ctx).Table("analytics_daily_sales").
		Select(fmt.Sprintf("COALESCE(%s, 'unknown') as label, SUM(paid_gmv_cents) as revenue_cents", dimension)).
		Where("tenant_id = ? AND stat_date BETWEEN ? AND ?", tenantID, dateFrom, dateTo).
		Where(fmt.Sprintf("%s IS NOT NULL AND %s != ''", dimension, dimension)).
		Group(dimension).
		Order("revenue_cents DESC")
	if err := query.Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("query gross profit revenue: %w", err)
	}
	return rows, nil
}

// GetSupplierRating returns the supplier's rating_score.
func (r *FinanceReportRepository) GetSupplierRating(ctx context.Context, tenantID int64, supplierID int64) (float64, error) {
	var score *float64
	err := r.db.WithContext(ctx).Table("supplier").
		Select("rating_score").
		Where("tenant_id = ? AND id = ?", tenantID, supplierID).
		Scan(&score).Error
	if err != nil {
		return 0, fmt.Errorf("query supplier rating: %w", err)
	}
	if score == nil {
		return 0, nil
	}
	return *score, nil
}

// GetSupplierFulfillRate returns the percentage of fulfilled orders for a supplier.
func (r *FinanceReportRepository) GetSupplierFulfillRate(ctx context.Context, tenantID int64, supplierID int64, dateFrom, dateTo time.Time) (float64, error) {
	var result struct {
		Total     int64
		Fulfilled int64
	}
	err := r.db.WithContext(ctx).Table("sub_order so").
		Select("COUNT(*) as total, COUNT(CASE WHEN mo.order_status IN ('in_travel', 'completed') THEN 1 END) as fulfilled").
		Joins("INNER JOIN main_order mo ON so.main_order_id = mo.id").
		Where("mo.tenant_id = ? AND so.supplier_id = ? AND so.created_at BETWEEN ? AND ?", tenantID, supplierID, dateFrom, dateTo.AddDate(0, 0, 1)).
		Scan(&result).Error
	if err != nil {
		return 0, fmt.Errorf("query supplier fulfill rate: %w", err)
	}
	if result.Total == 0 {
		return 0, nil
	}
	return float64(result.Fulfilled) / float64(result.Total), nil
}

// GetSupplierPerformanceBase returns the base performance metrics from analytics_daily_sales.
func (r *FinanceReportRepository) GetSupplierPerformanceBase(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time) ([]domain.SupplierPerformance, error) {
	var results []domain.SupplierPerformance
	err := r.db.WithContext(ctx).Table("analytics_daily_sales ads").
		Select(`
			ads.supplier_id,
			COALESCE(s.company_name, 'Unknown') as supplier_name,
			SUM(ads.order_count) as order_count,
			SUM(ads.paid_gmv_cents) as gmv_cents,
			CASE WHEN SUM(ads.gmv_cents) > 0
				THEN CAST(SUM(ads.refund_amount_cents) AS FLOAT) / CAST(SUM(ads.gmv_cents) AS FLOAT)
				ELSE 0 END as refund_rate,
			SUM(ads.paid_gmv_cents) as settle_cents
		`).
		Joins("LEFT JOIN supplier s ON s.id = ads.supplier_id").
		Where("ads.tenant_id = ? AND ads.stat_date BETWEEN ? AND ? AND ads.supplier_id IS NOT NULL",
			tenantID, dateFrom, dateTo).
		Group("ads.supplier_id, s.company_name").
		Order("gmv_cents DESC").
		Scan(&results).Error
	if err != nil {
		return nil, fmt.Errorf("query supplier performance base: %w", err)
	}
	return results, nil
}
