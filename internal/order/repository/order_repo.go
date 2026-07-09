// Package repository provides data access for the Order domain.
package repository

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	ordermodel "github.com/travel-booking/server/internal/order/model"
	sharedmw "github.com/travel-booking/server/internal/shared/middleware"
)

// OrderFilter holds optional filter criteria for order listing.
type OrderFilter struct {
	UserID  int64
	Status  string // "all" or specific status
	Page    int
	PerPage int
}

// OrderRepository provides data access for MainOrder and related entities.
type OrderRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

// NewOrderRepository creates a new OrderRepository.
// The optional logger is used for tenant-session diagnostics; if omitted, a no-op logger is used.
func NewOrderRepository(db *gorm.DB, logger ...*zap.Logger) *OrderRepository {
	log := zap.NewNop()
	if len(logger) > 0 && logger[0] != nil {
		log = logger[0]
	}
	return &OrderRepository{db: db, logger: log}
}

// tenantDB returns a GORM DB scoped to the tenant with both RLS context (SET LOCAL)
// and explicit application-level tenant_id filtering. The caller MUST call cleanup.
func (r *OrderRepository) tenantDB(ctx context.Context, tenantID int64) (*gorm.DB, func() error, error) {
	db, cleanup, err := sharedmw.WithTenantSession(ctx, r.db, tenantID, r.logger)
	if err != nil {
		return nil, nil, fmt.Errorf("tenant session: %w", err)
	}
	return db.Where("tenant_id = ?", tenantID), cleanup, nil
}

// Create creates a new order with travellers and initial status log in a transaction.
func (r *OrderRepository) Create(order *ordermodel.MainOrder, travellers []ordermodel.OrderTraveller, statusLog *ordermodel.OrderStatusLog) error {
	return r.CreateWithSubOrders(order, travellers, statusLog, nil)
}

// CreateWithTx creates a new order with travellers and initial status log using the
// provided transaction. This lets callers include additional writes (e.g. audit logs)
// in the same transaction.
func (r *OrderRepository) CreateWithTx(tx *gorm.DB, order *ordermodel.MainOrder, travellers []ordermodel.OrderTraveller, statusLog *ordermodel.OrderStatusLog) error {
	return r.createInTx(tx, order, travellers, statusLog, nil)
}

// CreateWithSubOrders creates a new order with travellers, status log and sub-orders in a transaction.
// R038/R039: the transaction is scoped to order.TenantID via SET LOCAL app.current_tenant so
// RLS policies see the correct tenant for every INSERT (required for cruise orders that set
// cruise_sailing_id without a surrounding HTTP request tenant context).
func (r *OrderRepository) CreateWithSubOrders(order *ordermodel.MainOrder, travellers []ordermodel.OrderTraveller, statusLog *ordermodel.OrderStatusLog, subOrders []ordermodel.SubOrder) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return r.createInTx(tx, order, travellers, statusLog, subOrders)
	})
}

func (r *OrderRepository) createInTx(tx *gorm.DB, order *ordermodel.MainOrder, travellers []ordermodel.OrderTraveller, statusLog *ordermodel.OrderStatusLog, subOrders []ordermodel.SubOrder) error {
	// N002-style tenant session: must be set before any INSERT so PostgreSQL RLS
	// policies enforce the right tenant. SQLite tests bypass this safely.
	if err := sharedmw.SetTenantOnTx(tx, order.TenantID); err != nil {
		return fmt.Errorf("set tenant on order transaction: %w", err)
	}

	// Create the order
	if err := tx.Create(order).Error; err != nil {
		return fmt.Errorf("create order: %w", err)
	}

	// Create travellers with order_id set
	for i := range travellers {
		travellers[i].OrderID = order.ID
	}
	if len(travellers) > 0 {
		if err := tx.Create(&travellers).Error; err != nil {
			return fmt.Errorf("create travellers: %w", err)
		}
	}

	// Create initial status log
	if statusLog != nil {
		statusLog.OrderID = order.ID
		if err := tx.Create(statusLog).Error; err != nil {
			return fmt.Errorf("create status log: %w", err)
		}
	}

	// Create sub-orders with main_order_id set
	for i := range subOrders {
		subOrders[i].MainOrderID = order.ID
	}
	if len(subOrders) > 0 {
		if err := tx.Create(&subOrders).Error; err != nil {
			return fmt.Errorf("create sub-orders: %w", err)
		}
	}

	return nil
}

