// Package domain defines finance report types used by the Marketing service and repository layers.
package domain

import "time"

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
	DailyRevenue []DailyRevenue  `json:"daily_revenue"`
	MonthlyTrend []MonthlyTrend  `json:"monthly_trend"`
	DiscountCost int64           `json:"discount_cost_cents"`
	Commission   []CommissionRow `json:"commission"`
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
	Month     string  `json:"month"`
	Revenue   int64   `json:"revenue_cents"`
	YoYGrowth float64 `json:"yoy_growth"`
	MoMGrowth float64 `json:"mom_growth"`
}

// CommissionRow represents commission data.
type CommissionRow struct {
	Dimension       string `json:"dimension"`
	Label           string `json:"label"`
	CommissionCents int64  `json:"commission_cents"`
}

// GrossProfitData represents gross profit analysis data.
type GrossProfitData struct {
	Dimension    string  `json:"dimension"`
	Label        string  `json:"label"`
	RevenueCents int64   `json:"revenue_cents"`
	CostCents    int64   `json:"cost_cents"`
	ProfitCents  int64   `json:"profit_cents"`
	ProfitMargin float64 `json:"profit_margin"`
}

// RefundAnalysisData represents refund analysis data.
type RefundAnalysisData struct {
	TotalRefundRate  float64          `json:"total_refund_rate"`
	TotalRefundCents int64            `json:"total_refund_cents"`
	RefundReasons    []DimensionCount `json:"refund_reasons"`
	RefundLeadTime   []DimensionCount `json:"refund_lead_time"`
}

// SupplierPerformance represents a supplier's performance metrics.
type SupplierPerformance struct {
	SupplierID   int64   `json:"supplier_id"`
	SupplierName string  `json:"supplier_name"`
	OrderCount   int     `json:"order_count"`
	GMVCents     int64   `json:"gmv_cents"`
	Rating       float64 `json:"rating"`
	RefundRate   float64 `json:"refund_rate"`
	FulfillRate  float64 `json:"fulfill_rate"`
	SettleCents  int64   `json:"settle_cents"`
}
