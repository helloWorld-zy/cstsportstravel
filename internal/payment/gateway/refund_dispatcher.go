// Package gateway provides payment channel gateway adapters.
//
// This file implements a unified RefundGateway dispatcher that routes refund
// requests back to the original payment channel (Alipay, WeChat Pay, UnionPay).
package gateway

import (
	"context"
	"fmt"
	"time"
)

// AlipayRefunder is the subset of the Alipay service used for refunds.
type AlipayRefunder interface {
	Refund(outTradeNo, refundNo string, amountCents int64, reason string) (string, error)
}

// WechatRefunder is the subset of the WeChat Pay service used for refunds.
type WechatRefunder interface {
	Refund(outTradeNo, transactionID, refundNo string, amountCents, totalAmountCents int64, reason string) (string, error)
}

// UnionPayRefunder is the subset of the UnionPay gateway used for refunds.
type UnionPayRefunder interface {
	Refund(req *RefundRequest) (*RefundResult, error)
}

// RefundDispatcher routes refund requests to the correct channel adapter.
type RefundDispatcher struct {
	alipay  AlipayRefunder
	wechat  WechatRefunder
	unionpay UnionPayRefunder
}

// NewRefundDispatcher creates a new RefundDispatcher.
func NewRefundDispatcher(alipay AlipayRefunder, wechat WechatRefunder, unionpay UnionPayRefunder) *RefundDispatcher {
	return &RefundDispatcher{
		alipay:   alipay,
		wechat:   wechat,
		unionpay: unionpay,
	}
}

// Refund executes a refund through the original payment channel.
// channelTradeNo is the channel transaction id (e.g. WeChat transaction_id).
// totalAmountCents is the original payment amount.
func (d *RefundDispatcher) Refund(ctx context.Context, channel, paymentNo, channelTradeNo, refundNo string, amountCents, totalAmountCents int64, reason string) (string, error) {
	switch channel {
	case "alipay":
		if d.alipay == nil {
			return "", fmt.Errorf("alipay refund adapter not available")
		}
		return d.alipay.Refund(paymentNo, refundNo, amountCents, reason)
	case "wechat":
		if d.wechat == nil {
			return "", fmt.Errorf("wechat refund adapter not available")
		}
		return d.wechat.Refund(paymentNo, channelTradeNo, refundNo, amountCents, totalAmountCents, reason)
	case "unionpay":
		if d.unionpay == nil {
			return "", fmt.Errorf("unionpay refund adapter not available")
		}
		return d.refundUnionPay(paymentNo, channelTradeNo, refundNo, amountCents, reason)
	default:
		return "", fmt.Errorf("unsupported refund channel: %s", channel)
	}
}

// refundUnionPay dispatches to UnionPay cancel (same-day) or return (next-day).
func (d *RefundDispatcher) refundUnionPay(paymentNo, queryID, refundNo string, amountCents int64, reason string) (string, error) {
	// TODO: derive same-day from original txn time once real txn time is stored.
	isSameDay := IsSameDayTransaction("")

	req := &RefundRequest{
		OriginalPaymentNo: paymentNo,
		RefundNo:          refundNo,
		RefundAmount:      amountCents,
		IsSameDay:         isSameDay,
		QueryID:           queryID,
	}

	res, err := d.unionpay.Refund(req)
	if err != nil {
		return "", fmt.Errorf("unionpay refund: %w", err)
	}
	if res.Status != "success" && res.Status != "pending" {
		return "", fmt.Errorf("unionpay refund rejected, status: %s", res.Status)
	}

	if res.ChannelRefundNo == "" {
		// Fall back to a synthetic id when the adapter is in stub mode.
		return fmt.Sprintf("UP%s%d", refundNo, time.Now().Unix()), nil
	}
	return res.ChannelRefundNo, nil
}