// FindByID returns an order with all relations preloaded, scoped to a tenant.
func (r *OrderRepository) FindByID(ctx context.Context, tenantID, id int64) (*ordermodel.MainOrder, error) {
	db, cleanup, err := sharedmw.WithTenantSession(ctx, r.db, tenantID, r.logger)
	if err != nil {
		return nil, fmt.Errorf("tenant session: %w", err)
	}
	defer cleanup()

	var order ordermodel.MainOrder
	err = db.Where("tenant_id = ?", tenantID).
		Preload("Travellers", func(db *gorm.DB) *gorm.DB {
			return db.Order("id ASC")
		}).
		Preload("SubOrders").
		Preload("StatusLogs", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at ASC")
		}).
		First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// FindByUserID returns a paginated order list for a user with optional status filter, scoped to a tenant.
func (r *OrderRepository) FindByUserID(ctx context.Context, tenantID int64, filter OrderFilter) ([]ordermodel.MainOrder, int64, error) {
	db, cleanup, err := sharedmw.WithTenantSession(ctx, r.db, tenantID, r.logger)
	if err != nil {
		return nil, 0, fmt.Errorf("tenant session: %w", err)
	}
	defer cleanup()

	query := db.Model(&ordermodel.MainOrder{}).
		Where("tenant_id = ? AND user_id = ?", tenantID, filter.UserID)

	// Apply status filter
	if filter.Status != "" && filter.Status != "all" {
		// Map visible statuses to internal statuses
		switch filter.Status {
		case "pending_travel":
			query = query.Where("order_status IN ?", []string{
				ordermodel.OrderStatusPaidFull,
				ordermodel.OrderStatusPendingTravel,
			})
		default:
			query = query.Where("order_status = ?", filter.Status)
		}
	}

	// Count total
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count orders: %w", err)
	}

	// Paginate
	page := filter.Page
	if page < 1 {
		page = 1
	}
	perPage := filter.PerPage
	if perPage < 1 {
		perPage = 20
	}
	offset := (page - 1) * perPage

	var orders []ordermodel.MainOrder
	err = query.
		Preload("Travellers").
		Order("created_at DESC").
		Offset(offset).
		Limit(perPage).
		Find(&orders).Error
	if err != nil {
		return nil, 0, fmt.Errorf("find orders: %w", err)
	}

	return orders, total, nil
}

