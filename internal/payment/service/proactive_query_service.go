// Package service provides business logic for the Payment domain.
//
// This file implements the payment status proactive query service per FR-168:
//   - All 3 channels: Alipay, WeChat, UnionPay
//   - Trigger after 30s if no callback received
//   - Retry every 60s up to max retries
package service

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	ordermodel "github.com/travel-booking/server/internal/order/model"
	orderrepo "github.com/travel-booking/server/internal/order/repository"
	paymentmodel "github.com/travel-booking/server/internal/payment/model"
	paymentrepo "github.com/travel-booking/server/internal/payment/repository"
)

// ChannelQuerier defines the interface for querying payment status from a channel.
type ChannelQuerier interface {
	QueryOrder(paymentNo string) (string, error)
}

// ProactiveQueryService handles proactive payment status queries.
// FR-168: Trigger after 30s, retry every 60s, all 3 channels.
type ProactiveQueryService struct {
	paymentRepo     *paymentrepo.PaymentRepository
	orderRepo       *orderrepo.OrderRepository
	alipayQuerier   ChannelQuerier
	wechatQuerier   ChannelQuerier
	unionpayQuerier ChannelQuerier
	triggerDelay    time.Duration
	retryInterval   time.Duration
	maxRetries      int
	logger          *zap.Logger
}

// NewProactiveQueryService creates a new ProactiveQueryService.
func NewProactiveQueryService(
	paymentRepo *paymentrepo.PaymentRepository,
	orderRepo *orderrepo.OrderRepository,
	alipay, wechat, unionpay ChannelQuerier,
	logger *zap.Logger,
) *ProactiveQueryService {
	if paymentRepo == nil {
		panic("paymentRepo is required")
	}
	if orderRepo == nil {
		panic("orderRepo is required")
	}
	if logger == nil {
		logger = zap.NewNop()
	}
	return &ProactiveQueryService{
		paymentRepo:     paymentRepo,
		orderRepo:       orderRepo,
		alipayQuerier:   alipay,
		wechatQuerier:   wechat,
		unionpayQuerier: unionpay,
		triggerDelay:    30 * time.Second,
		retryInterval:   60 * time.Second,
		maxRetries:      5,
		logger:          logger,
	}
}

// QueryResult holds the result of a proactive query.
type QueryResult struct {
	PaymentNo      string `json:"payment_no"`
	Channel        string `json:"channel"`
	Status         string `json:"status"`
	ChannelTradeNo string `json:"channel_trade_no,omitempty"`
	IsFinal        bool   `json:"is_final"`
}

// ShouldQuery checks if a payment should be proactively queried.
func (s *ProactiveQueryService) ShouldQuery(ptx *paymentmodel.PaymentTransaction) bool {
	if ptx.Status != paymentmodel.PaymentTxnStatusPaying && ptx.Status != paymentmodel.PaymentTxnStatusCreated {
		return false
	}
	return time.Since(ptx.CreatedAt) >= s.triggerDelay
}

// QueryPaymentStatus queries the payment status from the appropriate channel.
func (s *ProactiveQueryService) QueryPaymentStatus(ptx *paymentmodel.PaymentTransaction) (*QueryResult, error) {
	querier := s.getQuerier(ptx.Channel)
	if querier == nil {
		return nil, fmt.Errorf("no querier for channel: %s", ptx.Channel)
	}

	s.logger.Info("proactively querying payment status",
		zap.String("payment_no", ptx.PaymentNo),
		zap.String("channel", ptx.Channel),
	)

	channelStatus, err := querier.QueryOrder(ptx.PaymentNo)
	if err != nil {
		return nil, fmt.Errorf("query %s order: %w", ptx.Channel, err)
	}

	internalStatus := s.mapChannelStatus(ptx.Channel, channelStatus)
	isFinal := internalStatus == paymentmodel.PaymentTxnStatusPaid ||
		internalStatus == paymentmodel.PaymentTxnStatusFailed ||
		internalStatus == paymentmodel.PaymentTxnStatusClosed

	return &QueryResult{
		PaymentNo:      ptx.PaymentNo,
		Channel:        ptx.Channel,
		Status:         internalStatus,
		ChannelTradeNo: ptx.ChannelTradeNo,
		IsFinal:        isFinal,
	}, nil
}

// QueryAndApply queries the channel and persists the result.
func (s *ProactiveQueryService) QueryAndApply(ctx context.Context, tenantID int64, ptx *paymentmodel.PaymentTransaction) (*QueryResult, error) {
	result, err := s.QueryPaymentStatus(ptx)
	if err != nil {
		return nil, err
	}
	if err := s.ApplyQueryResult(ctx, tenantID, ptx, result); err != nil {
		return nil, err
	}
	return result, nil
}

