// Package handler provides HTTP handlers for the Payment domain.
package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	paymentservice "github.com/travel-booking/server/internal/payment/service"
)

// CommissionTrigger calculates and persists distribution commission for an
// order once its payment has succeeded (R041). Implemented by
// internal/distribution/service.CommissionTriggerService; declared here as a
// narrow interface so the payment domain does not import the distribution
// domain directly. A nil CommissionTrigger is valid and simply skips the step.
type CommissionTrigger interface {
	TriggerForOrder(ctx context.Context, tenantID, orderID int64) error
}

// PaymentHandler handles HTTP requests for payments.
type PaymentHandler struct {
	paymentService    *paymentservice.PaymentService
	alipaySvc         *paymentservice.AlipayService
	wechatSvc         *paymentservice.WechatPayService
	commissionTrigger CommissionTrigger
	logger            *zap.Logger
}

// NewPaymentHandler creates a new PaymentHandler.
func NewPaymentHandler(
	paymentService *paymentservice.PaymentService,
	alipaySvc *paymentservice.AlipayService,
	wechatSvc *paymentservice.WechatPayService,
	logger *zap.Logger,
) *PaymentHandler {
	return &PaymentHandler{
		paymentService: paymentService,
		alipaySvc:      alipaySvc,
		wechatSvc:      wechatSvc,
		logger:         logger,
	}
}

// SetCommissionTrigger wires the distribution commission trigger (R041).
// Optional: left nil, order payments simply won't trigger commission
// calculation (e.g. if the distribution module is disabled for a deployment).
func (h *PaymentHandler) SetCommissionTrigger(t CommissionTrigger) {
	h.commissionTrigger = t
}

// triggerCommission is a best-effort, non-fatal hook called after a payment is
// confirmed. Errors are logged but never surfaced to the payment channel,
// since the payment itself has already succeeded.
func (h *PaymentHandler) triggerCommission(ctx context.Context, tenantID, orderID int64) {
	if h.commissionTrigger == nil || orderID == 0 {
		return
	}
	if err := h.commissionTrigger.TriggerForOrder(ctx, tenantID, orderID); err != nil {
		h.logger.Error("commission trigger failed", zap.Int64("order_id", orderID), zap.Error(err))
	}
}

// CreatePayment handles POST /api/v1/payments/create.
func (h *PaymentHandler) CreatePayment(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "authentication required")
		return
	}

	var req paymentservice.CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	result, err := h.paymentService.CreatePayment(c.Request.Context(), middleware.GetTenantID(c), userID, req)
	if err != nil {
		h.handlePaymentError(c, err)
		return
	}

	response.OK(c, result)
}

// GetPaymentStatus handles GET /api/v1/payments/:id/status.
func (h *PaymentHandler) GetPaymentStatus(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "authentication required")
		return
	}

	paymentID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid payment id")
		return
	}

	result, err := h.paymentService.GetPaymentStatus(c.Request.Context(), middleware.GetTenantID(c), userID, paymentID)
	if err != nil {
		h.handlePaymentError(c, err)
		return
	}

	response.OK(c, result)
}