// FindBySupplierID returns a paginated order list for a supplier with optional status and date filters, scoped to a tenant.
// Orders are identified by joining main_order with product on product.supplier_id.
func (r *OrderRepository) FindBySupplierID(ctx context.Context, tenantID, supplierID int64, status, startDate, endDate string, page, pageSize int) ([]ordermodel.MainOrder, int64, error) {
	db, cleanup, err := sharedmw.WithTenantSession(ctx, r.db, tenantID, r.logger)
	if err != nil {
		return nil, 0, fmt.Errorf("tenant session: %w", err)
	}
	defer cleanup()

	query := db.Model(&ordermodel.MainOrder{}).
		Joins("JOIN product ON product.id = main_order.product_id").
		Where("main_order.tenant_id = ? AND product.supplier_id = ?", tenantID, supplierID)

	if status != "" && status != "all" {
		switch status {
		case "pending_travel":
			query = query.Where("main_order.order_status IN ?", []string{
				ordermodel.OrderStatusPaidFull,
				ordermodel.OrderStatusPendingTravel,
			})
		default:
			query = query.Where("main_order.order_status = ?", status)
		}
	}
	if startDate != "" {
		query = query.Where("main_order.created_at >= ?", startDate)
	}
	if endDate != "" {
		query = query.Where("main_order.created_at < ?", endDate+" 23:59:59")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count orders: %w", err)
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	var orders []ordermodel.MainOrder
	err = query.
		Preload("Travellers").
		Order("main_order.created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&orders).Error
	if err != nil {
		return nil, 0, fmt.Errorf("find orders: %w", err)
	}

	return orders, total, nil
}

// FindBySupplierIDAndID returns an order detail if it belongs to the supplier, scoped to a tenant.
func (r *OrderRepository) FindBySupplierIDAndID(ctx context.Context, tenantID, supplierID, id int64) (*ordermodel.MainOrder, error) {
	db, cleanup, err := sharedmw.WithTenantSession(ctx, r.db, tenantID, r.logger)
	if err != nil {
		return nil, fmt.Errorf("tenant session: %w", err)
	}
	defer cleanup()

	var order ordermodel.MainOrder
	err = db.Model(&ordermodel.MainOrder{}).
		Joins("JOIN product ON product.id = main_order.product_id").
		Where("main_order.id = ? AND main_order.tenant_id = ? AND product.supplier_id = ?", id, tenantID, supplierID).
		Preload("Travellers", func(db *gorm.DB) *gorm.DB {
			return db.Order("id ASC")
		}).
		Preload("SubOrders").
		Preload("StatusLogs", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at ASC")
		}).
		First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// FindByProductID returns all orders for a given product (e.g., cruise sailing) scoped to a tenant.
func (r *OrderRepository) FindByProductID(ctx context.Context, tenantID, productID int64) ([]ordermodel.MainOrder, error) {
	db, cleanup, err := sharedmw.WithTenantSession(ctx, r.db, tenantID, r.logger)
	if err != nil {
		return nil, fmt.Errorf("tenant session: %w", err)
	}
	defer cleanup()

	var orders []ordermodel.MainOrder
	err = db.Where("tenant_id = ? AND product_id = ?", tenantID, productID).
		Order("created_at DESC").
		Find(&orders).Error
	return orders, err
}

// DB exposes the underlying gorm.DB for transactional operations.
func (r *OrderRepository) DB() *gorm.DB {
	return r.db
}

// ErrInvalidStatusTransition is returned when the requested state-machine
// transition is not allowed.
var ErrInvalidStatusTransition = fmt.Errorf("invalid order status transition")

// UpdateStatus updates the order status and creates a status log entry.
// It enforces the order state machine via CanTransitionTo.
func (r *OrderRepository) UpdateStatus(ctx context.Context, tenantID, orderID int64, fromStatus, toStatus, operatorType string, operatorID *int64, reason string) error {
	if fromStatus == toStatus {
		return nil
	}
	if !ordermodel.CanTransitionTo(fromStatus, toStatus) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidStatusTransition, fromStatus, toStatus)
	}

	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return err
	}
	defer cleanup()
	return db.Transaction(func(tx *gorm.DB) error {
		updates := map[string]interface{}{
			"order_status": toStatus,
			"updated_at":   time.Now(),
		}

		switch toStatus {
		case ordermodel.OrderStatusPaidFull:
			now := time.Now()
			updates["paid_at"] = now
			updates["payment_status"] = ordermodel.PaymentStatusPaid
		case ordermodel.OrderStatusCancelled:
			now := time.Now()
			updates["cancelled_at"] = now
			updates["cancel_reason"] = reason
		case ordermodel.OrderStatusCompleted:
			now := time.Now()
			updates["completed_at"] = now
		}

		result := tx.Model(&ordermodel.MainOrder{}).
			Where("id = ? AND tenant_id = ? AND order_status = ?", orderID, tenantID, fromStatus).
			Updates(updates)
		if result.Error != nil {
			return fmt.Errorf("update order status: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("order not found or status mismatch")
		}

		log := &ordermodel.OrderStatusLog{
			OrderID:      orderID,
			FromStatus:   fromStatus,
			ToStatus:     toStatus,
			OperatorType: operatorType,
			OperatorID:   operatorID,
			Reason:       reason,
		}
		if err := tx.Create(log).Error; err != nil {
			return fmt.Errorf("create status log: %w", err)
		}

		return nil
	})
}

// CreateStatusLog creates a status log entry.
func (r *OrderRepository) CreateStatusLog(log *ordermodel.OrderStatusLog) error {
	return r.db.Create(log).Error
}

