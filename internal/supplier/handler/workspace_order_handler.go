package handler

import (
	"context"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/order/model"
	"github.com/travel-booking/server/internal/shared/middleware"
)

// WorkspaceOrderRepository defines the order operations required by WorkspaceOrderHandler.
type WorkspaceOrderRepository interface {
	FindBySupplierID(ctx context.Context, tenantID, supplierID int64, status, startDate, endDate string, page, pageSize int) ([]model.MainOrder, int64, error)
	FindBySupplierIDAndID(ctx context.Context, tenantID, supplierID, id int64) (*model.MainOrder, error)
}

// WorkspaceOrderHandler handles supplier workspace order management requests.
type WorkspaceOrderHandler struct {
	repo   WorkspaceOrderRepository
	logger *zap.Logger
}

// NewWorkspaceOrderHandler creates a new WorkspaceOrderHandler.
func NewWorkspaceOrderHandler(repo WorkspaceOrderRepository, logger *zap.Logger) *WorkspaceOrderHandler {
	return &WorkspaceOrderHandler{repo: repo, logger: logger}
}

// ListOrders handles GET /api/v2/supplier/orders.
// Only returns orders belonging to the authenticated supplier (data isolation).
func (h *WorkspaceOrderHandler) ListOrders(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	supplierID := getSupplierID(c)
	status := c.DefaultQuery("status", "all")
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")
	page := parseIntDefault(c, "page", 1)
	pageSize := parseIntDefault(c, "pageSize", 20)

	items, total, err := h.repo.FindBySupplierID(c.Request.Context(), tenantID, supplierID, status, startDate, endDate, page, pageSize)
	if err != nil {
		h.logger.Error("list supplier orders failed", zap.Error(err))
		response.ServerError(c, "list orders failed")
		return
	}

	response.OK(c, gin.H{
		"items": items,
		"total": total,
	})
}

// OrderActionRequest represents an order confirm/reject request.
type OrderActionRequest struct {
	Action string `json:"action" binding:"required,oneof=confirm reject"`
	Reason string `json:"reason"`
}

// ConfirmOrder handles POST /api/v2/supplier/orders/:id/confirm.
func (h *WorkspaceOrderHandler) ConfirmOrder(c *gin.Context) {
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid order id")
		return
	}

	var req OrderActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	tenantID := middleware.GetTenantID(c)
	supplierID := getSupplierID(c)

	// Verify order belongs to supplier (data isolation).
	if _, err := h.repo.FindBySupplierIDAndID(c.Request.Context(), tenantID, supplierID, id); err != nil {
		response.Forbidden(c, "order not found or access denied")
		return
	}

	// TODO: implement confirm/reject business logic via order service.
	response.OK(c, gin.H{
		"message": "order " + req.Action + "ed",
	})
}

// GetOrderDetail handles GET /api/v2/supplier/orders/:id.
func (h *WorkspaceOrderHandler) GetOrderDetail(c *gin.Context) {
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid order id")
		return
	}

	tenantID := middleware.GetTenantID(c)
	supplierID := getSupplierID(c)

	order, err := h.repo.FindBySupplierIDAndID(c.Request.Context(), tenantID, supplierID, id)
	if err != nil {
		response.Forbidden(c, "order not found or access denied")
		return
	}

	response.OK(c, gin.H{
		"order": order,
	})
}
