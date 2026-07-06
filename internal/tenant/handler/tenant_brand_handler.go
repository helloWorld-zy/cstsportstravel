package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/tenant/service"
)

// TenantBrandHandler handles HTTP requests for tenant brand configuration.
type TenantBrandHandler struct {
	svc    *service.TenantBrandService
	logger *zap.Logger
}

// NewTenantBrandHandler creates a new TenantBrandHandler.
func NewTenantBrandHandler(svc *service.TenantBrandService, logger *zap.Logger) *TenantBrandHandler {
	return &TenantBrandHandler{svc: svc, logger: logger}
}

// GetBrand handles GET /api/v1/platform/tenants/:id/brand.
func (h *TenantBrandHandler) GetBrand(c *gin.Context) {
	tenantID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid tenant id")
		return
	}

	brand, err := h.svc.GetByTenantID(tenantID)
	if err != nil {
		h.logger.Error("failed to get brand", zap.Error(err))
		response.ServerError(c, "failed to get brand config")
		return
	}

	response.OK(c, brand)
}

// GetMyBrand handles GET /api/v1/platform/tenant/brand (tenant admin).
func (h *TenantBrandHandler) GetMyBrand(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	brand, err := h.svc.GetByTenantID(tenantID)
	if err != nil {
		h.logger.Error("failed to get brand", zap.Error(err))
		response.ServerError(c, "failed to get brand config")
		return
	}

	response.OK(c, brand)
}

// UpdateBrand handles PUT /api/v1/platform/tenants/:id/brand.
func (h *TenantBrandHandler) UpdateBrand(c *gin.Context) {
	tenantID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid tenant id")
		return
	}
	operatorID := middleware.GetUserID(c)

	var req service.UpdateBrandRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	if err := h.svc.Update(tenantID, req, operatorID); err != nil {
		h.logger.Error("failed to update brand", zap.Error(err))
		response.ServerError(c, "failed to update brand config")
		return
	}

	response.OKMessage(c, "brand config updated")
}

// UpdateMyBrand handles PUT /api/v1/platform/tenant/brand (tenant admin).
func (h *TenantBrandHandler) UpdateMyBrand(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}
	operatorID := middleware.GetUserID(c)

	var req service.UpdateBrandRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	if err := h.svc.Update(tenantID, req, operatorID); err != nil {
		h.logger.Error("failed to update brand", zap.Error(err))
		response.ServerError(c, "failed to update brand config")
		return
	}

	response.OKMessage(c, "brand config updated")
}
