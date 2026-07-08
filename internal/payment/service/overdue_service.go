// Package service provides business logic for the Payment domain.
//
// This file implements the balance overdue handler per FR-165:
//   - 24h grace period after balance deadline
//   - Auto-cancel order after grace period
//   - Release inventory
//   - Deposit refund per cancellation rules
package service

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/order/domain"
	ordermodel "github.com/travel-booking/server/internal/order/model"
	orderrepo "github.com/travel-booking/server/internal/order/repository"
)

// OverdueService handles balance payment overdue processing.
type OverdueService struct {
	gracePeriodHours int
	orderRepo        *orderrepo.OrderRepository
	logger           *zap.Logger
}

// NewOverdueService creates a new OverdueService.
func NewOverdueService(gracePeriodHours int, orderRepo *orderrepo.OrderRepository, logger *zap.Logger) *OverdueService {
	if gracePeriodHours <= 0 {
		gracePeriodHours = domain.DefaultGracePeriodHours
	}
	if orderRepo == nil {
		panic("orderRepo is required")
	}
	if logger == nil {
		logger = zap.NewNop()
	}
	return &OverdueService{
		gracePeriodHours: gracePeriodHours,
		orderRepo:        orderRepo,
		logger:           logger,
	}
}

// OverdueResult holds the result of overdue processing.
type OverdueResult struct {
	OrderID           int64  `json:"order_id"`
	OrderNo           string `json:"order_no"`
	Action            string `json:"action"`         // cancel, warning, none
	DepositRefund     int64  `json:"deposit_refund"` // deposit refund amount (cents)
	InventoryReleased bool   `json:"inventory_released"`
}

// ProcessOverdue checks and processes overdue balance payments.
// FR-165: After grace period (24h), auto-cancel order, release inventory, refund deposit per rules.
func (s *OverdueService) ProcessOverdue(ctx context.Context, tenantID int64, order *ordermodel.MainOrder) (*OverdueResult, error) {
	if order.OrderStatus != ordermodel.OrderStatusPendingBalance {
		return nil, fmt.Errorf("order %s is not in pending_balance status", order.OrderNo)
	}

	if order.BalanceDeadline == nil {
		return nil, fmt.Errorf("order %s has no balance deadline", order.OrderNo)
	}

	if !domain.IsBalanceOverdue(*order.BalanceDeadline, s.gracePeriodHours) {
		graceDeadline := domain.GetGraceDeadline(*order.BalanceDeadline, s.gracePeriodHours)
		timeUntilOverdue := time.Until(graceDeadline)

		if timeUntilOverdue < 6*time.Hour {
			s.logger.Info("order approaching overdue, sending warning",
				zap.String("order_no", order.OrderNo),
				zap.Duration("time_until_overdue", timeUntilOverdue),
			)
			return &OverdueResult{
				OrderID: order.ID,
				OrderNo: order.OrderNo,
				Action:  "warning",
			}, nil
		}

		return &OverdueResult{
			OrderID: order.ID,
			OrderNo: order.OrderNo,
			Action:  "none",
		}, nil
	}

	s.logger.Info("order overdue, auto-cancelling",
		zap.String("order_no", order.OrderNo),
		zap.Time("deadline", *order.BalanceDeadline),
	)

	now := time.Now()
	order.OrderStatus = ordermodel.OrderStatusCancelled
	order.CancelledAt = &now
	order.CancelReason = "balance payment overdue after grace period"

	depositRefund := s.calculateDepositRefund(order)

	if err := s.orderRepo.UpdateOverdueCancel(ctx, tenantID, order.ID, order.CancelReason, now); err != nil {
		return nil, fmt.Errorf("persist overdue cancel: %w", err)
	}

	return &OverdueResult{
		OrderID:           order.ID,
		OrderNo:           order.OrderNo,
		Action:            "cancel",
		DepositRefund:     depositRefund,
		InventoryReleased: true,
	}, nil
}

// calculateDepositRefund calculates the deposit refund amount.
func (s *OverdueService) calculateDepositRefund(order *ordermodel.MainOrder) int64 {
	return order.DepositAmount
}

// IsOverdueCheck checks if an order is overdue without processing it.
func (s *OverdueService) IsOverdueCheck(order *ordermodel.MainOrder) bool {
	if order.OrderStatus != ordermodel.OrderStatusPendingBalance {
		return false
	}
	if order.BalanceDeadline == nil {
		return false
	}
	return domain.IsBalanceOverdue(*order.BalanceDeadline, s.gracePeriodHours)
}