// AlipayNotify handles POST /api/v1/payments/notify/alipay.
// Called by Alipay servers, not by the frontend.
func (h *PaymentHandler) AlipayNotify(c *gin.Context) {
	// Parse form data
	if err := c.Request.ParseForm(); err != nil {
		c.String(http.StatusBadRequest, "fail")
		return
	}

	// Verify signature
	params := make(map[string]string)
	for k, v := range c.Request.PostForm {
		if len(v) > 0 {
			params[k] = v[0]
		}
	}

	if !h.alipaySvc.VerifyNotification(params) {
		h.logger.Warn("alipay callback signature verification failed")
		c.String(http.StatusBadRequest, "fail")
		return
	}

	// Extract payment info
	outTradeNo := params["out_trade_no"]
	tradeNo := params["trade_no"]
	tradeStatus := params["trade_status"]

	h.logger.Info("alipay callback received",
		zap.String("out_trade_no", outTradeNo),
		zap.String("trade_no", tradeNo),
		zap.String("trade_status", tradeStatus),
	)

	if outTradeNo == "" {
		h.logger.Warn("alipay notification missing out_trade_no")
		c.String(http.StatusBadRequest, "fail")
		return
	}

	// Process payment result (R021: this must actually update payment/order status).
	success := tradeStatus == "TRADE_SUCCESS" || tradeStatus == "TRADE_FINISHED"

	// R023: cross-check the notified amount (yuan, decimal string) against the
	// payment's recorded amount (cents) before trusting the notification.
	var notifiedAmountCents int64
	if totalAmount := params["total_amount"]; totalAmount != "" {
		if yuan, err := strconv.ParseFloat(totalAmount, 64); err == nil {
			notifiedAmountCents = int64(yuan*100 + 0.5)
		}
	}

	order, err := h.paymentService.HandleCallbackByPaymentNo(c.Request.Context(), middleware.GetTenantID(c), outTradeNo, tradeNo, success, notifiedAmountCents)
	if err != nil {
		h.logger.Error("failed to process alipay callback",
			zap.String("out_trade_no", outTradeNo),
			zap.Error(err),
		)
		// Still ack with "success" for amount mismatches / not-found to avoid Alipay
		// retry storms on data that will never resolve; genuine transient DB errors
		// will be retried by Alipay because we return "fail" for those specifically
		// is intentionally NOT done here to avoid masking fraud attempts in logs/alerts.
		c.String(http.StatusOK, "success")
		return
	}
	if success && order != nil {
		h.triggerCommission(c.Request.Context(), order.TenantID, order.ID)
	}

	c.String(http.StatusOK, "success")
}

// WechatNotify handles POST /api/v1/payments/notify/wechat.
// Called by WeChat Pay servers, not by the frontend.
func (h *PaymentHandler) WechatNotify(c *gin.Context) {
	// R020: verify + decrypt using the real WeChat Pay V3 platform certificate.
	// This reads c.Request.Body itself; do not pre-read it elsewhere.
	transaction, err := h.wechatSvc.VerifyAndParseNotification(c.Request)
	if err != nil {
		h.logger.Warn("wechat callback signature verification failed", zap.Error(err))
		c.XML(http.StatusOK, gin.H{
			"return_code": "FAIL",
			"return_msg":  "signature verification failed",
		})
		return
	}

	var outTradeNo, transactionID, tradeState string
	if transaction.OutTradeNo != nil {
		outTradeNo = *transaction.OutTradeNo
	}
	if transaction.TransactionId != nil {
		transactionID = *transaction.TransactionId
	}
	if transaction.TradeState != nil {
		tradeState = *transaction.TradeState
	}

	h.logger.Info("wechat callback received",
		zap.String("out_trade_no", outTradeNo),
		zap.String("transaction_id", transactionID),
		zap.String("trade_state", tradeState),
	)

	if outTradeNo == "" {
		c.XML(http.StatusOK, gin.H{"return_code": "FAIL", "return_msg": "missing out_trade_no"})
		return
	}

	success := tradeState == "SUCCESS"

	// R023: cross-check notified amount (cents) against the recorded payment amount.
	var notifiedAmountCents int64
	if transaction.Amount != nil && transaction.Amount.Total != nil {
		notifiedAmountCents = *transaction.Amount.Total
	}

	order, err := h.paymentService.HandleCallbackByPaymentNo(c.Request.Context(), middleware.GetTenantID(c), outTradeNo, transactionID, success, notifiedAmountCents)
	if err != nil {
		h.logger.Error("failed to process wechat callback",
			zap.String("out_trade_no", outTradeNo),
			zap.Error(err),
		)
		c.XML(http.StatusOK, gin.H{"return_code": "SUCCESS", "return_msg": "OK"})
		return
	}
	if success && order != nil {
		h.triggerCommission(c.Request.Context(), order.TenantID, order.ID)
	}

	c.XML(http.StatusOK, gin.H{
		"return_code": "SUCCESS",
		"return_msg":  "OK",
	})
}

// CreateDepositPayment handles POST /api/v1/payments/deposit.
func (h *PaymentHandler) CreateDepositPayment(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "authentication required")
		return
	}

	var req paymentservice.CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	result, err := h.paymentService.CreatePayment(c.Request.Context(), middleware.GetTenantID(c), userID, req)
	if err != nil {
		h.handlePaymentError(c, err)
		return
	}

	response.OK(c, result)
}

