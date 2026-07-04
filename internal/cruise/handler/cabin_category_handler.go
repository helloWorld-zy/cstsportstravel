package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/cruise/service"
)

// CabinCategoryHandler handles HTTP requests for cabin category management.
type CabinCategoryHandler struct {
	svc    *service.CabinCategoryService
	logger *zap.Logger
}

// NewCabinCategoryHandler creates a new CabinCategoryHandler.
func NewCabinCategoryHandler(svc *service.CabinCategoryService, logger *zap.Logger) *CabinCategoryHandler {
	return &CabinCategoryHandler{svc: svc, logger: logger}
}

// CreateCabinCategory handles POST /api/v1/admin/cabin-categories.
func (h *CabinCategoryHandler) CreateCabinCategory(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	var req service.CreateCabinCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	cc, err := h.svc.Create(tenantID, req)
	if err != nil {
		h.logger.Error("failed to create cabin category", zap.Error(err))
		response.ServerError(c, "failed to create cabin category")
		return
	}

	response.OK(c, gin.H{"id": cc.ID})
}

// ListCabinCategories handles GET /api/v1/admin/cabin-categories.
func (h *CabinCategoryHandler) ListCabinCategories(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	shipIDStr := c.Query("cruise_ship_id")
	if shipIDStr == "" {
		response.BadRequest(c, "cruise_ship_id query parameter is required")
		return
	}
	shipID, err := strconv.ParseInt(shipIDStr, 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid cruise_ship_id")
		return
	}

	categories, err := h.svc.ListByShip(tenantID, shipID)
	if err != nil {
		h.logger.Error("failed to list cabin categories", zap.Error(err))
		response.ServerError(c, "failed to list cabin categories")
		return
	}

	response.OK(c, gin.H{"items": categories})
}

// GetCabinCategory handles GET /api/v1/admin/cabin-categories/:id.
func (h *CabinCategoryHandler) GetCabinCategory(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid cabin category id")
		return
	}

	cc, err := h.svc.Get(tenantID, id)
	if err != nil {
		response.NotFound(c, "cabin category not found")
		return
	}

	response.OK(c, cc)
}

// UpdateCabinCategory handles PUT /api/v1/admin/cabin-categories/:id.
func (h *CabinCategoryHandler) UpdateCabinCategory(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid cabin category id")
		return
	}

	var req service.UpdateCabinCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	cc, err := h.svc.Update(tenantID, id, req)
	if err != nil {
		h.logger.Error("failed to update cabin category", zap.Error(err))
		response.ServerError(c, "failed to update cabin category")
		return
	}

	response.OK(c, cc)
}

// DeleteCabinCategory handles DELETE /api/v1/admin/cabin-categories/:id.
func (h *CabinCategoryHandler) DeleteCabinCategory(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid cabin category id")
		return
	}

	if err := h.svc.Delete(tenantID, id); err != nil {
		h.logger.Error("failed to delete cabin category", zap.Error(err))
		response.ServerError(c, "failed to delete cabin category")
		return
	}

	response.OKMessage(c, "cabin category deleted")
}
