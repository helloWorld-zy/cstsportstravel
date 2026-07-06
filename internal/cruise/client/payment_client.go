package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"go.uber.org/zap"
)

// PaymentClient handles HTTP communication with payment-service.
// Used by cruise-service for deposit + final payment model.
type PaymentClient struct {
	baseURL    string
	httpClient *http.Client
	logger     *zap.Logger
}

// NewPaymentClient creates a new PaymentClient for the given payment-service URL.
func NewPaymentClient(paymentServiceURL string, logger *zap.Logger) *PaymentClient {
	return &PaymentClient{
		baseURL: paymentServiceURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		logger: logger,
	}
}

// CreatePaymentRequest holds the payload for creating a payment in payment-service.
type CreatePaymentRequest struct {
	TenantID   int64  `json:"tenant_id"`
	OrderID    int64  `json:"order_id"`
	Amount     int64  `json:"amount_cents"`
	PayType    string `json:"pay_type"`    // "deposit" or "final"
	Channel    string `json:"channel"`     // "alipay", "wechat", "unionpay"
	ReturnURL  string `json:"return_url"`
	NotifyURL  string `json:"notify_url"`
}

// CreatePaymentResponse holds the response from payment-service.
type CreatePaymentResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		PaymentID int64  `json:"payment_id"`
		PayURL    string `json:"pay_url"` // URL for user to complete payment
	} `json:"data"`
}

// RefundRequest holds the payload for creating a refund in payment-service.
type RefundRequest struct {
	TenantID  int64  `json:"tenant_id"`
	PaymentID int64  `json:"payment_id"`
	Amount    int64  `json:"amount_cents"`
	Reason    string `json:"reason"`
}

// RefundResponse holds the response from payment-service refund.
type RefundResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		RefundID int64 `json:"refund_id"`
	} `json:"data"`
}

// CreateDepositPayment creates a deposit payment for a cruise order.
func (c *PaymentClient) CreateDepositPayment(ctx context.Context, tenantID, orderID int64, depositCents int64, channel, returnURL, notifyURL string) (int64, string, error) {
	req := CreatePaymentRequest{
		TenantID:  tenantID,
		OrderID:   orderID,
		Amount:    depositCents,
		PayType:   "deposit",
		Channel:   channel,
		ReturnURL: returnURL,
		NotifyURL: notifyURL,
	}

	return c.createPayment(ctx, req)
}

// CreateFinalPayment creates the final (balance) payment for a cruise order.
func (c *PaymentClient) CreateFinalPayment(ctx context.Context, tenantID, orderID int64, finalCents int64, channel, returnURL, notifyURL string) (int64, string, error) {
	req := CreatePaymentRequest{
		TenantID:  tenantID,
		OrderID:   orderID,
		Amount:    finalCents,
		PayType:   "final",
		Channel:   channel,
		ReturnURL: returnURL,
		NotifyURL: notifyURL,
	}

	return c.createPayment(ctx, req)
}

// createPayment is the shared implementation for creating payments.
func (c *PaymentClient) createPayment(ctx context.Context, req CreatePaymentRequest) (int64, string, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return 0, "", fmt.Errorf("marshal payment request: %w", err)
	}

	url := fmt.Sprintf("%s/api/v1/payments", c.baseURL)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, "", fmt.Errorf("create HTTP request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		c.logger.Error("payment-service call failed", zap.Error(err), zap.String("url", url))
		return 0, "", fmt.Errorf("payment-service call failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		c.logger.Error("payment-service returned error",
			zap.Int("status", resp.StatusCode),
			zap.String("body", string(respBody)),
		)
		return 0, "", fmt.Errorf("payment-service returned %d: %s", resp.StatusCode, string(respBody))
	}

	var result CreatePaymentResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return 0, "", fmt.Errorf("unmarshal payment response: %w", err)
	}

	c.logger.Info("payment created",
		zap.Int64("payment_id", result.Data.PaymentID),
		zap.Int64("order_id", req.OrderID),
		zap.String("pay_type", req.PayType),
	)
	return result.Data.PaymentID, result.Data.PayURL, nil
}

// CreateRefund creates a refund for a cruise payment.
func (c *PaymentClient) CreateRefund(ctx context.Context, tenantID, paymentID int64, refundCents int64, reason string) (int64, error) {
	req := RefundRequest{
		TenantID:  tenantID,
		PaymentID: paymentID,
		Amount:    refundCents,
		Reason:    reason,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return 0, fmt.Errorf("marshal refund request: %w", err)
	}

	url := fmt.Sprintf("%s/api/v1/payments/%d/refund", c.baseURL, paymentID)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, fmt.Errorf("create HTTP request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		c.logger.Error("refund call failed", zap.Error(err))
		return 0, fmt.Errorf("payment-service refund call failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("payment-service returned %d: %s", resp.StatusCode, string(respBody))
	}

	var result RefundResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return 0, fmt.Errorf("unmarshal refund response: %w", err)
	}

	c.logger.Info("refund created",
		zap.Int64("refund_id", result.Data.RefundID),
		zap.Int64("payment_id", paymentID),
	)
	return result.Data.RefundID, nil
}
