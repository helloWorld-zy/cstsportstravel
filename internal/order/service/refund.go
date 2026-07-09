// Package service provides business logic for the Order domain.
//
// This file implements the refund service per FR-018, FR-019, FR-020, FR-021:
//   - CreateRefundRequest: validate order status, calculate refund, create refund_record
//   - ProcessRefund: execute refund via payment channel (original route back)
//   - Update order status through the refund state machine
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	distributionservice "github.com/travel-booking/server/internal/distribution/service"
	ordermodel "github.com/travel-booking/server/internal/order/model"
	orderrepo "github.com/travel-booking/server/internal/order/repository"
	paymentmodel "github.com/travel-booking/server/internal/payment/model"
	paymentrepo "github.com/travel-booking/server/internal/payment/repository"
	productrepo "github.com/travel-booking/server/internal/product/repository"
)

// Refund errors.
var (
	ErrOrderNotRefundable    = errors.New("order is not eligible for refund")
	ErrRefundAlreadyExists   = errors.New("refund request already exists for this order")
	ErrRefundNotFound        = errors.New("refund record not found")
	ErrRefundAmountExceeded  = errors.New("cumulative refund amount would exceed paid amount")
	ErrRefundInProgress      = errors.New("a refund is already in progress for this order")
	ErrInvalidRefundAmount   = errors.New("invalid refund amount")
	ErrPaymentChannelMissing = errors.New("original payment channel not available")
)

// RefundGateway executes a refund through the original payment channel.
// Implementations are provided by the payment gateway adapters.
type RefundGateway interface {
	// Refund requests a refund from the payment channel.
	// channelTradeNo is the channel's own transaction id (e.g. WeChat transaction_id),
	// which may be empty for channels that only need the merchant payment number.
	// totalAmountCents is the original transaction amount, required by some channels.
	Refund(ctx context.Context, channel, paymentNo, channelTradeNo, refundNo string, amountCents, totalAmountCents int64, reason string) (channelRefundNo string, err error)
}

// RefundRecoveryService is the minimal interface needed to recover distributor
// commissions after a refund has succeeded.
type RefundRecoveryService interface {
	ProcessRefundRecovery(input distributionservice.RecoveryInput) (*distributionservice.RecoveryResult, error)
}

// RefundService provides business logic for refund operations.
type RefundService struct {
	orderRepo     *orderrepo.OrderRepository
	payRepo       *paymentrepo.PaymentRepository
	productRepo   *productrepo.ProductRepository
	refundGateway RefundGateway
	recoverySvc   RefundRecoveryService
	engine        *CancellationEngine
	asynqClient   *asynq.Client
	logger        *zap.Logger
}

// NewRefundService creates a new RefundService.
func NewRefundService(
	orderRepo *orderrepo.OrderRepository,
	payRepo *paymentrepo.PaymentRepository,
	productRepo *productrepo.ProductRepository,
	refundGateway RefundGateway,
	logger *zap.Logger,
) *RefundService {
	if logger == nil {
		logger = zap.NewNop()
	}
	if refundGateway == nil {
		logger.Warn("RefundGateway is nil; refunds will fail until a gateway is configured")
	}
	return &RefundService{
		orderRepo:     orderRepo,
		payRepo:       payRepo,
		productRepo:   productRepo,
		refundGateway: refundGateway,
		engine:        NewCancellationEngine(),
		logger:        logger,
	}
}

// SetAsynqClient wires the Asynq client used to enqueue persistent refund
// execution tasks. When nil, refunds fall back to a raw goroutine with a
// warning log (R128).
func (s *RefundService) SetAsynqClient(c *asynq.Client) {
	s.asynqClient = c
}

// SetRefundRecoveryService wires the commission recovery service that is invoked
// after a refund has succeeded (N014).
func (s *RefundService) SetRefundRecoveryService(svc RefundRecoveryService) {
	s.recoverySvc = svc
}

// RefundExecutionTaskType is the Asynq task type for refund execution.
const RefundExecutionTaskType = "order:refund_execution"

// RefundExecutionPayload is the Asynq payload for a refund execution task.
type RefundExecutionPayload struct {
	TenantID int64 `json:"tenant_id"`
	RefundID int64 `json:"refund_id"`
}

