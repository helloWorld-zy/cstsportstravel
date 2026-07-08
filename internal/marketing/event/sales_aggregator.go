// Package event handles NATS event subscriptions for the analytics module.
package event

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// SalesEventType constants for order/payment/refund events.
const (
	EventOrderCreated  = "order.created"
	EventOrderPaid     = "order.paid"
	EventOrderRefunded = "order.refunded"
	EventOrderCanceled = "order.canceled"
	EventPaymentSuccess = "payment.success"
)

// SalesEvent represents an order/payment/refund event from NATS.
type SalesEvent struct {
	EventType     string  `json:"event_type"`
	TenantID      int64   `json:"tenant_id"`
	OrderID       int64   `json:"order_id"`
	ProductType   string  `json:"product_type"`
	DestinationID *int64  `json:"destination_id,omitempty"`
	SupplierID    *int64  `json:"supplier_id,omitempty"`
	AmountCents   int64   `json:"amount_cents"`
	PaidAmount    int64   `json:"paid_amount_cents"`
	RefundAmount  int64   `json:"refund_amount_cents"`
	Channel       string  `json:"channel"`
	UserID        int64   `json:"user_id"`
	Timestamp     int64   `json:"timestamp"`
}

// SalesAggregator subscribes to order/payment/refund events via NATS
// and aggregates real-time indicators in Redis Hash (5-minute delay).
type SalesAggregator struct {
	rdb    *redis.Client
	logger *zap.Logger
}

// NewSalesAggregator creates a new SalesAggregator.
func NewSalesAggregator(rdb *redis.Client, logger *zap.Logger) *SalesAggregator {
	return &SalesAggregator{
		rdb:    rdb,
		logger: logger,
	}
}

// HandleEvent processes a sales event and updates Redis aggregates.
func (a *SalesAggregator) HandleEvent(ctx context.Context, event *SalesEvent) error {
	if event == nil {
		return fmt.Errorf("nil event")
	}

	dateKey := time.Unix(event.Timestamp, 0).UTC().Format("2006-01-02")
	redisKey := fmt.Sprintf("analytics:sales:%d:%s", event.TenantID, dateKey)

	pipe := a.rdb.Pipeline()

	switch event.EventType {
	case EventOrderCreated:
		pipe.HIncrBy(ctx, redisKey, "order_count", 1)
		pipe.HIncrBy(ctx, redisKey, "gmv_cents", event.AmountCents)
		// Track by product type
		if event.ProductType != "" {
			ptKey := fmt.Sprintf("analytics:sales:pt:%d:%s:%s", event.TenantID, dateKey, event.ProductType)
			pipe.HIncrBy(ctx, ptKey, "order_count", 1)
			pipe.HIncrBy(ctx, ptKey, "gmv_cents", event.AmountCents)
		}
		// Track by channel
		if event.Channel != "" {
			chKey := fmt.Sprintf("analytics:sales:ch:%d:%s:%s", event.TenantID, dateKey, event.Channel)
			pipe.HIncrBy(ctx, chKey, "order_count", 1)
			pipe.HIncrBy(ctx, chKey, "gmv_cents", event.AmountCents)
		}

	case EventOrderPaid, EventPaymentSuccess:
		pipe.HIncrBy(ctx, redisKey, "paid_gmv_cents", event.PaidAmount)
		pipe.HIncrBy(ctx, redisKey, "paid_count", 1)

	case EventOrderRefunded:
		pipe.HIncrBy(ctx, redisKey, "refund_amount_cents", event.RefundAmount)
		pipe.HIncrBy(ctx, redisKey, "refund_count", 1)

	case EventOrderCanceled:
		pipe.HIncrBy(ctx, redisKey, "cancel_count", 1)

	default:
		a.logger.Debug("unknown sales event type", zap.String("type", event.EventType))
		return nil
	}

	// Set TTL to 48 hours (data moves to DB via T+1 batch)
	pipe.Expire(ctx, redisKey, 48*time.Hour)

	if _, err := pipe.Exec(ctx); err != nil {
		a.logger.Error("failed to update Redis sales aggregate",
			zap.String("key", redisKey),
			zap.String("event_type", event.EventType),
			zap.Error(err),
		)
		return fmt.Errorf("redis pipeline exec: %w", err)
	}

	a.logger.Debug("sales event aggregated",
		zap.String("event_type", event.EventType),
		zap.Int64("tenant_id", event.TenantID),
		zap.String("date", dateKey),
	)
	return nil
}

