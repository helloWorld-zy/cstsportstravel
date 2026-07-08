// Package handler provides HTTP handlers for the Payment domain.
package handler

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	ordermodel "github.com/travel-booking/server/internal/order/model"
	orderrepo "github.com/travel-booking/server/internal/order/repository"
	paymentservice "github.com/travel-booking/server/internal/payment/service"
)

// OverdueHandler handles overdue balance payment processing.
type OverdueHandler struct {
	overdueSvc *paymentservice.OverdueService
	orderRepo  *orderrepo.OrderRepository
	logger     *zap.Logger
}

// NewOverdueHandler creates a new OverdueHandler.
func NewOverdueHandler(overdueSvc *paymentservice.OverdueService, orderRepo *orderrepo.OrderRepository, logger *zap.Logger) *OverdueHandler {
	return &OverdueHandler{
		overdueSvc: overdueSvc,
		orderRepo:  orderRepo,
		logger:     logger,
	}
}

// ProcessOverdueRequest is the request body for processing an overdue order.
type ProcessOverdueRequest struct {
	OrderID int64 `json:"order_id" binding:"required"`
}

// ProcessOverdue handles POST /api/v1/admin/payments/overdue/process.
func (h *OverdueHandler) ProcessOverdue(c *gin.Context) {
	var req ProcessOverdueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	tenantID := middleware.GetTenantID(c)
	order, err := h.orderRepo.FindByIDBasic(c.Request.Context(), tenantID, req.OrderID)
	if err != nil {
		response.NotFound(c, "order not found")
		return
	}
	if order.OrderStatus != ordermodel.OrderStatusPendingBalance {
		response.BadRequest(c, "order is not in pending_balance status")
		return
	}

	result, err := h.overdueSvc.ProcessOverdue(c.Request.Context(), tenantID, order)
	if err != nil {
		h.logger.Error("process overdue failed", zap.Int64("order_id", req.OrderID), zap.Error(err))
		response.ServerError(c, "process overdue failed")
		return
	}

	response.OK(c, result)
}
