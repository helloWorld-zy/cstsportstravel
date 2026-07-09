// Package service provides business logic for the Payment domain.
//
// This file implements user-initiated partial refunds per FR-166.
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	ordermodel "github.com/travel-booking/server/internal/order/model"
	orderrepo "github.com/travel-booking/server/internal/order/repository"
	orderservice "github.com/travel-booking/server/internal/order/service"
	paymentmodel "github.com/travel-booking/server/internal/payment/model"
	paymentrepo "github.com/travel-booking/server/internal/payment/repository"
)

// PartialRefund errors.
var (
	ErrPartialRefundOrderNotFound = errors.New("order not found")
	ErrPartialRefundNotAllowed    = errors.New("order is not eligible for refund")
	ErrPartialRefundAmountInvalid = errors.New("refund amount must be greater than zero")
	ErrPartialRefundLimitExceeded = errors.New("refund amount exceeds remaining refundable amount")
	ErrPartialRefundInProgress    = errors.New("a refund is already in progress")
	ErrPartialRefundNotFound      = errors.New("refund record not found")
	ErrPartialRefundStatusInvalid = errors.New("refund is not in pending status")
)

// PartialRefundResult is the response for a created partial refund application.
type PartialRefundResult struct {
	RefundID      int64
	RefundNo      string
	RefundAmount  int64
	TotalPaid     int64
	TotalRefunded int64
	RemainingPaid int64
	ApprovalLevel string
	Status        string
}

// RefundPreview shows how much of an order can still be refunded.
type RefundPreview struct {
	TotalPaid     int64
	MaxRefundable int64
	TotalRefunded int64
}

// PartialRefundListItem represents a single partial refund in list views.
type PartialRefundListItem struct {
	RefundID      int64     `json:"refund_id"`
	RefundNo      string    `json:"refund_no"`
	OrderID       int64     `json:"order_id"`
	OrderNo       string    `json:"order_no"`
	RefundAmount  int64     `json:"refund_amount"`
	RefundReason  string    `json:"refund_reason"`
	RefundType    string    `json:"refund_type"`
	Status        string    `json:"status"`
	ApprovalLevel string    `json:"approval_level"`
	CreatedAt     time.Time `json:"created_at"`
}

// PartialRefundService provides user-initiated partial refund operations.
type PartialRefundService struct {
	orderRepo *orderrepo.OrderRepository
	payRepo   *paymentrepo.PaymentRepository
	refundSvc *orderservice.RefundService
	logger    *zap.Logger
}

// NewPartialRefundService creates a new PartialRefundService.
func NewPartialRefundService(
	orderRepo *orderrepo.OrderRepository,
	payRepo *paymentrepo.PaymentRepository,
	refundSvc *orderservice.RefundService,
	logger *zap.Logger,
) *PartialRefundService {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &PartialRefundService{
		orderRepo: orderRepo,
		payRepo:   payRepo,
		refundSvc: refundSvc,
		logger:    logger,
	}
}