// ParseEvent parses a raw NATS message into a SalesEvent.
func ParseEvent(data []byte) (*SalesEvent, error) {
	var event SalesEvent
	if err := json.Unmarshal(data, &event); err != nil {
		return nil, fmt.Errorf("unmarshal sales event: %w", err)
	}
	return &event, nil
}

// GetRealTimeMetrics reads real-time metrics from Redis for a given tenant and date.
func (a *SalesAggregator) GetRealTimeMetrics(ctx context.Context, tenantID int64, date string) (map[string]string, error) {
	key := fmt.Sprintf("analytics:sales:%d:%s", tenantID, date)
	result, err := a.rdb.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("redis HGETALL %s: %w", key, err)
	}
	return result, nil
}

// FunnelEventType constants for funnel tracking.
const (
	FunnelExposure    = "exposure"
	FunnelClick       = "click"
	FunnelViewDetail  = "view_detail"
	FunnelOrder       = "order"
	FunnelPayment     = "payment"
	FunnelTripDone    = "trip_done"
)

// FunnelEvent represents a funnel tracking event.
type FunnelEvent struct {
	EventType   string `json:"event_type"`
	TenantID    int64  `json:"tenant_id"`
	Channel     string `json:"channel"`
	ProductType string `json:"product_type"`
	UserID      int64  `json:"user_id"`
	Timestamp   int64  `json:"timestamp"`
}

// FunnelTracker tracks conversion funnel events in Redis.
type FunnelTracker struct {
	rdb    *redis.Client
	logger *zap.Logger
}

// NewFunnelTracker creates a new FunnelTracker.
func NewFunnelTracker(rdb *redis.Client, logger *zap.Logger) *FunnelTracker {
	return &FunnelTracker{rdb: rdb, logger: logger}
}

// HandleFunnelEvent processes a funnel event and updates Redis counters.
func (ft *FunnelTracker) HandleFunnelEvent(ctx context.Context, event *FunnelEvent) error {
	if event == nil {
		return fmt.Errorf("nil funnel event")
	}

	dateKey := time.Unix(event.Timestamp, 0).UTC().Format("2006-01-02")
	// Overall funnel
	key := fmt.Sprintf("analytics:funnel:%d:%s", event.TenantID, dateKey)

	pipe := ft.rdb.Pipeline()
	pipe.HIncrBy(ctx, key, event.EventType, 1)
	pipe.Expire(ctx, key, 48*time.Hour)

	// Channel-specific funnel
	if event.Channel != "" {
		chKey := fmt.Sprintf("analytics:funnel:ch:%d:%s:%s", event.TenantID, dateKey, event.Channel)
		pipe.HIncrBy(ctx, chKey, event.EventType, 1)
		pipe.Expire(ctx, chKey, 48*time.Hour)
	}

	// Product-type-specific funnel
	if event.ProductType != "" {
		ptKey := fmt.Sprintf("analytics:funnel:pt:%d:%s:%s", event.TenantID, dateKey, event.ProductType)
		pipe.HIncrBy(ctx, ptKey, event.EventType, 1)
		pipe.Expire(ctx, ptKey, 48*time.Hour)
	}

	if _, err := pipe.Exec(ctx); err != nil {
		ft.logger.Error("failed to update Redis funnel aggregate",
			zap.String("event_type", event.EventType),
			zap.Error(err),
		)
		return fmt.Errorf("redis pipeline exec: %w", err)
	}

	return nil
}

// ParseFunnelEvent parses a raw NATS message into a FunnelEvent.
func ParseFunnelEvent(data []byte) (*FunnelEvent, error) {
	var event FunnelEvent
	if err := json.Unmarshal(data, &event); err != nil {
		return nil, fmt.Errorf("unmarshal funnel event: %w", err)
	}
	return &event, nil
}
