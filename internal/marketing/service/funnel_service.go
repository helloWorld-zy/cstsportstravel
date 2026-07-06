// Package service implements business logic for the analytics module.
package service

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/marketing/event"
	"github.com/travel-booking/server/internal/marketing/domain"
	"github.com/redis/go-redis/v9"
)

// FunnelStage represents a stage in the conversion funnel.
type FunnelStage struct {
	Name  string  `json:"name"`
	Count int64   `json:"count"`
	Rate  float64 `json:"rate"`
}

// FunnelResponse is the response for the funnel API.
type FunnelResponse struct {
	Stages []FunnelStage `json:"stages"`
}

// ChannelFunnel represents funnel data for a specific channel.
type ChannelFunnel struct {
	Channel string        `json:"channel"`
	Stages  []FunnelStage `json:"stages"`
}

// FunnelService provides conversion funnel data.
type FunnelService struct {
	rdb    *redis.Client
	logger *zap.Logger
}

// NewFunnelService creates a new FunnelService.
func NewFunnelService(rdb *redis.Client, logger *zap.Logger) *FunnelService {
	return &FunnelService{rdb: rdb, logger: logger}
}

// GetFunnel returns the conversion funnel data for a date range.
// Funnel stages: exposure → click → view_detail → order → payment → trip_done
func (fs *FunnelService) GetFunnel(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time, channel, productType string) (*FunnelResponse, error) {
	stageOrder := []string{
		event.FunnelExposure,
		event.FunnelClick,
		event.FunnelViewDetail,
		event.FunnelOrder,
		event.FunnelPayment,
		event.FunnelTripDone,
	}
	stageNames := map[string]string{
		event.FunnelExposure:   "曝光",
		event.FunnelClick:      "点击",
		event.FunnelViewDetail: "浏览详情",
		event.FunnelOrder:      "下单",
		event.FunnelPayment:    "支付",
		event.FunnelTripDone:   "完成出行",
	}

	// Aggregate counts across date range
	counts := make(map[string]int64)
	for d := dateFrom; !d.After(dateTo); d = d.AddDate(0, 0, 1) {
		dateKey := d.Format("2006-01-02")
		var key string
		if channel != "" {
			key = fmt.Sprintf("analytics:funnel:ch:%d:%s:%s", tenantID, dateKey, channel)
		} else if productType != "" {
			key = fmt.Sprintf("analytics:funnel:pt:%d:%s:%s", tenantID, dateKey, productType)
		} else {
			key = fmt.Sprintf("analytics:funnel:%d:%s", tenantID, dateKey)
		}

		vals, err := fs.rdb.HGetAll(ctx, key).Result()
		if err != nil {
			fs.logger.Warn("failed to read funnel data from Redis",
				zap.String("key", key),
				zap.Error(err),
			)
			continue
		}
		for _, stage := range stageOrder {
			if v, ok := vals[stage]; ok {
				var n int64
				fmt.Sscanf(v, "%d", &n)
				counts[stage] += n
			}
		}
	}

	// Build funnel stages with conversion rates
	stages := make([]FunnelStage, len(stageOrder))
	var prevCount int64
	for i, stage := range stageOrder {
		count := counts[stage]
		var rate float64
		if i == 0 {
			rate = 1.0
		} else if prevCount > 0 {
			rate = float64(count) / float64(prevCount)
		}
		stages[i] = FunnelStage{
			Name:  stageNames[stage],
			Count: count,
			Rate:  rate,
		}
		prevCount = count
	}

	return &FunnelResponse{Stages: stages}, nil
}

// GetChannelFunnel returns funnel data broken down by channel.
func (fs *FunnelService) GetChannelFunnel(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time) ([]ChannelFunnel, error) {
	channels := []string{"官网", "小程序", "OTA分销"}
	var result []ChannelFunnel

	for _, ch := range channels {
		resp, err := fs.GetFunnel(ctx, tenantID, dateFrom, dateTo, ch, "")
		if err != nil {
			fs.logger.Warn("failed to get channel funnel",
				zap.String("channel", ch),
				zap.Error(err),
			)
			continue
		}
		result = append(result, ChannelFunnel{
			Channel: ch,
			Stages:  resp.Stages,
		})
	}

	return result, nil
}

// GetChannelTraffic returns channel traffic analysis.
func (fs *FunnelService) GetChannelTraffic(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time) ([]domain.SalesByDimension, error) {
	type ChannelMetrics struct {
		Channel    string
		OrderCount int
		GMVCents   int64
	}

	var metrics []ChannelMetrics
	// Query from analytics_daily_sales grouped by channel
	// Since we track channel in the funnel Redis keys, we aggregate from there
	channels := []string{"官网", "小程序", "OTA分销"}
	for _, ch := range channels {
		var totalOrders int
		var totalGMV int64
		for d := dateFrom; !d.After(dateTo); d = d.AddDate(0, 0, 1) {
			dateKey := d.Format("2006-01-02")
			key := fmt.Sprintf("analytics:sales:ch:%d:%s:%s", tenantID, dateKey, ch)
			vals, err := fs.rdb.HGetAll(ctx, key).Result()
			if err != nil {
				continue
			}
			var orders int
			var gmv int64
			fmt.Sscanf(vals["order_count"], "%d", &orders)
			fmt.Sscanf(vals["gmv_cents"], "%d", &gmv)
			totalOrders += orders
			totalGMV += gmv
		}
		metrics = append(metrics, ChannelMetrics{
			Channel:    ch,
			OrderCount: totalOrders,
			GMVCents:   totalGMV,
		})
	}

	var result []domain.SalesByDimension
	for _, m := range metrics {
		result = append(result, domain.SalesByDimension{
			Dimension:  "channel",
			Label:      m.Channel,
			OrderCount: m.OrderCount,
			GMVCents:   m.GMVCents,
		})
	}
	return result, nil
}
