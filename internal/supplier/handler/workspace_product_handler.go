package handler

import (
	"context"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/product/model"
	"github.com/travel-booking/server/internal/shared/middleware"
)

// WorkspaceProductRepository defines the product operations required by WorkspaceProductHandler.
type WorkspaceProductRepository interface {
	FindBySupplierID(ctx context.Context, tenantID, supplierID int64, status, keyword string, page, pageSize int) ([]model.Product, int64, error)
	FindBySupplierIDAndID(ctx context.Context, tenantID, supplierID, id int64) (*model.Product, error)
}

// WorkspaceProductHandler handles supplier workspace product management requests.
type WorkspaceProductHandler struct {
	repo   WorkspaceProductRepository
	logger *zap.Logger
}

// NewWorkspaceProductHandler creates a new WorkspaceProductHandler.
func NewWorkspaceProductHandler(repo WorkspaceProductRepository, logger *zap.Logger) *WorkspaceProductHandler {
	return &WorkspaceProductHandler{repo: repo, logger: logger}
}

// ListProducts handles GET /api/v2/supplier/products.
func (h *WorkspaceProductHandler) ListProducts(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	supplierID := getSupplierID(c)
	status := c.DefaultQuery("status", "all")
	keyword := c.DefaultQuery("keyword", "")
	page := parseIntDefault(c, "page", 1)
	pageSize := parseIntDefault(c, "pageSize", 20)

	items, total, err := h.repo.FindBySupplierID(c.Request.Context(), tenantID, supplierID, status, keyword, page, pageSize)
	if err != nil {
		h.logger.Error("list supplier products failed", zap.Error(err))
		response.ServerError(c, "list products failed")
		return
	}

	response.OK(c, gin.H{
		"items": items,
		"total": total,
	})
}

// CreateProductRequest represents a product creation request.
type CreateProductRequest struct {
	ProductName      string  `json:"productName" binding:"required"`
	ProductType      string  `json:"productType" binding:"required"`
	DestinationID    int64   `json:"destinationId" binding:"required"`
	Days             int     `json:"days" binding:"required"`
	Nights           int     `json:"nights"`
	DepartureCityIDs []int   `json:"departureCityIds"`
	MinGroupSize     int     `json:"minGroupSize"`
	MaxGroupSize     int     `json:"maxGroupSize"`
	ProductLevel     string  `json:"productLevel"`
	FeeIncluded      string  `json:"feeIncluded"`
	FeeExcluded      string  `json:"feeExcluded"`
	BookingNotice    string  `json:"bookingNotice"`
}

// CreateProduct handles POST /api/v2/supplier/products.
func (h *WorkspaceProductHandler) CreateProduct(c *gin.Context) {
	var req CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	_ = middleware.GetTenantID(c)
	_ = getSupplierID(c)

	// TODO: create product with supplier_id association and status "pending_review".
	response.OK(c, gin.H{
		"message": "product created, pending review",
	})
}

// UpdateProduct handles PUT /api/v2/supplier/products/:id.
func (h *WorkspaceProductHandler) UpdateProduct(c *gin.Context) {
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid product id")
		return
	}

	tenantID := middleware.GetTenantID(c)
	supplierID := getSupplierID(c)

	if _, err := h.repo.FindBySupplierIDAndID(c.Request.Context(), tenantID, supplierID, id); err != nil {
		response.Forbidden(c, "product not found or access denied")
		return
	}

	// TODO: update product; if key fields changed, set status to "change_pending_review".
	response.OK(c, gin.H{
		"message": "product updated",
	})
}

// ToggleProductStatus handles POST /api/v2/supplier/products/:id/toggle.
func (h *WorkspaceProductHandler) ToggleProductStatus(c *gin.Context) {
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid product id")
		return
	}

	tenantID := middleware.GetTenantID(c)
	supplierID := getSupplierID(c)

	if _, err := h.repo.FindBySupplierIDAndID(c.Request.Context(), tenantID, supplierID, id); err != nil {
		response.Forbidden(c, "product not found or access denied")
		return
	}

	// TODO: toggle product active/inactive status.
	response.OK(c, gin.H{
		"message": "product status toggled",
	})
}

// GetProduct handles GET /api/v2/supplier/products/:id.
func (h *WorkspaceProductHandler) GetProduct(c *gin.Context) {
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid product id")
		return
	}

	tenantID := middleware.GetTenantID(c)
	supplierID := getSupplierID(c)

	product, err := h.repo.FindBySupplierIDAndID(c.Request.Context(), tenantID, supplierID, id)
	if err != nil {
		response.Forbidden(c, "product not found or access denied")
		return
	}

	response.OK(c, gin.H{
		"product": product,
	})
}
