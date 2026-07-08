package event

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	sharedevent "github.com/travel-booking/server/internal/shared/event"
	sharednats "github.com/travel-booking/server/internal/shared/nats"
)

func TestParseSalesEvent_Raw(t *testing.T) {
	evt := &SalesEvent{
		EventType:   EventOrderPaid,
		TenantID:    1,
		OrderID:     10,
		PaidAmount:  25000,
		UserID:      5,
		Timestamp:   time.Now().Unix(),
	}
	data, err := json.Marshal(evt)
	require.NoError(t, err)

	parsed, err := parseSalesEvent(data, sharednats.SubjectOrderPaid)
	require.NoError(t, err)
	require.Equal(t, EventOrderPaid, parsed.EventType)
	require.Equal(t, int64(25000), parsed.PaidAmount)
}

func TestParseSalesEvent_Envelope(t *testing.T) {
	payload, err := json.Marshal(map[string]interface{}{
		"tenant_id":         2,
		"order_id":          20,
		"paid_amount_cents": 30000,
		"user_id":           7,
	})
	require.NoError(t, err)

	env, err := sharedevent.NewEnvelope(sharednats.SubjectPaymentCompleted, json.RawMessage(payload), "payment-service")
	require.NoError(t, err)
	data, err := env.Marshal()
	require.NoError(t, err)

	parsed, err := parseSalesEvent(data, sharednats.SubjectPaymentCompleted)
	require.NoError(t, err)
	require.Equal(t, EventPaymentSuccess, parsed.EventType)
	require.Equal(t, int64(2), parsed.TenantID)
	require.Equal(t, int64(30000), parsed.PaidAmount)
	require.NotZero(t, parsed.Timestamp)
}

func TestParseFunnelEvent_Raw(t *testing.T) {
	evt := &FunnelEvent{
		EventType: FunnelPayment,
		TenantID:  1,
		Channel:   "miniapp",
		UserID:    9,
		Timestamp: time.Now().Unix(),
	}
	data, err := json.Marshal(evt)
	require.NoError(t, err)

	parsed, err := parseFunnelEvent(data, FunnelPayment)
	require.NoError(t, err)
	require.Equal(t, FunnelPayment, parsed.EventType)
	require.Equal(t, "miniapp", parsed.Channel)
}

func TestParseFunnelEvent_Envelope(t *testing.T) {
	payload, err := json.Marshal(map[string]interface{}{
		"tenant_id": 3,
		"user_id":   8,
		"channel":   "web",
	})
	require.NoError(t, err)

	env, err := sharedevent.NewEnvelope(sharednats.SubjectOrderCreated, json.RawMessage(payload), "order-service")
	require.NoError(t, err)
	data, err := env.Marshal()
	require.NoError(t, err)

	parsed, err := parseFunnelEvent(data, FunnelOrder)
	require.NoError(t, err)
	require.Equal(t, FunnelOrder, parsed.EventType)
	require.Equal(t, int64(3), parsed.TenantID)
	require.NotZero(t, parsed.Timestamp)
}