// FindPendingPayOrders finds orders that are still pending payment and past their expiry, scoped to a tenant.
func (r *OrderRepository) FindExpiredPendingPayOrders(ctx context.Context, tenantID int64, before time.Time) ([]ordermodel.MainOrder, error) {
	var orders []ordermodel.MainOrder
	db, cleanup, err := sharedmw.WithTenantSession(ctx, r.db, tenantID, r.logger)
	if err != nil {
		return nil, fmt.Errorf("tenant session: %w", err)
	}
	defer cleanup()

	err = db.
		Where("tenant_id = ? AND order_status = ? AND created_at < ?", tenantID, ordermodel.OrderStatusPendingPay, before).
		Find(&orders).Error
	return orders, err
}

// FindByIDBasic returns an order without preloads, scoped to a tenant.
func (r *OrderRepository) FindByIDBasic(ctx context.Context, tenantID, id int64) (*ordermodel.MainOrder, error) {
	db, cleanup, err := sharedmw.WithTenantSession(ctx, r.db, tenantID, r.logger)
	if err != nil {
		return nil, fmt.Errorf("tenant session: %w", err)
	}
	defer cleanup()

	var order ordermodel.MainOrder
	err = db.Where("tenant_id = ?", tenantID).First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// IsCheckInCompleted returns true if the order has marked check-in as completed.
func (r *OrderRepository) IsCheckInCompleted(ctx context.Context, tenantID, orderID int64) (bool, error) {
	db, cleanup, err := sharedmw.WithTenantSession(ctx, r.db, tenantID, r.logger)
	if err != nil {
		return false, fmt.Errorf("tenant session: %w", err)
	}
	defer cleanup()

	var count int64
	err = db.Model(&ordermodel.MainOrder{}).
		Where("id = ? AND tenant_id = ? AND check_in_completed_at IS NOT NULL", orderID, tenantID).
		Count(&count).Error
	return count > 0, err
}

// FindByOrderNo returns an order by its order number, scoped to a tenant.
func (r *OrderRepository) FindByOrderNo(ctx context.Context, tenantID int64, orderNo string) (*ordermodel.MainOrder, error) {
	var order ordermodel.MainOrder
	db, cleanup, err := sharedmw.WithTenantSession(ctx, r.db, tenantID, r.logger)
	if err != nil {
		return nil, fmt.Errorf("tenant session: %w", err)
	}
	defer cleanup()

	if err := db.Where("tenant_id = ? AND order_no = ?", tenantID, orderNo).First(&order).Error; err != nil {
		return nil, err
	}
	return &order, nil
}

// CountByUserAndStatus returns the count of orders for a user with a specific status, scoped to a tenant.
func (r *OrderRepository) CountByUserAndStatus(ctx context.Context, tenantID, userID int64, status string) (int64, error) {
	var count int64
	db, cleanup, err := sharedmw.WithTenantSession(ctx, r.db, tenantID, r.logger)
	if err != nil {
		return 0, fmt.Errorf("tenant session: %w", err)
	}
	defer cleanup()

	err = db.Model(&ordermodel.MainOrder{}).
		Where("tenant_id = ? AND user_id = ? AND order_status = ?", tenantID, userID, status).
		Count(&count).Error
	return count, err
}

// SupplierSettlementAggregate holds aggregated sub-order data for a supplier settlement.
type SupplierSettlementAggregate struct {
	OrderCount int
	OrderTotal int64
	OrderIDs   []int64
}

// AggregateSupplierSettlementData aggregates sub-order data for a supplier in a period.
// Only sub-orders whose main order is in a paid/completed status are included.
func (r *OrderRepository) AggregateSupplierSettlementData(ctx context.Context, tenantID, supplierID int64, periodStart, periodEnd time.Time) (*SupplierSettlementAggregate, error) {
	db, cleanup, err := sharedmw.WithTenantSession(ctx, r.db, tenantID, r.logger)
	if err != nil {
		return nil, fmt.Errorf("tenant session: %w", err)
	}
	defer cleanup()

	paidStatuses := []string{
		ordermodel.OrderStatusPaidFull,
		ordermodel.OrderStatusPendingTravel,
		ordermodel.OrderStatusInTravel,
		ordermodel.OrderStatusCompleted,
	}

	var result SupplierSettlementAggregate
	var orderCount int64
	var orderTotal int64
	err = db.Table("sub_order").
		Joins("JOIN main_order mo ON mo.id = sub_order.main_order_id").
		Where("sub_order.tenant_id = ? AND sub_order.supplier_id = ? AND sub_order.created_at >= ? AND sub_order.created_at < ? AND mo.order_status IN ?",
			tenantID, supplierID, periodStart, periodEnd, paidStatuses).
		Select("COALESCE(COUNT(sub_order.id), 0), COALESCE(SUM(sub_order.amount), 0)").
		Row().Scan(&orderCount, &orderTotal)
	if err != nil {
		return nil, fmt.Errorf("aggregate sub-orders: %w", err)
	}
	result.OrderCount = int(orderCount)
	result.OrderTotal = orderTotal

	var orderIDs []int64
	err = db.Table("sub_order").
		Joins("JOIN main_order mo ON mo.id = sub_order.main_order_id").
		Where("sub_order.tenant_id = ? AND sub_order.supplier_id = ? AND sub_order.created_at >= ? AND sub_order.created_at < ? AND mo.order_status IN ?",
			tenantID, supplierID, periodStart, periodEnd, paidStatuses).
		Select("DISTINCT sub_order.main_order_id").
		Scan(&orderIDs).Error
	if err != nil {
		return nil, fmt.Errorf("collect order ids: %w", err)
	}
	result.OrderIDs = orderIDs

	return &result, nil
}

// UpdateDepositSuccess persists the order state after a successful deposit payment.
// It transitions the order from pending_pay to paid_deposit and records deposit amounts.
func (r *OrderRepository) UpdateDepositSuccess(ctx context.Context, tenantID, orderID int64, depositAmount, balanceAmount int64, balanceDeadline time.Time, depositPaidAt time.Time) error {
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return err
	}
	defer cleanup()

	result := db.Model(&ordermodel.MainOrder{}).
		Where("id = ? AND tenant_id = ? AND order_status = ?", orderID, tenantID, ordermodel.OrderStatusPendingPay).
		Updates(map[string]interface{}{
			"order_status":     ordermodel.OrderStatusPaidDeposit,
			"payment_status":   ordermodel.PaymentStatusPartial,
			"deposit_amount":   depositAmount,
			"balance_amount":   balanceAmount,
			"balance_deadline": balanceDeadline,
			"deposit_paid_at":  depositPaidAt,
			"updated_at":       time.Now(),
		})
	if result.Error != nil {
		return fmt.Errorf("update deposit success: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("order not found or status mismatch")
	}
	return nil
}

// UpdateBalanceSuccess persists the order state after a successful balance payment.
// It transitions the order from pending_balance to paid_full.
func (r *OrderRepository) UpdateBalanceSuccess(ctx context.Context, tenantID, orderID int64, balancePaidAt time.Time) error {
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return err
	}
	defer cleanup()

	result := db.Model(&ordermodel.MainOrder{}).
		Where("id = ? AND tenant_id = ? AND order_status = ?", orderID, tenantID, ordermodel.OrderStatusPendingBalance).
		Updates(map[string]interface{}{
			"order_status":    ordermodel.OrderStatusPaidFull,
			"payment_status":  ordermodel.PaymentStatusPaid,
			"balance_paid_at": balancePaidAt,
			"paid_at":         balancePaidAt,
			"updated_at":      time.Now(),
		})
	if result.Error != nil {
		return fmt.Errorf("update balance success: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("order not found or status mismatch")
	}
	return nil
}

// UpdateOverdueCancel persists the order cancellation due to overdue balance payment.
func (r *OrderRepository) UpdateOverdueCancel(ctx context.Context, tenantID, orderID int64, cancelReason string, cancelledAt time.Time) error {
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return err
	}
	defer cleanup()

	result := db.Model(&ordermodel.MainOrder{}).
		Where("id = ? AND tenant_id = ? AND order_status = ?", orderID, tenantID, ordermodel.OrderStatusPendingBalance).
		Updates(map[string]interface{}{
			"order_status":  ordermodel.OrderStatusCancelled,
			"cancel_reason": cancelReason,
			"cancelled_at":  cancelledAt,
			"updated_at":    time.Now(),
		})
	if result.Error != nil {
		return fmt.Errorf("update overdue cancel: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("order not found or status mismatch")
	}
	return nil
}
