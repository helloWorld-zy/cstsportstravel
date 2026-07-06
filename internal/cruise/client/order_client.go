// Package client provides HTTP clients for inter-service communication
// from cruise-service to other microservices.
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

// OrderClient handles HTTP communication with order-service.
// Used by cruise-service to create main orders and link cruise sub-orders.
type OrderClient struct {
	baseURL    string
	httpClient *http.Client
	logger     *zap.Logger
}

// NewOrderClient creates a new OrderClient for the given order-service URL.
func NewOrderClient(orderServiceURL string, logger *zap.Logger) *OrderClient {
	return &OrderClient{
		baseURL: orderServiceURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		logger: logger,
	}
}

// CreateOrderRequest holds the payload for creating an order in order-service.
type CreateOrderRequest struct {
	TenantID    int64  `json:"tenant_id"`
	UserID      int64  `json:"user_id"`
	OrderType   string `json:"order_type"`   // "cruise"
	TotalCents  int64  `json:"total_cents"`
	Description string `json:"description"`
	SubOrderID  int64  `json:"sub_order_id"` // cruise order ID
}

// CreateOrderResponse holds the response from order-service.
type CreateOrderResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		OrderID int64 `json:"order_id"`
	} `json:"data"`
}

// CreateMainOrder creates a main order in order-service and returns the order ID.
func (c *OrderClient) CreateMainOrder(ctx context.Context, tenantID, userID int64, cruiseOrderID int64, totalCents int64, description string) (int64, error) {
	req := CreateOrderRequest{
		TenantID:    tenantID,
		UserID:      userID,
		OrderType:   "cruise",
		TotalCents:  totalCents,
		Description: description,
		SubOrderID:  cruiseOrderID,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return 0, fmt.Errorf("marshal create order request: %w", err)
	}

	url := fmt.Sprintf("%s/api/v1/orders", c.baseURL)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, fmt.Errorf("create HTTP request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		c.logger.Error("order-service call failed", zap.Error(err), zap.String("url", url))
		return 0, fmt.Errorf("order-service call failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		c.logger.Error("order-service returned error",
			zap.Int("status", resp.StatusCode),
			zap.String("body", string(respBody)),
		)
		return 0, fmt.Errorf("order-service returned %d: %s", resp.StatusCode, string(respBody))
	}

	var result CreateOrderResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return 0, fmt.Errorf("unmarshal order response: %w", err)
	}

	c.logger.Info("main order created",
		zap.Int64("order_id", result.Data.OrderID),
		zap.Int64("cruise_order_id", cruiseOrderID),
	)
	return result.Data.OrderID, nil
}

// LinkSubOrderRequest holds the payload for linking a cruise sub-order to a main order.
type LinkSubOrderRequest struct {
	MainOrderID  int64 `json:"main_order_id"`
	SubOrderID   int64 `json:"sub_order_id"`
	SubOrderType string `json:"sub_order_type"` // "cruise"
}

// LinkCruiseToMainOrder links a cruise sub-order to a main order in order-service.
func (c *OrderClient) LinkCruiseToMainOrder(ctx context.Context, cruiseOrderID, mainOrderID int64) error {
	req := LinkSubOrderRequest{
		MainOrderID:  mainOrderID,
		SubOrderID:   cruiseOrderID,
		SubOrderType: "cruise",
	}

	body, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("marshal link request: %w", err)
	}

	url := fmt.Sprintf("%s/api/v1/orders/%d/sub-orders", c.baseURL, mainOrderID)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create HTTP request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		c.logger.Error("link sub-order call failed", zap.Error(err))
		return fmt.Errorf("order-service link call failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("order-service returned %d: %s", resp.StatusCode, string(respBody))
	}

	c.logger.Info("cruise order linked to main order",
		zap.Int64("cruise_order_id", cruiseOrderID),
		zap.Int64("main_order_id", mainOrderID),
	)
	return nil
}
