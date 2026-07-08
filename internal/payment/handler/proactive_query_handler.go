// Package handler provides HTTP handlers for the Payment domain.
package handler

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	paymentrepo "github.com/travel-booking/server/internal/payment/repository"
	paymentservice "github.com/travel-booking/server/internal/payment/service"
)

// ProactiveQueryHandler handles proactive payment status queries.
type ProactiveQueryHandler struct {
	proactiveQuerySvc *paymentservice.ProactiveQueryService
	paymentRepo       *paymentrepo.PaymentRepository
	logger            *zap.Logger
}

// NewProactiveQueryHandler creates a new ProactiveQueryHandler.
func NewProactiveQueryHandler(proactiveQuerySvc *paymentservice.ProactiveQueryService, paymentRepo *paymentrepo.PaymentRepository, logger *zap.Logger) *ProactiveQueryHandler {
	return &ProactiveQueryHandler{
		proactiveQuerySvc: proactiveQuerySvc,
		paymentRepo:       paymentRepo,
		logger:            logger,
	}
}

// QueryPaymentStatusRequest is the request body for querying payment status.
type QueryPaymentStatusRequest struct {
	PaymentID int64 `json:"payment_id" binding:"required"`
}

// QueryPaymentStatus handles POST /api/v1/admin/payments/proactive-query.
func (h *ProactiveQueryHandler) QueryPaymentStatus(c *gin.Context) {
	var req QueryPaymentStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	tenantID := middleware.GetTenantID(c)
	ptx, err := h.paymentRepo.FindByID(c.Request.Context(), tenantID, req.PaymentID)
	if err != nil {
		response.NotFound(c, "payment not found")
		return
	}

	result, err := h.proactiveQuerySvc.QueryAndApply(c.Request.Context(), tenantID, ptx)
	if err != nil {
		h.logger.Error("proactive query failed", zap.Int64("payment_id", req.PaymentID), zap.Error(err))
		response.ServerError(c, "proactive query failed")
		return
	}

	response.OK(c, result)
}