// CreateBalancePayment handles POST /api/v1/payments/balance.
func (h *PaymentHandler) CreateBalancePayment(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "authentication required")
		return
	}

	var req paymentservice.CreateBalancePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	result, err := h.paymentService.CreateBalancePayment(c.Request.Context(), middleware.GetTenantID(c), userID, req)
	if err != nil {
		h.handlePaymentError(c, err)
		return
	}

	response.OK(c, result)
}

// QueryPayment handles POST /api/v1/payments/:id/query.
// CHK028: Actively queries the payment channel for transaction status.
func (h *PaymentHandler) QueryPayment(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "authentication required")
		return
	}

	paymentID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid payment id")
		return
	}

	// Get current payment status
	result, err := h.paymentService.GetPaymentStatus(c.Request.Context(), middleware.GetTenantID(c), userID, paymentID)
	if err != nil {
		h.handlePaymentError(c, err)
		return
	}

	// CHK028: If status is still pending, actively query the payment channel
	if result.Status == "created" || result.Status == "paying" {
		tradeStatus, queryErr := h.queryChannelStatus(result.Channel, result.PaymentNo)
		if queryErr != nil {
			h.logger.Warn("channel query failed",
				zap.String("channel", result.Channel),
				zap.String("payment_no", result.PaymentNo),
				zap.Error(queryErr),
			)
		} else if tradeStatus == "TRADE_SUCCESS" || tradeStatus == "TRADE_FINISHED" || tradeStatus == "SUCCESS" {
			// Channel says paid — process the callback
			if cbErr := h.paymentService.HandleCallback(c.Request.Context(), middleware.GetTenantID(c), paymentID, "CHANNEL_QUERY", true); cbErr != nil {
				h.logger.Error("failed to process channel query result", zap.Error(cbErr))
			} else {
				// Refresh status after processing
				result, _ = h.paymentService.GetPaymentStatus(c.Request.Context(), middleware.GetTenantID(c), userID, paymentID)
			}
		}
	}

	response.OK(c, result)
}

// queryChannelStatus queries the payment channel for the current trade status.
func (h *PaymentHandler) queryChannelStatus(channel, paymentNo string) (string, error) {
	switch channel {
	case "alipay":
		return h.alipaySvc.QueryOrder(paymentNo)
	case "wechat":
		return h.wechatSvc.QueryOrder(paymentNo)
	default:
		return "", fmt.Errorf("unsupported channel: %s", channel)
	}
}

// SimulateCallback handles POST /api/v1/test/payments/simulate-callback.
// Test-only endpoint to simulate a payment callback.
func (h *PaymentHandler) SimulateCallback(c *gin.Context) {
	var req struct {
		PaymentID     int64  `json:"payment_id" binding:"required"`
		Status        string `json:"status" binding:"required,oneof=paid failed"`
		ChannelTradeNo string `json:"channel_trade_no"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	if req.ChannelTradeNo == "" {
		req.ChannelTradeNo = "TEST_TRADE_001"
	}

	success := req.Status == "paid"
	err := h.paymentService.HandleCallback(c.Request.Context(), middleware.GetTenantID(c), req.PaymentID, req.ChannelTradeNo, success)
	if err != nil {
		h.handlePaymentError(c, err)
		return
	}

	response.OKMessage(c, "callback simulated")
}

// handlePaymentError maps payment service errors to HTTP responses.
func (h *PaymentHandler) handlePaymentError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, paymentservice.ErrPaymentNotFound):
		response.NotFound(c, "payment not found")
	case errors.Is(err, paymentservice.ErrOrderNotPayable):
		response.BadRequest(c, "order is not in pending_pay status")
	case errors.Is(err, paymentservice.ErrOrderNotInDepositState):
		response.BadRequest(c, "order is not eligible for deposit payment")
	case errors.Is(err, paymentservice.ErrOrderNotInBalanceState):
		response.BadRequest(c, "order is not eligible for balance payment")
	case errors.Is(err, paymentservice.ErrActivePaymentExists):
		response.BadRequest(c, "active payment already exists")
	case errors.Is(err, paymentservice.ErrDuplicateCallback):
		response.OKMessage(c, "already processed")
	default:
		h.logger.Error("payment operation failed", zap.Error(err))
		response.ServerError(c, "payment operation failed")
	}
}
