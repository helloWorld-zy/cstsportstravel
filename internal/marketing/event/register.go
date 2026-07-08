// Package event handles NATS event subscriptions for the analytics module.
package event

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"

	sharedevent "github.com/travel-booking/server/internal/shared/event"
	sharednats "github.com/travel-booking/server/internal/shared/nats"
)

// RegisterAnalyticsHandlers registers NATS subscribers that drive the sales
// aggregator and conversion funnel tracker. The handlers accept both raw
// SalesEvent/FunnelEvent payloads and the shared Envelope format used by the
// rest of the platform.
func RegisterAnalyticsHandlers(client *sharednats.Client, agg *SalesAggregator, ft *FunnelTracker, logger *zap.Logger) error {
	if err := client.EnsureStream("ORDER_EVENTS", []string{"order.>"}); err != nil {
		return fmt.Errorf("ensure order events stream: %w", err)
	}
	if err := client.EnsureStream("PAYMENT_EVENTS", []string{"payment.>"}); err != nil {
		return fmt.Errorf("ensure payment events stream: %w", err)
	}

	subs := []struct {
		subject string
		durable string
		handler func([]byte) error
	}{
		{sharednats.SubjectOrderCreated, "marketing-sales-order-created", makeSalesHandler(agg, logger, sharednats.SubjectOrderCreated)},
		{sharednats.SubjectOrderPaid, "marketing-sales-order-paid", makeSalesHandler(agg, logger, sharednats.SubjectOrderPaid)},
		{sharednats.SubjectOrderRefunded, "marketing-sales-order-refunded", makeSalesHandler(agg, logger, sharednats.SubjectOrderRefunded)},
		{sharednats.SubjectOrderCancelled, "marketing-sales-order-cancelled", makeSalesHandler(agg, logger, sharednats.SubjectOrderCancelled)},
		{sharednats.SubjectPaymentCompleted, "marketing-sales-payment-completed", makeSalesHandler(agg, logger, sharednats.SubjectPaymentCompleted)},
		{sharednats.SubjectOrderCreated, "marketing-funnel-order-created", makeFunnelHandler(ft, logger, FunnelOrder)},
		{sharednats.SubjectOrderPaid, "marketing-funnel-order-paid", makeFunnelHandler(ft, logger, FunnelPayment)},
		{sharednats.SubjectPaymentCompleted, "marketing-funnel-payment-completed", makeFunnelHandler(ft, logger, FunnelPayment)},
	}

	for _, s := range subs {
		if _, err := client.Subscribe(s.subject, s.durable, s.handler); err != nil {
			return fmt.Errorf("subscribe to %s: %w", s.subject, err)
		}
	}
	return nil
}

func makeSalesHandler(agg *SalesAggregator, logger *zap.Logger, subject string) func([]byte) error {
	return func(data []byte) error {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		evt, err := parseSalesEvent(data, subject)
		if err != nil {
			logger.Warn("failed to parse sales event", zap.String("subject", subject), zap.Error(err))
			return fmt.Errorf("parse sales event: %w", err)
		}
		return agg.HandleEvent(ctx, evt)
	}
}

func parseSalesEvent(data []byte, subject string) (*SalesEvent, error) {
	if evt, err := ParseEvent(data); err == nil {
		return evt, nil
	}

	env, err := sharedevent.UnmarshalEnvelope(data)
	if err != nil {
		return nil, fmt.Errorf("event is neither raw SalesEvent nor Envelope: %w", err)
	}

	var evt SalesEvent
	if err := json.Unmarshal(env.Payload, &evt); err != nil {
		return nil, fmt.Errorf("unmarshal envelope payload: %w", err)
	}
	if evt.EventType == "" {
		evt.EventType = normalizeEventType(subject)
	}
	if evt.Timestamp == 0 {
		evt.Timestamp = env.Timestamp.Unix()
	}
	return &evt, nil
}

func normalizeEventType(subject string) string {
	switch subject {
	case sharednats.SubjectOrderCreated:
		return EventOrderCreated
	case sharednats.SubjectOrderPaid:
		return EventOrderPaid
	case sharednats.SubjectOrderRefunded:
		return EventOrderRefunded
	case sharednats.SubjectOrderCancelled:
		return EventOrderCanceled
	case sharednats.SubjectPaymentCompleted:
		return EventPaymentSuccess
	}
	return subject
}

func makeFunnelHandler(ft *FunnelTracker, logger *zap.Logger, step string) func([]byte) error {
	return func(data []byte) error {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		evt, err := parseFunnelEvent(data, step)
		if err != nil {
			logger.Warn("failed to parse funnel event", zap.String("step", step), zap.Error(err))
			return fmt.Errorf("parse funnel event: %w", err)
		}
		return ft.HandleFunnelEvent(ctx, evt)
	}
}

func parseFunnelEvent(data []byte, step string) (*FunnelEvent, error) {
	if evt, err := ParseFunnelEvent(data); err == nil {
		return evt, nil
	}

	env, err := sharedevent.UnmarshalEnvelope(data)
	if err != nil {
		return nil, fmt.Errorf("event is neither raw FunnelEvent nor Envelope: %w", err)
	}

	var evt FunnelEvent
	if err := json.Unmarshal(env.Payload, &evt); err != nil {
		return nil, fmt.Errorf("unmarshal funnel payload: %w", err)
	}
	if evt.EventType == "" {
		evt.EventType = step
	}
	if evt.Timestamp == 0 {
		evt.Timestamp = env.Timestamp.Unix()
	}
	return &evt, nil
}
