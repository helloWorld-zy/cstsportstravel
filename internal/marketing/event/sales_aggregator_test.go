package event

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"
)

func setupTestRedis(t *testing.T) (*miniredis.Miniredis, *redis.Client) {
	s := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: s.Addr()})
	t.Cleanup(func() {
		_ = rdb.Close()
		s.Close()
	})
	return s, rdb
}

func TestSalesAggregator_HandleEvent(t *testing.T) {
	_, rdb := setupTestRedis(t)
	agg := NewSalesAggregator(rdb, zaptest.NewLogger(t))
	ctx := context.Background()

	err := agg.HandleEvent(ctx, &SalesEvent{
		EventType:   EventOrderCreated,
		TenantID:    1,
		OrderID:     100,
		ProductType: "cruise",
		Channel:     "web",
		AmountCents: 50000,
		UserID:      10,
		Timestamp:   time.Now().Unix(),
	})
	require.NoError(t, err)

	dateKey := time.Now().UTC().Format("2006-01-02")
	metrics, err := agg.GetRealTimeMetrics(ctx, 1, dateKey)
	require.NoError(t, err)
	require.Equal(t, "1", metrics["order_count"])
	require.Equal(t, "50000", metrics["gmv_cents"])
}

func TestFunnelTracker_HandleFunnelEvent(t *testing.T) {
	_, rdb := setupTestRedis(t)
	ft := NewFunnelTracker(rdb, zaptest.NewLogger(t))
	ctx := context.Background()

	err := ft.HandleFunnelEvent(ctx, &FunnelEvent{
		EventType:   FunnelOrder,
		TenantID:    1,
		Channel:     "web",
		ProductType: "cruise",
		UserID:      10,
		Timestamp:   time.Now().Unix(),
	})
	require.NoError(t, err)

	dateKey := time.Now().UTC().Format("2006-01-02")
	key := "analytics:funnel:1:" + dateKey
	val, err := rdb.HGet(ctx, key, FunnelOrder).Result()
	require.NoError(t, err)
	require.Equal(t, "1", val)
}
