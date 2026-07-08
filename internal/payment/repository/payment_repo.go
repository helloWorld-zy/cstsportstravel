// Package repository provides data access for the Payment domain.
package repository

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	sharedmw "github.com/travel-booking/server/internal/shared/middleware"
	paymentmodel "github.com/travel-booking/server/internal/payment/model"
)

// PaymentRepository provides data access for PaymentTransaction and RefundRecord.
type PaymentRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

// NewPaymentRepository creates a new PaymentRepository.
// The optional logger is used for tenant-session diagnostics; if omitted, a no-op logger is used.
func NewPaymentRepository(db *gorm.DB, logger ...*zap.Logger) *PaymentRepository {
	log := zap.NewNop()
	if len(logger) > 0 && logger[0] != nil {
		log = logger[0]
	}
	return &PaymentRepository{db: db, logger: log}
}

// tenantDB returns a GORM DB scoped to the tenant with both RLS context (SET LOCAL)
// and explicit application-level tenant_id filtering. The caller MUST call cleanup.
func (r *PaymentRepository) tenantDB(ctx context.Context, tenantID int64) (*gorm.DB, func() error, error) {
	db, cleanup, err := sharedmw.WithTenantSession(ctx, r.db, tenantID, r.logger)
	if err != nil {
		return nil, nil, fmt.Errorf("tenant session: %w", err)
	}
	return db.Where("tenant_id = ?", tenantID), cleanup, nil
}

// DB exposes the underlying gorm.DB for transactional operations.
func (r *PaymentRepository) DB() *gorm.DB {
	return r.db
}

// SumRefundAmountByOrderID returns the total refund amount for an order across
// the supplied statuses, scoped to a tenant. Used for cumulative refund checks.
func (r *PaymentRepository) SumRefundAmountByOrderID(ctx context.Context, tenantID, orderID int64, statuses []string) (int64, error) {
	var total int64
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return 0, err
	}
	defer cleanup()

	err = db.Model(&paymentmodel.RefundRecord{}).
		Where("order_id = ? AND status IN ?", orderID, statuses).
		Select("COALESCE(SUM(refund_amount), 0)").
		Scan(&total).Error
	return total, err
}

// SumRefundAmountByOrderIDs returns the total refund amount for a set of orders
// within a time period and across the supplied statuses, scoped to a tenant.
func (r *PaymentRepository) SumRefundAmountByOrderIDs(ctx context.Context, tenantID int64, orderIDs []int64, periodStart, periodEnd time.Time, statuses []string) (int64, error) {
	if len(orderIDs) == 0 {
		return 0, nil
	}
	var total int64
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return 0, err
	}
	defer cleanup()

	err = db.Model(&paymentmodel.RefundRecord{}).
		Where("order_id IN ? AND status IN ? AND created_at >= ? AND created_at < ?", orderIDs, statuses, periodStart, periodEnd).
		Select("COALESCE(SUM(refund_amount), 0)").
		Scan(&total).Error
	return total, err
}

// FindRefundsByOrderID returns all refund records for an order, newest first, scoped to a tenant.
func (r *PaymentRepository) FindRefundsByOrderID(ctx context.Context, tenantID, orderID int64) ([]paymentmodel.RefundRecord, error) {
	var records []paymentmodel.RefundRecord
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	err = db.Where("order_id = ?", orderID).Order("created_at DESC").Find(&records).Error
	return records, err
}

// Create creates a new payment transaction.
func (r *PaymentRepository) Create(tx *paymentmodel.PaymentTransaction) error {
	return r.db.Create(tx).Error
}

// FindByID returns a payment transaction by ID, scoped to a tenant.
func (r *PaymentRepository) FindByID(ctx context.Context, tenantID, id int64) (*paymentmodel.PaymentTransaction, error) {
	var tx paymentmodel.PaymentTransaction
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	if err := db.First(&tx, id).Error; err != nil {
		return nil, err
	}
	return &tx, nil
}

// FindByOrderID returns the latest payment transaction for an order and channel, scoped to a tenant.
func (r *PaymentRepository) FindByOrderID(ctx context.Context, tenantID, orderID int64, channel string) (*paymentmodel.PaymentTransaction, error) {
	var tx paymentmodel.PaymentTransaction
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	query := db.Where("order_id = ?", orderID)
	if channel != "" {
		query = query.Where("channel = ?", channel)
	}
	err = query.Order("created_at DESC").First(&tx).Error
	if err != nil {
		return nil, err
	}
	return &tx, nil
}

// FindByPaymentNo returns a payment transaction by payment number, scoped to a tenant.
func (r *PaymentRepository) FindByPaymentNo(ctx context.Context, tenantID int64, paymentNo string) (*paymentmodel.PaymentTransaction, error) {
	var tx paymentmodel.PaymentTransaction
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	if err := db.Where("payment_no = ?", paymentNo).First(&tx).Error; err != nil {
		return nil, err
	}
	return &tx, nil
}

