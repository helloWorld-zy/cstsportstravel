// Package handler provides HTTP handlers for the Payment domain.
package handler

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	paymentservice "github.com/travel-booking/server/internal/payment/service"
)

// ReconciliationHandler handles payment reconciliation requests.
type ReconciliationHandler struct {
	reconciliationSvc *paymentservice.ReconciliationService
	logger            *zap.Logger
}

// NewReconciliationHandler creates a new ReconciliationHandler.
func NewReconciliationHandler(reconciliationSvc *paymentservice.ReconciliationService, logger *zap.Logger) *ReconciliationHandler {
	return &ReconciliationHandler{
		reconciliationSvc: reconciliationSvc,
		logger:            logger,
	}
}

// RunReconciliationRequest is the request body for running reconciliation.
type RunReconciliationRequest struct {
	Date    string `json:"date" binding:"required"`    // YYYY-MM-DD
	Channel string `json:"channel"`                  // alipay/wechat/unionpay, empty = unionpay
}

// RunReconciliation handles POST /api/v1/admin/payments/reconciliation/run.
func (h *ReconciliationHandler) RunReconciliation(c *gin.Context) {
	var req RunReconciliationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	tenantID := middleware.GetTenantID(c)
	result, err := h.reconciliationSvc.RunReconciliation(c.Request.Context(), tenantID, paymentservice.ReconcileInput{
		Date:    req.Date,
		Channel: req.Channel,
	})
	if err != nil {
		h.logger.Error("reconciliation failed", zap.String("date", req.Date), zap.String("channel", req.Channel), zap.Error(err))
		response.ServerError(c, "reconciliation failed")
		return
	}

	response.OK(c, result)
}