// CreatePartialRefund validates the order, checks cumulative refundable amount,
// creates a refund_record, and transitions the order to refunding.
func (s *PartialRefundService) CreatePartialRefund(ctx context.Context, tenantID, userID int64, orderNo string, amount int64, reason, reasonCategory string, attachments []string) (*PartialRefundResult, error) {
	if amount <= 0 {
		return nil, ErrPartialRefundAmountInvalid
	}

	order, err := s.orderRepo.FindByOrderNo(ctx, tenantID, orderNo)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPartialRefundOrderNotFound
		}
		return nil, fmt.Errorf("find order: %w", err)
	}
	if order.UserID != userID {
		return nil, ErrPartialRefundOrderNotFound
	}
	if order.OrderStatus != ordermodel.OrderStatusPaidFull && order.OrderStatus != ordermodel.OrderStatusPendingTravel {
		return nil, ErrPartialRefundNotAllowed
	}

	inFlight, err := s.payRepo.HasActiveRefund(ctx, tenantID, order.ID)
	if err != nil {
		return nil, fmt.Errorf("check in-flight refund: %w", err)
	}
	if inFlight {
		return nil, ErrPartialRefundInProgress
	}

	payment, err := s.payRepo.FindByOrderID(ctx, tenantID, order.ID, "")
	if err != nil {
		return nil, fmt.Errorf("find payment: %w", err)
	}

	totalRefunded, err := s.payRepo.SumRefundAmountByOrderID(ctx, tenantID, order.ID, []string{
		paymentmodel.RefundStatusSuccess,
		paymentmodel.RefundStatusPending,
	})
	if err != nil {
		return nil, fmt.Errorf("sum refunded: %w", err)
	}
	if amount > order.PayableAmount-totalRefunded {
		return nil, ErrPartialRefundLimitExceeded
	}

	refundType := paymentmodel.RefundTypePartial
	if amount == order.PayableAmount-totalRefunded {
		refundType = paymentmodel.RefundTypeFull
	}
	approvalLevel := orderservice.DetermineApprovalLevel(float64(amount) / 100.0)

	var result *PartialRefundResult
	err = s.orderRepo.DB().Transaction(func(tx *gorm.DB) error {
		var locked ordermodel.MainOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&locked, order.ID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrPartialRefundOrderNotFound
			}
			return fmt.Errorf("lock order: %w", err)
		}
		if locked.UserID != userID {
			return ErrPartialRefundOrderNotFound
		}
		if locked.OrderStatus != ordermodel.OrderStatusPaidFull && locked.OrderStatus != ordermodel.OrderStatusPendingTravel {
			return ErrPartialRefundNotAllowed
		}

		inFlight, err := hasInFlightRefundWithTx(tx, order.ID)
		if err != nil {
			return fmt.Errorf("check in-flight refund: %w", err)
		}
		if inFlight {
			return ErrPartialRefundInProgress
		}

		totalRefunded, err := sumRefundedWithTx(tx, order.ID)
		if err != nil {
			return fmt.Errorf("sum refunded: %w", err)
		}
		if amount > locked.PayableAmount-totalRefunded {
			return ErrPartialRefundLimitExceeded
		}

		record := &paymentmodel.RefundRecord{
			TenantID:            order.TenantID,
			OrderID:             order.ID,
			PaymentID:           payment.ID,
			RefundNo:            generatePartialRefundNo(),
			RefundAmount:        amount,
			RefundReason:        reason,
			RefundType:          refundType,
			Status:              paymentmodel.RefundStatusPending,
			ApprovalLevel:       approvalLevel,
			PreviousOrderStatus: locked.OrderStatus,
		}
		if err := tx.Create(record).Error; err != nil {
			return fmt.Errorf("create refund record: %w", err)
		}

		if err := orderrepo.NewOrderRepository(tx).UpdateStatus(ctx, tenantID, order.ID,
			locked.OrderStatus,
			ordermodel.OrderStatusRefunding,
			"user", &userID,
			fmt.Sprintf("partial refund requested: %s", reason),
		); err != nil {
			return fmt.Errorf("update order status: %w", err)
		}

		result = &PartialRefundResult{
			RefundID:      record.ID,
			RefundNo:      record.RefundNo,
			RefundAmount:  amount,
			TotalPaid:     locked.PayableAmount,
			TotalRefunded: totalRefunded,
			RemainingPaid: locked.PayableAmount - totalRefunded - amount,
			ApprovalLevel: approvalLevel,
			Status:        paymentmodel.RefundStatusPending,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetRefundPreview returns the refundable amount for an order.
func (s *PartialRefundService) GetRefundPreview(ctx context.Context, tenantID, userID int64, orderNo string) (*RefundPreview, error) {
	order, err := s.orderRepo.FindByOrderNo(ctx, tenantID, orderNo)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPartialRefundOrderNotFound
		}
		return nil, fmt.Errorf("find order: %w", err)
	}
	if order.UserID != userID {
		return nil, ErrPartialRefundOrderNotFound
	}

	totalRefunded, err := s.payRepo.SumRefundAmountByOrderID(ctx, tenantID, order.ID, []string{
		paymentmodel.RefundStatusSuccess,
		paymentmodel.RefundStatusPending,
	})
	if err != nil {
		return nil, fmt.Errorf("sum refunded: %w", err)
	}

	return &RefundPreview{
		TotalPaid:     order.PayableAmount,
		MaxRefundable: order.PayableAmount - totalRefunded,
		TotalRefunded: totalRefunded,
	}, nil
}

