package service

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/cruise/client"
)

// OrderIntegrationService handles integration between cruise-service and order-service.
// Uses HTTP client to communicate with order-service for main order creation.
type OrderIntegrationService struct {
	client *client.OrderClient
	logger *zap.Logger
}

// NewOrderIntegrationService creates a new OrderIntegrationService.
func NewOrderIntegrationService(orderServiceURL string, logger *zap.Logger) *OrderIntegrationService {
	return &OrderIntegrationService{
		client: client.NewOrderClient(orderServiceURL, logger),
		logger: logger,
	}
}

// CreateMainOrder creates a main order in order-service and links the cruise sub-order.
func (s *OrderIntegrationService) CreateMainOrder(ctx context.Context, tenantID, userID int64, cruiseOrderID int64, totalCents int64, description string) (int64, error) {
	s.logger.Info("creating main order for cruise booking",
		zap.Int64("tenant_id", tenantID),
		zap.Int64("user_id", userID),
		zap.Int64("cruise_order_id", cruiseOrderID),
		zap.Int64("total_cents", totalCents),
	)

	orderID, err := s.client.CreateMainOrder(ctx, tenantID, userID, cruiseOrderID, totalCents, description)
	if err != nil {
		return 0, fmt.Errorf("create main order: %w", err)
	}

	// Link the cruise sub-order to the main order
	if err := s.client.LinkCruiseToMainOrder(ctx, cruiseOrderID, orderID); err != nil {
		s.logger.Warn("failed to link cruise order to main order",
			zap.Error(err),
			zap.Int64("order_id", orderID),
		)
		// Non-fatal: the main order is created, linking can be retried
	}

	return orderID, nil
}

// LinkCruiseToMainOrder links a cruise sub-order to a main order.
func (s *OrderIntegrationService) LinkCruiseToMainOrder(ctx context.Context, cruiseOrderID, mainOrderID int64) error {
	s.logger.Info("linking cruise order to main order",
		zap.Int64("cruise_order_id", cruiseOrderID),
		zap.Int64("main_order_id", mainOrderID),
	)
	return s.client.LinkCruiseToMainOrder(ctx, cruiseOrderID, mainOrderID)
}
