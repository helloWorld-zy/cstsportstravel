// Package domain defines GORM models for the Marketing domain.
package domain

import "time"

// AnalyticsDailySales represents the daily sales aggregate table.
// Data is populated by T+1 batch processing (Asynq task running at midnight),
// aggregating order data from the previous day.
type AnalyticsDailySales struct {
	ID                int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	TenantID          int64     `json:"tenant_id" gorm:"not null;index:idx_daily_sales_tenant_date,priority:1"`
	StatDate          time.Time `json:"stat_date" gorm:"type:date;not null;index:idx_daily_sales_tenant_date,priority:2"`
	ProductType       string    `json:"product_type" gorm:"type:varchar(20);index:idx_daily_sales_tenant_date,priority:3"`
	DestinationID     *int64    `json:"destination_id" gorm:"index:idx_daily_sales_dest"`
	SupplierID        *int64    `json:"supplier_id" gorm:"index:idx_daily_sales_supplier"`
	OrderCount        int       `json:"order_count" gorm:"not null;default:0"`
	GMVCents          int64     `json:"gmv_cents" gorm:"not null;default:0"`
	PaidGMVCents      int64     `json:"paid_gmv_cents" gorm:"not null;default:0"`
	RefundAmountCents int64     `json:"refund_amount_cents" gorm:"not null;default:0"`
	RefundRate        float64   `json:"refund_rate" gorm:"type:decimal(5,4)"`
	AvgOrderCents     int64     `json:"avg_order_cents" gorm:"not null;default:0"`
	CreatedAt         time.Time `json:"created_at" gorm:"autoCreateTime"`
}

// TableName returns the table name for GORM.
func (AnalyticsDailySales) TableName() string {
	return "analytics_daily_sales"
}

// SalesSummary holds aggregated sales summary data.
type SalesSummary struct {
	OrderCount        int     `json:"order_count"`
	GMVCents          int64   `json:"gmv_cents"`
	PaidGMVCents      int64   `json:"paid_gmv_cents"`
	RefundAmountCents int64   `json:"refund_amount_cents"`
	RefundRate        float64 `json:"refund_rate"`
	AvgOrderCents     int64   `json:"avg_order_cents"`
}

// SalesTrendPoint represents a single point in the sales trend chart.
type SalesTrendPoint struct {
	Date       string `json:"date"`
	OrderCount int    `json:"order_count"`
	GMVCents   int64  `json:"gmv_cents"`
}

// SalesByDimension represents sales data grouped by a dimension.
type SalesByDimension struct {
	Dimension  string `json:"dimension"`
	Label      string `json:"label"`
	OrderCount int    `json:"order_count"`
	GMVCents   int64  `json:"gmv_cents"`
}

// HotProduct represents a product in the hot/cold product ranking.
type HotProduct struct {
	ProductID    int64   `json:"product_id"`
	ProductName  string  `json:"product_name"`
	ProductType  string  `json:"product_type"`
	OrderCount   int     `json:"order_count"`
	GMVCents     int64   `json:"gmv_cents"`
	ConvertRate  float64 `json:"convert_rate"`
	RefundRate   float64 `json:"refund_rate"`
	Score        float64 `json:"score"`
}

// SalesDashboardResponse is the response for the sales dashboard API.
type SalesDashboardResponse struct {
	Summary      SalesSummary       `json:"summary"`
	Trend        []SalesTrendPoint  `json:"trend"`
	ByProductType []SalesByDimension `json:"by_product_type"`
}
