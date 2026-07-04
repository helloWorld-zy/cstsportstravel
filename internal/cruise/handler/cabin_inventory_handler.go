package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/cruise/service"
)

// CabinInventoryHandler handles HTTP requests for cabin inventory management.
type CabinInventoryHandler struct {
	svc    *service.CabinInventoryService
	logger *zap.Logger
}

// NewCabinInventoryHandler creates a new CabinInventoryHandler.
func NewCabinInventoryHandler(svc *service.CabinInventoryService, logger *zap.Logger) *CabinInventoryHandler {
	return &CabinInventoryHandler{svc: svc, logger: logger}
}

// CreateInventory handles POST /api/v1/admin/cabin-inventory.
func (h *CabinInventoryHandler) CreateInventory(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	var req service.CreateInventoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	inv, err := h.svc.Create(tenantID, req)
	if err != nil {
		h.logger.Error("failed to create inventory", zap.Error(err))
		response.ServerError(c, "failed to create inventory: "+err.Error())
		return
	}

	response.OK(c, gin.H{"id": inv.ID})
}

// ListInventory handles GET /api/v1/admin/cabin-inventory.
// Returns all inventory records for a sailing.
func (h *CabinInventoryHandler) ListInventory(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	sailingID, err := parseID(c, "sailing_id")
	if err != nil {
		// Try query param
		sailingIDStr := c.Query("sailing_id")
		if sailingIDStr == "" {
			response.BadRequest(c, "sailing_id is required")
			return
		}
		sailingID, err = parseIDFromStr(sailingIDStr)
		if err != nil {
			response.BadRequest(c, "invalid sailing_id")
			return
		}
	}

	invs, err := h.svc.ListBySailing(tenantID, sailingID)
	if err != nil {
		h.logger.Error("failed to list inventory", zap.Error(err))
		response.ServerError(c, "failed to list inventory")
		return
	}

	response.OK(c, invs)
}

// UpdateInventory handles PUT /api/v1/admin/cabin-inventory/:sailing_id/:category_id.
func (h *CabinInventoryHandler) UpdateInventory(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	sailingID, err := parseID(c, "sailing_id")
	if err != nil {
		response.BadRequest(c, "invalid sailing_id")
		return
	}

	categoryID, err := parseID(c, "category_id")
	if err != nil {
		response.BadRequest(c, "invalid category_id")
		return
	}

	var req service.UpdateInventoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	inv, err := h.svc.Update(tenantID, sailingID, categoryID, req)
	if err != nil {
		h.logger.Error("failed to update inventory", zap.Error(err))
		response.ServerError(c, "failed to update inventory: "+err.Error())
		return
	}

	response.OK(c, inv)
}

// ReserveInventory handles POST /api/v1/admin/cabin-inventory/reserve.
// Reserves cabin inventory with atomic Redis operations.
func (h *CabinInventoryHandler) ReserveInventory(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	var req service.ReserveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	payload, err := h.svc.Reserve(c.Request.Context(), tenantID, req)
	if err != nil {
		h.logger.Error("failed to reserve inventory", zap.Error(err))
		response.BusinessError(c, response.CodeStockEmpty, err.Error())
		return
	}

	// Schedule 30-minute auto-release
	if err := h.svc.ScheduleRelease(payload); err != nil {
		h.logger.Warn("failed to schedule release (non-critical)", zap.Error(err))
	}

	response.OK(c, gin.H{
		"reserved":    true,
		"release_after_seconds": 1800,
	})
}

// ReleaseInventory handles POST /api/v1/admin/cabin-inventory/release.
// Releases reserved inventory (e.g., on order cancellation).
func (h *CabinInventoryHandler) ReleaseInventory(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	var req struct {
		SailingID       int64 `json:"sailing_id" binding:"required"`
		CabinCategoryID int64 `json:"cabin_category_id" binding:"required"`
		Count           int64 `json:"count" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	if err := h.svc.Release(c.Request.Context(), tenantID, req.SailingID, req.CabinCategoryID, req.Count); err != nil {
		h.logger.Error("failed to release inventory", zap.Error(err))
		response.ServerError(c, "failed to release inventory")
		return
	}

	response.OKMessage(c, "inventory released")
}

// parseIDFromStr parses an int64 from a string.
func parseIDFromStr(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}
