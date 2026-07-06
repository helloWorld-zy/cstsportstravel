package service

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/cruise/client"
)

// PaymentIntegrationService handles integration with payment-service.
// Supports deposit + final payment model for cruise bookings.
type PaymentIntegrationService struct {
	client *client.PaymentClient
	logger *zap.Logger
}

// NewPaymentIntegrationService creates a new PaymentIntegrationService.
func NewPaymentIntegrationService(paymentServiceURL string, logger *zap.Logger) *PaymentIntegrationService {
	return &PaymentIntegrationService{
		client: client.NewPaymentClient(paymentServiceURL, logger),
		logger: logger,
	}
}

// CreateDepositPayment creates a deposit payment for a cruise order.
// Returns the payment ID and pay URL for user redirect.
func (s *PaymentIntegrationService) CreateDepositPayment(ctx context.Context, tenantID, orderID int64, depositCents int64, channel, returnURL, notifyURL string) (int64, string, error) {
	s.logger.Info("creating deposit payment",
		zap.Int64("tenant_id", tenantID),
		zap.Int64("order_id", orderID),
		zap.Int64("deposit_cents", depositCents),
		zap.String("channel", channel),
	)

	paymentID, payURL, err := s.client.CreateDepositPayment(ctx, tenantID, orderID, depositCents, channel, returnURL, notifyURL)
	if err != nil {
		return 0, "", fmt.Errorf("create deposit payment: %w", err)
	}

	return paymentID, payURL, nil
}

// CreateFinalPayment creates the final payment for a cruise order.
// Returns the payment ID and pay URL for user redirect.
func (s *PaymentIntegrationService) CreateFinalPayment(ctx context.Context, tenantID, orderID int64, finalCents int64, channel, returnURL, notifyURL string) (int64, string, error) {
	s.logger.Info("creating final payment",
		zap.Int64("tenant_id", tenantID),
		zap.Int64("order_id", orderID),
		zap.Int64("final_cents", finalCents),
		zap.String("channel", channel),
	)

	paymentID, payURL, err := s.client.CreateFinalPayment(ctx, tenantID, orderID, finalCents, channel, returnURL, notifyURL)
	if err != nil {
		return 0, "", fmt.Errorf("create final payment: %w", err)
	}

	return paymentID, payURL, nil
}

// CreateRefund creates a refund for a cruise payment.
func (s *PaymentIntegrationService) CreateRefund(ctx context.Context, tenantID, paymentID int64, refundCents int64, reason string) (int64, error) {
	s.logger.Info("creating refund",
		zap.Int64("tenant_id", tenantID),
		zap.Int64("payment_id", paymentID),
		zap.Int64("refund_cents", refundCents),
	)

	refundID, err := s.client.CreateRefund(ctx, tenantID, paymentID, refundCents, reason)
	if err != nil {
		return 0, fmt.Errorf("create refund: %w", err)
	}

	return refundID, nil
}