// ProcessRefundTask is the Asynq handler entry point. It loads the refund
// record and runs the channel refund flow idempotently.
func (s *RefundService) ProcessRefundTask(ctx context.Context, payload RefundExecutionPayload) error {
	record, err := s.payRepo.FindRefundByID(ctx, payload.TenantID, payload.RefundID)
	if err != nil {
		return fmt.Errorf("find refund record: %w", err)
	}
	if record.Status != paymentmodel.RefundStatusApproved && record.Status != paymentmodel.RefundStatusProcessing {
		s.logger.Info("refund execution task skipped: refund not in executable state",
			zap.Int64("refund_id", payload.RefundID),
			zap.String("status", record.Status),
		)
		return nil
	}
	s.executeRefund(ctx, payload.TenantID, record)
	return nil
}

// RefundRequestInput is the request body for creating a refund.
type RefundRequestInput struct {
	Reason      string `json:"reason" binding:"required"`
	Description string `json:"description"`
}

// RefundResponse is the response for a refund request.
type RefundResponse struct {
	RefundID         int64              `json:"refund_id"`
	RefundNo         string             `json:"refund_no"`
	RefundAmount     int64              `json:"refund_amount"`
	RefundPercentage float64            `json:"refund_percentage"`
	MatchingRule     string             `json:"matching_rule"`
	ApprovalLevel    string             `json:"approval_level"`
	Status           string             `json:"status"`
	DaysBefore       int                `json:"days_before"`
	Calculation      *RefundCalculation `json:"calculation"`
}