// ApplyQueryResult updates payment_transaction and main_order based on the query result.
func (s *ProactiveQueryService) ApplyQueryResult(ctx context.Context, tenantID int64, ptx *paymentmodel.PaymentTransaction, result *QueryResult) error {
	if result == nil {
		return nil
	}
	if result.Status == ptx.Status {
		return nil
	}

	now := time.Now()
	switch result.Status {
	case paymentmodel.PaymentTxnStatusPaid:
		if err := s.paymentRepo.UpdateStatus(ctx, tenantID, ptx.ID, paymentmodel.PaymentTxnStatusPaid, map[string]interface{}{
			"channel_trade_no": result.ChannelTradeNo,
			"paid_at":          now,
		}); err != nil {
			return fmt.Errorf("update payment paid: %w", err)
		}
		order, err := s.orderRepo.FindByIDBasic(ctx, tenantID, ptx.OrderID)
		if err != nil {
			return fmt.Errorf("find order: %w", err)
		}
		if order.OrderStatus == ordermodel.OrderStatusPendingPay {
			if err := s.orderRepo.UpdateStatus(ctx, tenantID, order.ID,
				ordermodel.OrderStatusPendingPay, ordermodel.OrderStatusPaidFull,
				"system", nil, "proactive query payment success"); err != nil {
				return fmt.Errorf("update order paid: %w", err)
			}
		}
	case paymentmodel.PaymentTxnStatusFailed:
		if err := s.paymentRepo.UpdateStatus(ctx, tenantID, ptx.ID, paymentmodel.PaymentTxnStatusFailed, map[string]interface{}{
			"channel_trade_no": result.ChannelTradeNo,
		}); err != nil {
			return fmt.Errorf("update payment failed: %w", err)
		}
	case paymentmodel.PaymentTxnStatusClosed:
		if err := s.paymentRepo.UpdateStatus(ctx, tenantID, ptx.ID, paymentmodel.PaymentTxnStatusClosed, map[string]interface{}{
			"channel_trade_no": result.ChannelTradeNo,
		}); err != nil {
			return fmt.Errorf("update payment closed: %w", err)
		}
	}
	return nil
}

// getQuerier returns the appropriate channel querier.
func (s *ProactiveQueryService) getQuerier(channel string) ChannelQuerier {
	switch channel {
	case paymentmodel.ChannelAlipay:
		return s.alipayQuerier
	case paymentmodel.ChannelWechat:
		return s.wechatQuerier
	case paymentmodel.ChannelUnionPay:
		return s.unionpayQuerier
	default:
		return nil
	}
}

// mapChannelStatus maps channel-specific status to internal status.
func (s *ProactiveQueryService) mapChannelStatus(channel, channelStatus string) string {
	switch channel {
	case paymentmodel.ChannelAlipay:
		return mapAlipayStatus(channelStatus)
	case paymentmodel.ChannelWechat:
		return mapWechatStatus(channelStatus)
	case paymentmodel.ChannelUnionPay:
		return mapUnionPayStatus(channelStatus)
	default:
		return paymentmodel.PaymentTxnStatusPaying
	}
}

// mapAlipayStatus maps Alipay trade status to internal status.
func mapAlipayStatus(status string) string {
	switch status {
	case "TRADE_SUCCESS", "TRADE_FINISHED":
		return paymentmodel.PaymentTxnStatusPaid
	case "TRADE_CLOSED":
		return paymentmodel.PaymentTxnStatusClosed
	case "WAIT_BUYER_PAY":
		return paymentmodel.PaymentTxnStatusPaying
	default:
		return paymentmodel.PaymentTxnStatusPaying
	}
}

// mapWechatStatus maps WeChat trade state to internal status.
func mapWechatStatus(status string) string {
	switch status {
	case "SUCCESS":
		return paymentmodel.PaymentTxnStatusPaid
	case "CLOSED", "REVOKED", "PAYERROR":
		return paymentmodel.PaymentTxnStatusFailed
	case "NOTPAY", "USERPAYING":
		return paymentmodel.PaymentTxnStatusPaying
	default:
		return paymentmodel.PaymentTxnStatusPaying
	}
}

// mapUnionPayStatus maps UnionPay response code to internal status.
func mapUnionPayStatus(respCode string) string {
	switch respCode {
	case "00":
		return paymentmodel.PaymentTxnStatusPaid
	case "A6":
		return paymentmodel.PaymentTxnStatusPaying
	default:
		return paymentmodel.PaymentTxnStatusFailed
	}
}
