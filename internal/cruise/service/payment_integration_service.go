package service

import (
	"fmt"
	"go.uber.org/zap"
)

// PaymentIntegrationService handles integration with payment-service.
// Supports deposit + final payment model for cruise bookings.
type PaymentIntegrationService struct {
	paymentServiceURL string
	logger            *zap.Logger
}

func NewPaymentIntegrationService(paymentServiceURL string, logger *zap.Logger) *PaymentIntegrationService {
	return &PaymentIntegrationService{paymentServiceURL: paymentServiceURL, logger: logger}
}

// CreateDepositPayment creates a deposit payment for a cruise order.
func (s *PaymentIntegrationService) CreateDepositPayment(tenantID, orderID int64, depositCents int64) (int64, error) {
	s.logger.Info("creating deposit payment",
		zap.Int64("tenant_id", tenantID),
		zap.Int64("order_id", orderID),
		zap.Int64("deposit_cents", depositCents),
	)
	// TODO: implement HTTP call to payment-service POST /api/v1/payments
	return 0, fmt.Errorf("payment-service integration not yet implemented")
}

// CreateFinalPayment creates the final payment for a cruise order.
func (s *PaymentIntegrationService) CreateFinalPayment(tenantID, orderID int64, finalCents int64) (int64, error) {
	s.logger.Info("creating final payment",
		zap.Int64("tenant_id", tenantID),
		zap.Int64("order_id", orderID),
		zap.Int64("final_cents", finalCents),
	)
	return 0, fmt.Errorf("payment-service integration not yet implemented")
}
