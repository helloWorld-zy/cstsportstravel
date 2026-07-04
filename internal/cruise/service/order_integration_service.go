package service

import (
	"fmt"
	"go.uber.org/zap"
)

// OrderIntegrationService handles integration between cruise-service and order-service.
type OrderIntegrationService struct {
	orderServiceURL string
	logger          *zap.Logger
}

func NewOrderIntegrationService(orderServiceURL string, logger *zap.Logger) *OrderIntegrationService {
	return &OrderIntegrationService{orderServiceURL: orderServiceURL, logger: logger}
}

// CreateMainOrder creates a main order in order-service and links the cruise sub-order.
func (s *OrderIntegrationService) CreateMainOrder(tenantID, userID int64, cruiseOrderID int64, totalCents int64, description string) (int64, error) {
	// In production, this would make an HTTP/gRPC call to order-service
	// For now, log the integration point
	s.logger.Info("creating main order for cruise booking",
		zap.Int64("tenant_id", tenantID),
		zap.Int64("user_id", userID),
		zap.Int64("cruise_order_id", cruiseOrderID),
		zap.Int64("total_cents", totalCents),
	)
	// TODO: implement HTTP call to order-service POST /api/v1/orders
	// Return the main order ID
	return 0, fmt.Errorf("order-service integration not yet implemented")
}

// LinkCruiseToMainOrder links a cruise sub-order to a main order.
func (s *OrderIntegrationService) LinkCruiseToMainOrder(cruiseOrderID, mainOrderID int64) error {
	s.logger.Info("linking cruise order to main order",
		zap.Int64("cruise_order_id", cruiseOrderID),
		zap.Int64("main_order_id", mainOrderID),
	)
	return nil
}