// UpdateStatus updates the payment transaction status and related fields.
func (r *PaymentRepository) UpdateStatus(ctx context.Context, tenantID, id int64, status string, extra map[string]interface{}) error {
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return err
	}
	defer cleanup()

	updates := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}
	for k, v := range extra {
		updates[k] = v
	}
	result := db.Model(&paymentmodel.PaymentTransaction{}).
		Where("id = ? AND tenant_id = ?", id, tenantID).
		Updates(updates)
	if result.Error != nil {
		return fmt.Errorf("update payment status: %w", result.Error)
	}
	return nil
}

// HasActivePayment checks if an order has an active (created/paying) payment, scoped to a tenant.
func (r *PaymentRepository) HasActivePayment(ctx context.Context, tenantID, orderID int64) (bool, error) {
	var count int64
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return false, err
	}
	defer cleanup()

	err = db.Model(&paymentmodel.PaymentTransaction{}).
		Where("order_id = ? AND status IN ?", orderID, []string{
			paymentmodel.PaymentTxnStatusCreated,
			paymentmodel.PaymentTxnStatusPaying,
		}).
		Count(&count).Error
	return count > 0, err
}

// HasActiveRefund checks if an order has a pending refund record, scoped to a tenant.
func (r *PaymentRepository) HasActiveRefund(ctx context.Context, tenantID, orderID int64) (bool, error) {
	var count int64
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return false, err
	}
	defer cleanup()

	err = db.Model(&paymentmodel.RefundRecord{}).
		Where("order_id = ? AND status = ?", orderID, paymentmodel.RefundStatusPending).
		Count(&count).Error
	return count > 0, err
}

// CreateRefundRecord creates a new refund record.
func (r *PaymentRepository) CreateRefundRecord(record *paymentmodel.RefundRecord) error {
	return r.db.Create(record).Error
}

// FindRefundByID returns a refund record by ID, scoped to a tenant.
func (r *PaymentRepository) FindRefundByID(ctx context.Context, tenantID, id int64) (*paymentmodel.RefundRecord, error) {
	var record paymentmodel.RefundRecord
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	if err := db.First(&record, id).Error; err != nil {
		return nil, err
	}
	return &record, nil
}

// FindRefundByOrderID returns the latest refund record for an order, scoped to a tenant.
func (r *PaymentRepository) FindRefundByOrderID(ctx context.Context, tenantID, orderID int64) (*paymentmodel.RefundRecord, error) {
	var record paymentmodel.RefundRecord
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	err = db.Where("order_id = ?", orderID).
		Order("created_at DESC").
		First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// UpdateRefundStatus updates the refund record status and related fields.
func (r *PaymentRepository) UpdateRefundStatus(id int64, status string, extra map[string]interface{}) error {
	updates := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}
	for k, v := range extra {
		updates[k] = v
	}

	result := r.db.Model(&paymentmodel.RefundRecord{}).
		Where("id = ?", id).
		Updates(updates)
	if result.Error != nil {
		return fmt.Errorf("update refund status: %w", result.Error)
	}
	return nil
}

// FindPaidPaymentsByDate returns successful payments for a tenant on a given date,
// optionally filtered by channel. Used by the reconciliation service to load local records.
func (r *PaymentRepository) FindPaidPaymentsByDate(ctx context.Context, tenantID int64, date string, channel string) ([]paymentmodel.PaymentTransaction, error) {
	var records []paymentmodel.PaymentTransaction
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	start := date + " 00:00:00"
	end := date + " 23:59:59"

	query := db.Where("status = ? AND paid_at >= ? AND paid_at <= ?", paymentmodel.PaymentTxnStatusPaid, start, end)
	if channel != "" {
		query = query.Where("channel = ?", channel)
	}
	err = query.Find(&records).Error
	return records, err
}

// SaveReconciliationRecord persists a reconciliation summary.
func (r *PaymentRepository) SaveReconciliationRecord(ctx context.Context, tenantID int64, record *paymentmodel.ReconciliationRecord) error {
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return err
	}
	defer cleanup()

	record.TenantID = tenantID
	record.CreatedAt = time.Now()
	record.UpdatedAt = record.CreatedAt
	return db.Create(record).Error
}

// SaveReconciliationDifferences persists a batch of reconciliation differences.
func (r *PaymentRepository) SaveReconciliationDifferences(ctx context.Context, tenantID int64, recordID int64, diffs []paymentmodel.ReconciliationDifference) error {
	if len(diffs) == 0 {
		return nil
	}
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return err
	}
	defer cleanup()

	now := time.Now()
	for i := range diffs {
		diffs[i].TenantID = tenantID
		diffs[i].RecordID = recordID
		diffs[i].CreatedAt = now
		diffs[i].UpdatedAt = now
	}
	return db.CreateInBatches(diffs, 100).Error
}
