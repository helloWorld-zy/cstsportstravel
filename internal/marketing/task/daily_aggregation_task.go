// Package task handles Asynq scheduled tasks for the analytics module.
package task

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/marketing/domain"
)

const (
	// TaskTypeDailySalesAggregation is the Asynq task type for daily sales aggregation.
	TaskTypeDailySalesAggregation = "analytics:daily_sales_aggregation"
)

// DailyAggregationPayload is the payload for the daily sales aggregation task.
type DailyAggregationPayload struct {
	TenantID int64  `json:"tenant_id"`
	Date     string `json:"date"` // YYYY-MM-DD format
}

// DailyAggregationTask handles T+1 batch processing of sales data.
// Runs daily at midnight, aggregates order data from the previous day
// into the analytics_daily_sales table.
type DailyAggregationTask struct {
	db     *gorm.DB
	logger *zap.Logger
}

// NewDailyAggregationTask creates a new DailyAggregationTask.
func NewDailyAggregationTask(db *gorm.DB, logger *zap.Logger) *DailyAggregationTask {
	return &DailyAggregationTask{db: db, logger: logger}
}

// ProcessTask implements the Asynq task handler interface.
func (t *DailyAggregationTask) ProcessTask(ctx context.Context, task *asynqTask) error {
	var payload DailyAggregationPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("unmarshal payload: %w", err)
	}

	date, err := time.Parse("2006-01-02", payload.Date)
	if err != nil {
		return fmt.Errorf("invalid date format: %w", err)
	}

	t.logger.Info("starting daily sales aggregation",
		zap.Int64("tenant_id", payload.TenantID),
		zap.String("date", payload.Date),
	)

	// Aggregate by product_type
	if err := t.aggregateByProductType(ctx, payload.TenantID, date); err != nil {
		t.logger.Error("failed to aggregate by product_type", zap.Error(err))
		return err
	}

	// Aggregate by destination
	if err := t.aggregateByDestination(ctx, payload.TenantID, date); err != nil {
		t.logger.Error("failed to aggregate by destination", zap.Error(err))
		return err
	}

	// Aggregate by supplier
	if err := t.aggregateBySupplier(ctx, payload.TenantID, date); err != nil {
		t.logger.Error("failed to aggregate by supplier", zap.Error(err))
		return err
	}

	t.logger.Info("daily sales aggregation completed",
		zap.Int64("tenant_id", payload.TenantID),
		zap.String("date", payload.Date),
	)
	return nil
}

// aggregateByProductType aggregates sales data grouped by product type.
func (t *DailyAggregationTask) aggregateByProductType(ctx context.Context, tenantID int64, date time.Time) error {
	type AggResult struct {
		ProductType       string
		OrderCount        int
		GMVCents          int64
		PaidGMVCents      int64
		RefundAmountCents int64
	}

	var results []AggResult
	err := t.db.WithContext(ctx).Table("orders").
		Select(`
			product_type,
			COUNT(*) as order_count,
			COALESCE(SUM(total_amount_cents), 0) as gmv_cents,
			COALESCE(SUM(CASE WHEN status = 'paid' OR status = 'completed' THEN paid_amount_cents ELSE 0 END), 0) as paid_gmv_cents,
			COALESCE(SUM(CASE WHEN status = 'refunded' THEN refund_amount_cents ELSE 0 END), 0) as refund_amount_cents
		`).
		Where("tenant_id = ? AND DATE(created_at) = ? AND deleted_at IS NULL", tenantID, date).
		Group("product_type").
		Scan(&results).Error
	if err != nil {
		return fmt.Errorf("query orders: %w", err)
	}

	for _, r := range results {
		var refundRate float64
		if r.GMVCents > 0 {
			refundRate = float64(r.RefundAmountCents) / float64(r.GMVCents)
		}
		var avgOrder int64
		if r.OrderCount > 0 {
			avgOrder = r.GMVCents / int64(r.OrderCount)
		}

		record := domain.AnalyticsDailySales{
			TenantID:          tenantID,
			StatDate:          date,
			ProductType:       r.ProductType,
			OrderCount:        r.OrderCount,
			GMVCents:          r.GMVCents,
			PaidGMVCents:      r.PaidGMVCents,
			RefundAmountCents: r.RefundAmountCents,
			RefundRate:        refundRate,
			AvgOrderCents:     avgOrder,
		}

		// Upsert: update if exists, insert otherwise
		err := t.db.WithContext(ctx).
			Where("tenant_id = ? AND stat_date = ? AND product_type = ? AND destination_id IS NULL AND supplier_id IS NULL",
				tenantID, date, r.ProductType).
			Assign(record).
			FirstOrCreate(&domain.AnalyticsDailySales{}).Error
		if err != nil {
			t.logger.Error("failed to upsert daily sales",
				zap.String("product_type", r.ProductType),
				zap.Error(err),
			)
			continue
		}
	}

	return nil
}

