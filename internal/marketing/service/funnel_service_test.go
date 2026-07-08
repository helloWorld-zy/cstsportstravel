package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/marketing/event"
)

func setupFunnelService(t *testing.T) (*FunnelService, *miniredis.Miniredis, *redis.Client) {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	svc := NewFunnelService(rdb, zap.NewNop())
	return svc, mr, rdb
}

func funnelKey(tenantID int64, date string, stage string) string {
	return fmt.Sprintf("analytics:funnel:%d:%s", tenantID, date)
}

func TestFunnelService_GetFunnel(t *testing.T) {
	svc, _, rdb := setupFunnelService(t)
	ctx := context.Background()
	date := time.Now().Format("2006-01-02")

	key := funnelKey(1, date, "")
	require.NoError(t, rdb.HSet(ctx, key, event.FunnelExposure, "1000").Err())
	require.NoError(t, rdb.HSet(ctx, key, event.FunnelClick, "300").Err())
	require.NoError(t, rdb.HSet(ctx, key, event.FunnelViewDetail, "150").Err())
	require.NoError(t, rdb.HSet(ctx, key, event.FunnelOrder, "30").Err())
	require.NoError(t, rdb.HSet(ctx, key, event.FunnelPayment, "20").Err())
	require.NoError(t, rdb.HSet(ctx, key, event.FunnelTripDone, "15").Err())

	from, _ := time.Parse("2006-01-02", date)
	resp, err := svc.GetFunnel(ctx, 1, from, from, "", "")
	require.NoError(t, err)
	require.Len(t, resp.Stages, 6)

	assert.Equal(t, "曝光", resp.Stages[0].Name)
	assert.Equal(t, int64(1000), resp.Stages[0].Count)
	assert.Equal(t, 1.0, resp.Stages[0].Rate)

	assert.Equal(t, "支付", resp.Stages[4].Name)
	assert.Equal(t, int64(20), resp.Stages[4].Count)
	assert.True(t, resp.Stages[4].Rate > 0, "conversion rate should be non-zero")
}

func TestFunnelService_GetChannelFunnel(t *testing.T) {
	svc, _, rdb := setupFunnelService(t)
	ctx := context.Background()
	date := time.Now().Format("2006-01-02")

	channels := []string{"官网", "小程序", "OTA分销"}
	for _, ch := range channels {
		key := fmt.Sprintf("analytics:funnel:ch:%d:%s:%s", 1, date, ch)
		require.NoError(t, rdb.HSet(ctx, key, event.FunnelExposure, "100").Err())
		require.NoError(t, rdb.HSet(ctx, key, event.FunnelPayment, "10").Err())
	}

	from, _ := time.Parse("2006-01-02", date)
	result, err := svc.GetChannelFunnel(ctx, 1, from, from)
	require.NoError(t, err)
	require.Len(t, result, 3)

	for _, ch := range result {
		assert.NotEmpty(t, ch.Channel)
		require.NotEmpty(t, ch.Stages)
		var found bool
		for _, s := range ch.Stages {
			if s.Name == "支付" {
				assert.Equal(t, int64(10), s.Count)
				found = true
			}
		}
		assert.True(t, found, "payment stage should be present")
	}
}

func TestFunnelService_GetChannelTraffic(t *testing.T) {
	svc, _, rdb := setupFunnelService(t)
	ctx := context.Background()
	date := time.Now().Format("2006-01-02")

	channels := []string{"官网", "小程序", "OTA分销"}
	for _, ch := range channels {
		key := fmt.Sprintf("analytics:sales:ch:%d:%s:%s", 1, date, ch)
		require.NoError(t, rdb.HSet(ctx, key, "order_count", "5").Err())
		require.NoError(t, rdb.HSet(ctx, key, "gmv_cents", "50000").Err())
	}

	from, _ := time.Parse("2006-01-02", date)
	result, err := svc.GetChannelTraffic(ctx, 1, from, from)
	require.NoError(t, err)
	require.Len(t, result, 3)

	var totalGMV int64
	for _, r := range result {
		assert.Equal(t, "channel", r.Dimension)
		assert.NotEmpty(t, r.Label)
		assert.Equal(t, 5, r.OrderCount)
		assert.Equal(t, int64(50000), r.GMVCents)
		totalGMV += r.GMVCents
	}
	assert.Equal(t, int64(150000), totalGMV)
}