// ListRefunds returns the partial refund applications for a tenant.
func (s *PartialRefundService) ListRefunds(ctx context.Context, tenantID int64, status string, page, pageSize int) ([]PartialRefundListItem, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}

	var items []PartialRefundListItem
	var total int64

	db := s.payRepo.DB().WithContext(ctx).Model(&paymentmodel.RefundRecord{}).Where("tenant_id = ?", tenantID)
	if status != "" {
		db = db.Where("status = ?", status)
	}
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count refunds: %w", err)
	}
	if err := db.Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Scan(&items).Error; err != nil {
		return nil, 0, fmt.Errorf("list refunds: %w", err)
	}
	return items, total, nil
}

// ApproveRefund approves a pending partial refund (admin operation).
func (s *PartialRefundService) ApproveRefund(ctx context.Context, tenantID, refundID, operatorID int64, note string) error {
	record, err := s.payRepo.FindRefundByID(ctx, tenantID, refundID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPartialRefundNotFound
		}
		return fmt.Errorf("find refund: %w", err)
	}
	if record.Status != paymentmodel.RefundStatusPending {
		return ErrPartialRefundStatusInvalid
	}

	now := time.Now()
	if err := s.payRepo.UpdateRefundStatus(refundID, paymentmodel.RefundStatusSuccess, map[string]interface{}{
		"approved_by": operatorID,
		"approved_at": now,
		"note":        note,
	}); err != nil {
		return fmt.Errorf("update refund status: %w", err)
	}

	if err := s.orderRepo.UpdateStatus(ctx, record.TenantID, record.OrderID,
		ordermodel.OrderStatusRefunding,
		ordermodel.OrderStatusRefunded,
		"admin", &operatorID,
		"partial refund approved",
	); err != nil {
		s.logger.Error("failed to update order status after partial refund approval",
			zap.Int64("order_id", record.OrderID),
			zap.Error(err),
		)
	}
	return nil
}

// RejectRefund rejects a pending partial refund (admin operation).
func (s *PartialRefundService) RejectRefund(ctx context.Context, tenantID, refundID, operatorID int64, reason string) error {
	record, err := s.payRepo.FindRefundByID(ctx, tenantID, refundID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPartialRefundNotFound
		}
		return fmt.Errorf("find refund: %w", err)
	}
	if record.Status != paymentmodel.RefundStatusPending {
		return ErrPartialRefundStatusInvalid
	}

	now := time.Now()
	if err := s.payRepo.UpdateRefundStatus(refundID, paymentmodel.RefundStatusFailed, map[string]interface{}{
		"approved_by": operatorID,
		"approved_at": now,
		"reason":      reason,
	}); err != nil {
		return fmt.Errorf("update refund status: %w", err)
	}
	return nil
}

func sumRefundedWithTx(tx *gorm.DB, orderID int64) (int64, error) {
	var total int64
	err := tx.Model(&paymentmodel.RefundRecord{}).
		Where("order_id = ? AND status IN ?", orderID, []string{
			paymentmodel.RefundStatusSuccess,
			paymentmodel.RefundStatusPending,
		}).
		Select("COALESCE(SUM(refund_amount), 0)").
		Scan(&total).Error
	return total, err
}

func hasInFlightRefundWithTx(tx *gorm.DB, orderID int64) (bool, error) {
	var count int64
	err := tx.Model(&paymentmodel.RefundRecord{}).
		Where("order_id = ? AND status = ?", orderID, paymentmodel.RefundStatusPending).
		Count(&count).Error
	return count > 0, err
}

func generatePartialRefundNo() string {
	return "PR" + time.Now().Format("20060102150405") + fmt.Sprintf("%06d", time.Now().Nanosecond()/1000)
}