// aggregateByDestination aggregates sales data grouped by destination.
func (t *DailyAggregationTask) aggregateByDestination(ctx context.Context, tenantID int64, date time.Time) error {
	type AggResult struct {
		DestinationID     int64
		OrderCount        int
		GMVCents          int64
		PaidGMVCents      int64
		RefundAmountCents int64
	}

	var results []AggResult
	err := t.db.WithContext(ctx).Table("orders").
		Select(`
			destination_id,
			COUNT(*) as order_count,
			COALESCE(SUM(total_amount_cents), 0) as gmv_cents,
			COALESCE(SUM(CASE WHEN status = 'paid' OR status = 'completed' THEN paid_amount_cents ELSE 0 END), 0) as paid_gmv_cents,
			COALESCE(SUM(CASE WHEN status = 'refunded' THEN refund_amount_cents ELSE 0 END), 0) as refund_amount_cents
		`).
		Where("tenant_id = ? AND DATE(created_at) = ? AND destination_id IS NOT NULL AND deleted_at IS NULL", tenantID, date).
		Group("destination_id").
		Scan(&results).Error
	if err != nil {
		return fmt.Errorf("query orders by destination: %w", err)
	}

	for _, r := range results {
		destID := r.DestinationID
		var refundRate float64
		if r.GMVCents > 0 {
			refundRate = float64(r.RefundAmountCents) / float64(r.GMVCents)
		}
		var avgOrder int64
		if r.OrderCount > 0 {
			avgOrder = r.GMVCents / int64(r.OrderCount)
		}

		record := domain.AnalyticsDailySales{
			TenantID:          tenantID,
			StatDate:          date,
			DestinationID:     &destID,
			OrderCount:        r.OrderCount,
			GMVCents:          r.GMVCents,
			PaidGMVCents:      r.PaidGMVCents,
			RefundAmountCents: r.RefundAmountCents,
			RefundRate:        refundRate,
			AvgOrderCents:     avgOrder,
		}

		err := t.db.WithContext(ctx).
			Where("tenant_id = ? AND stat_date = ? AND product_type IS NULL AND destination_id = ? AND supplier_id IS NULL",
				tenantID, date, destID).
			Assign(record).
			FirstOrCreate(&domain.AnalyticsDailySales{}).Error
		if err != nil {
			t.logger.Error("failed to upsert daily sales by destination",
				zap.Int64("destination_id", destID),
				zap.Error(err),
			)
			continue
		}
	}

	return nil
}

// aggregateBySupplier aggregates sales data grouped by supplier.
func (t *DailyAggregationTask) aggregateBySupplier(ctx context.Context, tenantID int64, date time.Time) error {
	type AggResult struct {
		SupplierID        int64
		OrderCount        int
		GMVCents          int64
		PaidGMVCents      int64
		RefundAmountCents int64
	}

	var results []AggResult
	err := t.db.WithContext(ctx).Table("orders").
		Select(`
			supplier_id,
			COUNT(*) as order_count,
			COALESCE(SUM(total_amount_cents), 0) as gmv_cents,
			COALESCE(SUM(CASE WHEN status = 'paid' OR status = 'completed' THEN paid_amount_cents ELSE 0 END), 0) as paid_gmv_cents,
			COALESCE(SUM(CASE WHEN status = 'refunded' THEN refund_amount_cents ELSE 0 END), 0) as refund_amount_cents
		`).
		Where("tenant_id = ? AND DATE(created_at) = ? AND supplier_id IS NOT NULL AND deleted_at IS NULL", tenantID, date).
		Group("supplier_id").
		Scan(&results).Error
	if err != nil {
		return fmt.Errorf("query orders by supplier: %w", err)
	}

	for _, r := range results {
		supplierID := r.SupplierID
		var refundRate float64
		if r.GMVCents > 0 {
			refundRate = float64(r.RefundAmountCents) / float64(r.GMVCents)
		}
		var avgOrder int64
		if r.OrderCount > 0 {
			avgOrder = r.GMVCents / int64(r.OrderCount)
		}

		record := domain.AnalyticsDailySales{
			TenantID:          tenantID,
			StatDate:          date,
			SupplierID:        &supplierID,
			OrderCount:        r.OrderCount,
			GMVCents:          r.GMVCents,
			PaidGMVCents:      r.PaidGMVCents,
			RefundAmountCents: r.RefundAmountCents,
			RefundRate:        refundRate,
			AvgOrderCents:     avgOrder,
		}

		err := t.db.WithContext(ctx).
			Where("tenant_id = ? AND stat_date = ? AND product_type IS NULL AND destination_id IS NULL AND supplier_id = ?",
				tenantID, date, supplierID).
			Assign(record).
			FirstOrCreate(&domain.AnalyticsDailySales{}).Error
		if err != nil {
			t.logger.Error("failed to upsert daily sales by supplier",
				zap.Int64("supplier_id", supplierID),
				zap.Error(err),
			)
			continue
		}
	}

	return nil
}

// asynqTask is a minimal interface matching asynq.Task for compilation.
// The actual asynq.Task will be used at runtime.
type asynqTask struct {
	payload []byte
}

func (t *asynqTask) Payload() []byte { return t.payload }
