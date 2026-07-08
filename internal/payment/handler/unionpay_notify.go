// Package handler provides HTTP handlers for the Payment domain.
//
// This file implements UnionPay notification handling per FR-162:
//   - backUrl: confirmation basis (updates payment status)
//   - frontUrl: display-only reference (no status update)
//   - Signature verification (RSA-SHA256)
//   - Idempotency protection
package handler

import (
	"context"
	"net/http"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	ordermodel "github.com/travel-booking/server/internal/order/model"
	"github.com/travel-booking/server/internal/payment/gateway"
)

// paymentCallbackHandler is the subset of *paymentservice.PaymentService needed
// by UnionPayNotifyHandler. Declared as a narrow interface (rather than
// depending on the concrete type) so tests can substitute a mock without
// standing up a full PaymentService (DB + Redis + Alipay/Wechat clients).
type paymentCallbackHandler interface {
	HandleCallbackByPaymentNo(ctx context.Context, tenantID int64, paymentNo string, channelTradeNo string, success bool, notifiedAmountCents int64) (*ordermodel.MainOrder, error)
}

// UnionPayNotifyHandler handles UnionPay callback notifications.
// FR-162: backUrl is confirmation basis, frontUrl is display-only.
type UnionPayNotifyHandler struct {
	gw                *gateway.UnionPayGateway
	paymentService    paymentCallbackHandler
	commissionTrigger CommissionTrigger
	logger            *zap.Logger

	// Idempotency: track processed payment numbers
	mu        sync.RWMutex
	processed map[string]bool
}

// NewUnionPayNotifyHandler creates a new UnionPayNotifyHandler.
func NewUnionPayNotifyHandler(gw *gateway.UnionPayGateway, paymentService paymentCallbackHandler, logger *zap.Logger) *UnionPayNotifyHandler {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &UnionPayNotifyHandler{
		gw:             gw,
		paymentService: paymentService,
		logger:         logger,
		processed:      make(map[string]bool),
	}
}

// SetCommissionTrigger wires the distribution commission trigger (R041).
func (h *UnionPayNotifyHandler) SetCommissionTrigger(t CommissionTrigger) {
	h.commissionTrigger = t
}

// HandleBackNotification handles the UnionPay backUrl callback.
// This is the CONFIRMATION BASIS per FR-162.
// The handler verifies the signature, checks idempotency, and updates payment status.
func (h *UnionPayNotifyHandler) HandleBackNotification(c *gin.Context) {
	// Parse form data from UnionPay notification
	if err := c.Request.ParseForm(); err != nil {
		h.logger.Error("failed to parse unionpay notification", zap.Error(err))
		c.String(http.StatusBadRequest, "invalid request")
		return
	}

	params := make(map[string]string)
	for key, values := range c.Request.PostForm {
		if len(values) > 0 {
			params[key] = values[0]
		}
	}

	// Also check query parameters (some UnionPay versions use GET params)
	for key, values := range c.Request.URL.Query() {
		if _, exists := params[key]; !exists && len(values) > 0 {
			params[key] = values[0]
		}
	}

	orderID := params["orderId"]
	if orderID == "" {
		h.logger.Warn("unionpay notification missing orderId")
		c.String(http.StatusBadRequest, "missing orderId")
		return
	}

	// Verify signature (FR-162, R019: real RSA-SHA256 verification, fails closed)
	if !h.gw.VerifyNotification(params) {
		h.logger.Warn("unionpay notification signature verification failed",
			zap.String("order_id", orderID),
		)
		c.String(http.StatusForbidden, "signature verification failed")
		return
	}

	// Idempotency check
	h.mu.Lock()
	if h.processed[orderID] {
		h.mu.Unlock()
		h.logger.Info("unionpay notification already processed (idempotent)",
			zap.String("order_id", orderID),
		)
		c.String(http.StatusOK, "ok")
		return
	}
	h.processed[orderID] = true
	h.mu.Unlock()

	respCode := params["respCode"]
	txnAmt := params["txnAmt"]

	h.logger.Info("processing unionpay back notification",
		zap.String("order_id", orderID),
		zap.String("resp_code", respCode),
		zap.String("txn_amt", txnAmt),
	)

	// Process based on response code
	success := gateway.IsSuccessResponse(respCode)
	if h.paymentService != nil {
		// R023: txnAmt is already in fen (cents), matching our internal unit.
		var notifiedAmountCents int64
		if txnAmt != "" {
			if v, err := strconv.ParseInt(txnAmt, 10, 64); err == nil {
				notifiedAmountCents = v
			}
		}

		order, err := h.paymentService.HandleCallbackByPaymentNo(c.Request.Context(), middleware.GetTenantID(c), orderID, orderID, success, notifiedAmountCents)
		if err != nil {
			h.logger.Error("failed to update payment status",
				zap.String("order_id", orderID),
				zap.Error(err),
			)
			// Still return 200 to UnionPay to prevent retries
		} else 		if success && order != nil {
			h.triggerCommissionForOrder(c.Request.Context(), order)
		}
	}

	if success {
		h.logger.Info("unionpay payment confirmed", zap.String("order_id", orderID))
	} else {
		h.logger.Info("unionpay payment failed",
			zap.String("order_id", orderID),
			zap.String("resp_code", respCode),
		)
	}

	// Always return 200 to UnionPay (HTTP 200 = success acknowledgment)
	c.String(http.StatusOK, "ok")
}

// triggerCommissionForOrder is a best-effort, non-fatal hook (R041).
func (h *UnionPayNotifyHandler) triggerCommissionForOrder(ctx context.Context, order *ordermodel.MainOrder) {
	if h.commissionTrigger == nil || order == nil {
		return
	}
	if err := h.commissionTrigger.TriggerForOrder(ctx, order.TenantID, order.ID); err != nil {
		h.logger.Error("commission trigger failed", zap.Int64("order_id", order.ID), zap.Error(err))
	}
}

// HandleFrontNotification handles the UnionPay frontUrl callback.
// FR-162: This is DISPLAY-ONLY, does NOT update payment status.
// The frontUrl is used for user-facing page display only.
func (h *UnionPayNotifyHandler) HandleFrontNotification(c *gin.Context) {
	orderID := c.Query("orderId")
	respCode := c.Query("respCode")

	h.logger.Info("unionpay front notification received (display only)",
		zap.String("order_id", orderID),
		zap.String("resp_code", respCode),
	)

	// FR-162: frontUrl is display-only, do NOT update payment status
	// Return JSON for API consumers, HTML for browser redirect
	c.JSON(http.StatusOK, gin.H{
		"order_id":  orderID,
		"resp_code": respCode,
		"success":   gateway.IsSuccessResponse(respCode),
		"message":   "display only - use backUrl for confirmation",
	})
}
