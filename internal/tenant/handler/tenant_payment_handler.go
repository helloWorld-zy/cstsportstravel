package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/tenant/service"
)

// TenantPaymentConfigHandler handles HTTP requests for tenant payment configuration.
type TenantPaymentConfigHandler struct {
	svc    *service.TenantPaymentConfigService
	logger *zap.Logger
}

// NewTenantPaymentConfigHandler creates a new TenantPaymentConfigHandler.
func NewTenantPaymentConfigHandler(svc *service.TenantPaymentConfigService, logger *zap.Logger) *TenantPaymentConfigHandler {
	return &TenantPaymentConfigHandler{svc: svc, logger: logger}
}

// GetPaymentConfigs handles GET /api/v1/platform/tenants/:id/payment-configs.
func (h *TenantPaymentConfigHandler) GetPaymentConfigs(c *gin.Context) {
	tenantID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid tenant id")
		return
	}

	configs, err := h.svc.GetByTenant(tenantID)
	if err != nil {
		h.logger.Error("failed to get payment configs", zap.Error(err))
		response.ServerError(c, "failed to get payment configs")
		return
	}

	response.OK(c, gin.H{"payment_configs": configs})
}

// GetMyPaymentConfigs handles GET /api/v1/platform/tenant/payment-configs (tenant admin).
func (h *TenantPaymentConfigHandler) GetMyPaymentConfigs(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	configs, err := h.svc.GetByTenant(tenantID)
	if err != nil {
		h.logger.Error("failed to get payment configs", zap.Error(err))
		response.ServerError(c, "failed to get payment configs")
		return
	}

	response.OK(c, gin.H{"payment_configs": configs})
}

// UpdatePaymentConfig handles PUT /api/v1/platform/tenants/:id/payment-configs/:channel.
func (h *TenantPaymentConfigHandler) UpdatePaymentConfig(c *gin.Context) {
	tenantID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid tenant id")
		return
	}
	channel := c.Param("channel")
	operatorID := middleware.GetUserID(c)

	var req service.UpdatePaymentConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	if err := h.svc.Update(tenantID, channel, req, operatorID); err != nil {
		h.logger.Error("failed to update payment config", zap.Error(err))
		response.ServerError(c, "failed to update payment config")
		return
	}

	response.OKMessage(c, "payment config updated, pending review")
}

// UpdateMyPaymentConfig handles PUT /api/v1/platform/tenant/payment-configs/:channel (tenant admin).
func (h *TenantPaymentConfigHandler) UpdateMyPaymentConfig(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}
	channel := c.Param("channel")
	operatorID := middleware.GetUserID(c)

	var req service.UpdatePaymentConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	if err := h.svc.Update(tenantID, channel, req, operatorID); err != nil {
		h.logger.Error("failed to update payment config", zap.Error(err))
		response.ServerError(c, "failed to update payment config")
		return
	}

	response.OKMessage(c, "payment config updated, pending review")
}

// ReviewPaymentConfig handles POST /api/v1/platform/tenants/:id/payment-configs/:channel/review.
func (h *TenantPaymentConfigHandler) ReviewPaymentConfig(c *gin.Context) {
	tenantID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid tenant id")
		return
	}
	channel := c.Param("channel")
	reviewerID := middleware.GetUserID(c)

	var req service.ReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	if err := h.svc.Review(tenantID, channel, req, reviewerID); err != nil {
		h.logger.Error("failed to review payment config", zap.Error(err))
		response.ServerError(c, "failed to review payment config")
		return
	}

	response.OKMessage(c, "payment config reviewed")
}