// CreateRefundRequest creates a new refund request for an order.
//
// The implementation is concurrency-safe:
//   - It locks the order row with SELECT FOR UPDATE inside a transaction.
//   - It sums existing non-failed refunds and rejects requests that would exceed
//     the paid amount.
//   - It blocks a second in-flight (pending/approved/processing) refund.
func (s *RefundService) CreateRefundRequest(ctx context.Context, tenantID, userID, orderID int64, input RefundRequestInput) (*RefundResponse, error) {
	// Pre-load product rules (read-only; done outside the order lock).
	orderForProduct, err := s.orderRepo.FindByIDBasic(ctx, tenantID, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, fmt.Errorf("find order: %w", err)
	}

	if orderForProduct.UserID != userID {
		return nil, ErrOrderNotFound
	}

	if orderForProduct.OrderStatus != ordermodel.OrderStatusPaidFull &&
		orderForProduct.OrderStatus != ordermodel.OrderStatusPendingTravel {
		return nil, ErrOrderNotRefundable
	}

	product, err := s.productRepo.FindByID(ctx, tenantID, orderForProduct.ProductID)
	if err != nil {
		return nil, fmt.Errorf("find product: %w", err)
	}

	var departureDate time.Time
	for _, dep := range product.DepartureDates {
		if dep.ID == orderForProduct.DepartureID {
			departureDate = dep.DepartureDate
			break
		}
	}
	if departureDate.IsZero() {
		return nil, fmt.Errorf("departure not found for order")
	}

	daysBefore := CalculateDaysBeforeDeparture(departureDate)
	calc := s.engine.CalculateRefundWithDefaultRules(orderForProduct.PayableAmount, product.RefundRules, daysBefore)
	match := calc.MatchingRule

	var result *RefundResponse
	err = s.orderRepo.DB().Transaction(func(tx *gorm.DB) error {
		// Lock the order row and re-read its current status.
		var order ordermodel.MainOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, orderID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrOrderNotFound
			}
			return fmt.Errorf("lock order: %w", err)
		}

		if order.UserID != userID {
			return ErrOrderNotFound
		}
		if order.OrderStatus != ordermodel.OrderStatusPaidFull &&
			order.OrderStatus != ordermodel.OrderStatusPendingTravel {
			return ErrOrderNotRefundable
		}

		// Cumulative refund check: sum all non-failed refund records.
		totalRefunded, err := sumRefunded(tx, orderID)
		if err != nil {
			return fmt.Errorf("sum refunded: %w", err)
		}
		if totalRefunded+calc.RefundAmount > order.PayableAmount {
			return ErrRefundAmountExceeded
		}

		// Only one in-flight refund at a time.
		inFlight, err := hasInFlightRefund(tx, orderID)
		if err != nil {
			return fmt.Errorf("check in-flight refund: %w", err)
		}
		if inFlight {
			return ErrRefundInProgress
		}

		// Find the original payment transaction.
		payment, err := paymentrepo.NewPaymentRepository(tx).FindByOrderID(ctx, tenantID, orderID, "")
		if err != nil {
			return fmt.Errorf("find payment: %w", err)
		}

		refundNo := generateRefundNo()
		refundType := paymentmodel.RefundTypePartial
		if calc.RefundAmount >= order.PayableAmount-totalRefunded {
			refundType = paymentmodel.RefundTypeFull
		}

		approvalLevel := DetermineApprovalLevel(float64(calc.RefundAmount) / 100.0)

		record := &paymentmodel.RefundRecord{
			TenantID:            order.TenantID,
			OrderID:             orderID,
			PaymentID:           payment.ID,
			RefundNo:            refundNo,
			RefundAmount:        calc.RefundAmount,
			RefundReason:        input.Reason,
			RefundType:          refundType,
			Status:              paymentmodel.RefundStatusPending,
			ApprovalLevel:       approvalLevel,
			PreviousOrderStatus: order.OrderStatus,
		}
		if err := tx.Create(record).Error; err != nil {
			return fmt.Errorf("create refund record: %w", err)
		}

		// Transition order to refunding.
		if err := orderrepo.NewOrderRepository(tx).UpdateStatus(ctx, tenantID, orderID,
			order.OrderStatus,
			ordermodel.OrderStatusRefunding,
			"user", &userID,
			fmt.Sprintf("refund requested: %s", input.Reason),
		); err != nil {
			return fmt.Errorf("update order status: %w", err)
		}

		matchingRuleDesc := "无匹配退改规则"
		if match != nil {
			matchingRuleDesc = FormatRefundRuleDescription(match, daysBefore)
		}

		result = &RefundResponse{
			RefundID:         record.ID,
			RefundNo:         refundNo,
			RefundAmount:     calc.RefundAmount,
			RefundPercentage: calc.RefundPercentage,
			MatchingRule:     matchingRuleDesc,
			ApprovalLevel:    approvalLevel,
			Status:           paymentmodel.RefundStatusPending,
			DaysBefore:       daysBefore,
			Calculation:      calc,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	s.logger.Info("refund request created",
		zap.Int64("order_id", orderID),
		zap.Int64("refund_id", result.RefundID),
		zap.String("refund_no", result.RefundNo),
		zap.Int64("refund_amount", result.RefundAmount),
		zap.String("approval_level", result.ApprovalLevel),
		zap.Int("days_before", daysBefore),
	)

	return result, nil
}

// GetRefundStatus returns the refund status for an order.
func (s *RefundService) GetRefundStatus(ctx context.Context, tenantID, userID, orderID int64) (*paymentmodel.RefundRecord, error) {
	// Verify order ownership
	order, err := s.orderRepo.FindByIDBasic(ctx, tenantID, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	if order.UserID != userID {
		return nil, ErrOrderNotFound
	}

	record, err := s.findRefundByOrderID(ctx, tenantID, orderID)
	if err != nil {
		return nil, err
	}

	return record, nil
}

// ApproveRefund approves a pending refund (admin operation).
// After approval, executes the refund via the configured payment channel.
func (s *RefundService) ApproveRefund(ctx context.Context, tenantID, refundID, approverID int64, note string) error {
	record, err := s.payRepo.FindRefundByID(ctx, tenantID, refundID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRefundNotFound
		}
		return err
	}

	if record.Status != paymentmodel.RefundStatusPending {
		return fmt.Errorf("refund is not in pending status, current: %s", record.Status)
	}

	now := time.Now()
	if err := s.payRepo.UpdateRefundStatus(refundID, paymentmodel.RefundStatusApproved, map[string]interface{}{
		"approved_by": approverID,
		"approved_at": now,
	}); err != nil {
		return fmt.Errorf("update refund status: %w", err)
	}

	// R128: enqueue a persistent Asynq task instead of an untracked goroutine.
	if s.asynqClient != nil {
		payload := RefundExecutionPayload{TenantID: tenantID, RefundID: record.ID}
		data, _ := json.Marshal(payload)
		task := asynq.NewTask(RefundExecutionTaskType, data)
		if _, err := s.asynqClient.Enqueue(task); err != nil {
			return fmt.Errorf("enqueue refund execution: %w", err)
		}
	} else {
		s.logger.Warn("asynq client not configured, executing refund in goroutine without persistence tracking",
			zap.Int64("refund_id", record.ID),
		)
		go s.executeRefund(ctx, tenantID, record)
	}

	s.logger.Info("refund approved",
		zap.Int64("refund_id", refundID),
		zap.Int64("approver_id", approverID),
	)

	return nil
}

// executeRefund processes the refund through the payment channel.
// On failure, marks the refund as "failed" and leaves the order in refunding
// for manual processing. On success, transitions the order to refunded.
func (s *RefundService) executeRefund(ctx context.Context, tenantID int64, record *paymentmodel.RefundRecord) {
	if err := s.payRepo.UpdateRefundStatus(record.ID, paymentmodel.RefundStatusProcessing, nil); err != nil {
		s.logger.Error("failed to update refund to processing",
			zap.Int64("refund_id", record.ID),
			zap.Error(err),
		)
		return
	}

	payment, err := s.payRepo.FindByID(ctx, tenantID, record.PaymentID)
	if err != nil {
		s.logger.Error("failed to find original payment for refund execution",
			zap.Int64("refund_id", record.ID),
			zap.Int64("payment_id", record.PaymentID),
			zap.Error(err),
		)
		s.markRefundFailed(record.ID, record.OrderID, fmt.Sprintf("original payment not found: %v", err))
		return
	}

	if s.refundGateway == nil {
		s.markRefundFailed(record.ID, record.OrderID, "refund gateway not configured")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	channelRefundNo, err := s.refundGateway.Refund(
		ctx,
		payment.Channel,
		payment.PaymentNo,
		payment.ChannelTradeNo,
		record.RefundNo,
		record.RefundAmount,
		payment.Amount,
		record.RefundReason,
	)
	if err != nil {
		s.logger.Error("refund gateway returned failure",
			zap.Int64("refund_id", record.ID),
			zap.String("channel", payment.Channel),
			zap.Error(err),
		)
		s.markRefundFailed(record.ID, record.OrderID, fmt.Sprintf("channel refund failed: %v", err))
		return
	}

	completedAt := time.Now()
	if err := s.payRepo.UpdateRefundStatus(record.ID, paymentmodel.RefundStatusSuccess, map[string]interface{}{
		"completed_at":      completedAt,
		"channel_refund_no": channelRefundNo,
	}); err != nil {
		s.logger.Error("failed to mark refund as successful",
			zap.Int64("refund_id", record.ID),
			zap.Error(err),
		)
		return
	}

	if err := s.orderRepo.UpdateStatus(ctx, tenantID, record.OrderID,
		ordermodel.OrderStatusRefunding,
		ordermodel.OrderStatusRefunded,
		"system", nil, "refund completed",
	); err != nil {
		s.logger.Error("failed to update order status to refunded",
			zap.Int64("order_id", record.OrderID),
			zap.Error(err),
		)
	}

	// N014: trigger distributor commission recovery after a successful refund.
	if s.recoverySvc != nil {
		if _, err := s.recoverySvc.ProcessRefundRecovery(distributionservice.RecoveryInput{
			TenantID:        tenantID,
			OrderID:         record.OrderID,
			RefundAmount:    record.RefundAmount,
			OrderPaidAmount: payment.Amount,
		}); err != nil {
			s.logger.Error("failed to process refund commission recovery",
				zap.Int64("order_id", record.OrderID),
				zap.Error(err),
			)
		}
	}

	s.logger.Info("refund executed successfully",
		zap.Int64("refund_id", record.ID),
		zap.Int64("order_id", record.OrderID),
		zap.String("channel_refund_no", channelRefundNo),
	)
}

// markRefundFailed marks a refund as failed and logs the error for manual processing.
func (s *RefundService) markRefundFailed(refundID, orderID int64, reason string) {
	if err := s.payRepo.UpdateRefundStatus(refundID, paymentmodel.RefundStatusFailed, map[string]interface{}{
		"channel_refund_no": "FAILED:" + reason,
	}); err != nil {
		s.logger.Error("CRITICAL: failed to mark refund as failed",
			zap.Int64("refund_id", refundID),
			zap.Error(err),
		)
	}

	s.logger.Error("REFUND EXECUTION FAILED — manual intervention required",
		zap.Int64("refund_id", refundID),
		zap.Int64("order_id", orderID),
		zap.String("reason", reason),
	)
}

// RejectRefund rejects a pending refund (admin operation).
// The order status is restored to the status recorded before the refund request.
func (s *RefundService) RejectRefund(ctx context.Context, tenantID, refundID, approverID int64, reason string) error {
	record, err := s.payRepo.FindRefundByID(ctx, tenantID, refundID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRefundNotFound
		}
		return err
	}

	if record.Status != paymentmodel.RefundStatusPending {
		return fmt.Errorf("refund is not in pending status, current: %s", record.Status)
	}

	now := time.Now()
	if err := s.payRepo.UpdateRefundStatus(refundID, paymentmodel.RefundStatusFailed, map[string]interface{}{
		"approved_by": approverID,
		"approved_at": now,
	}); err != nil {
		return fmt.Errorf("update refund status: %w", err)
	}

	previousStatus := record.PreviousOrderStatus
	if previousStatus == "" {
		previousStatus = ordermodel.OrderStatusPaidFull
	}

	if err := s.orderRepo.UpdateStatus(ctx, tenantID, record.OrderID,
		ordermodel.OrderStatusRefunding,
		previousStatus,
		"admin", &approverID,
		fmt.Sprintf("refund rejected: %s", reason),
	); err != nil {
		s.logger.Error("failed to revert order status after rejection",
			zap.Int64("order_id", record.OrderID),
			zap.Error(err),
		)
	}

	s.logger.Info("refund rejected",
		zap.Int64("refund_id", refundID),
		zap.Int64("approver_id", approverID),
		zap.String("reason", reason),
	)

	return nil
}

// sumRefunded returns the total amount of non-failed refunds for an order.
func sumRefunded(tx *gorm.DB, orderID int64) (int64, error) {
	var total int64
	err := tx.Model(&paymentmodel.RefundRecord{}).
		Where("order_id = ? AND status NOT IN ?", orderID, []string{
			paymentmodel.RefundStatusFailed,
		}).
		Select("COALESCE(SUM(refund_amount), 0)").
		Scan(&total).Error
	return total, err
}

// hasInFlightRefund returns true if the order has a refund that is already being
// processed and has not reached a terminal state.
func hasInFlightRefund(tx *gorm.DB, orderID int64) (bool, error) {
	var count int64
	err := tx.Model(&paymentmodel.RefundRecord{}).
		Where("order_id = ? AND status IN ?", orderID, []string{
			paymentmodel.RefundStatusPending,
			paymentmodel.RefundStatusApproved,
			paymentmodel.RefundStatusProcessing,
		}).
		Count(&count).Error
	return count > 0, err
}

// hasExistingRefund checks if an order already has a pending or approved refund.
// Kept for backward compatibility; CreateRefundRequest now uses the transactional
// cumulative checks above.
func (s *RefundService) hasExistingRefund(ctx context.Context, tenantID, orderID int64) (bool, error) {
	record, err := s.payRepo.FindRefundByOrderID(ctx, tenantID, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return record.Status == paymentmodel.RefundStatusPending ||
		record.Status == paymentmodel.RefundStatusApproved ||
		record.Status == paymentmodel.RefundStatusProcessing, nil
}

// findRefundByOrderID finds the latest refund record for an order.
func (s *RefundService) findRefundByOrderID(ctx context.Context, tenantID, orderID int64) (*paymentmodel.RefundRecord, error) {
	record, err := s.payRepo.FindRefundByOrderID(ctx, tenantID, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRefundNotFound
		}
		return nil, err
	}
	return record, nil
}

// generateRefundNo generates a refund number: RFD-YYYYMMDD-HHMMSS-XXXX.
func generateRefundNo() string {
	now := time.Now()
	return fmt.Sprintf("RFD-%s-%s-%04d",
		now.Format("20060102"),
		now.Format("150405"),
		now.UnixNano()%10000,
	)
}
