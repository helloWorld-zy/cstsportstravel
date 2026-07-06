package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/tenant/service"
)

// TenantQuotaHandler handles HTTP requests for tenant quota management.
type TenantQuotaHandler struct {
	svc    *service.TenantQuotaService
	logger *zap.Logger
}

// NewTenantQuotaHandler creates a new TenantQuotaHandler.
func NewTenantQuotaHandler(svc *service.TenantQuotaService, logger *zap.Logger) *TenantQuotaHandler {
	return &TenantQuotaHandler{svc: svc, logger: logger}
}

// GetQuotas handles GET /api/v1/platform/tenants/:id/quotas.
func (h *TenantQuotaHandler) GetQuotas(c *gin.Context) {
	tenantID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid tenant id")
		return
	}

	quotas, err := h.svc.GetQuotas(tenantID)
	if err != nil {
		h.logger.Error("failed to get quotas", zap.Error(err))
		response.ServerError(c, "failed to get quotas")
		return
	}

	response.OK(c, gin.H{"quotas": quotas})
}

// GetMyQuotas handles GET /api/v1/platform/tenant/quotas (tenant admin).
func (h *TenantQuotaHandler) GetMyQuotas(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	quotas, err := h.svc.GetQuotas(tenantID)
	if err != nil {
		h.logger.Error("failed to get quotas", zap.Error(err))
		response.ServerError(c, "failed to get quotas")
		return
	}

	response.OK(c, gin.H{"quotas": quotas})
}

// AdjustQuota handles PUT /api/v1/platform/tenants/:id/quotas/:type.
func (h *TenantQuotaHandler) AdjustQuota(c *gin.Context) {
	tenantID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid tenant id")
		return
	}
	quotaType := c.Param("type")
	operatorID := middleware.GetUserID(c)

	var req struct {
		MaxValue int64  `json:"max_value" binding:"required"`
		Reason   string `json:"reason" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	if err := h.svc.AdjustQuota(tenantID, quotaType, req.MaxValue, req.Reason, operatorID); err != nil {
		h.logger.Error("failed to adjust quota", zap.Error(err))
		response.ServerError(c, "failed to adjust quota")
		return
	}

	response.OKMessage(c, "quota adjusted")
}
