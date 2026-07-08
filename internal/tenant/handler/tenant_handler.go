// Package handler provides HTTP handlers for the Tenant domain.
package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/tenant/repository"
	"github.com/travel-booking/server/internal/tenant/service"
)

// TenantHandler handles HTTP requests for tenant lifecycle management.
type TenantHandler struct {
	svc    *service.TenantLifecycleService
	logger *zap.Logger
}

// NewTenantHandler creates a new TenantHandler.
func NewTenantHandler(svc *service.TenantLifecycleService, logger *zap.Logger) *TenantHandler {
	return &TenantHandler{svc: svc, logger: logger}
}

// CreateTenant handles POST /api/v1/platform/tenants.
func (h *TenantHandler) CreateTenant(c *gin.Context) {
	operatorID := middleware.GetUserID(c)

	var req service.CreateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	tenant, err := h.svc.Create(req, operatorID)
	if err != nil {
		h.logger.Error("failed to create tenant", zap.Error(err))
		response.ServerError(c, "failed to create tenant")
		return
	}

	response.Created(c, gin.H{
		"id":               tenant.ID,
		"status":           tenant.Status,
		"estimated_ready_at": tenant.CreatedAt.Add(5 * 60e9).Format("2006-01-02T15:04:05Z"),
	})
}

// ListTenants handles GET /api/v1/platform/tenants.
func (h *TenantHandler) ListTenants(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	filter := repository.TenantFilter{
		Status:   c.Query("status"),
		PlanType: c.Query("plan_type"),
		Keyword:  c.Query("keyword"),
		Page:     page,
		PageSize: pageSize,
	}

	tenants, total, err := h.svc.List(filter)
	if err != nil {
		h.logger.Error("failed to list tenants", zap.Error(err))
		response.ServerError(c, "failed to list tenants")
		return
	}

	response.OK(c, gin.H{
		"tenants": tenants,
		"total":   total,
		"page":    page,
		"page_size": pageSize,
	})
}

// GetTenant handles GET /api/v1/platform/tenants/:id.
func (h *TenantHandler) GetTenant(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid tenant id")
		return
	}

	tenant, err := h.svc.GetByID(id)
	if err != nil {
		response.NotFound(c, "tenant not found")
		return
	}

	response.OK(c, tenant)
}

// UpdateTenant handles PUT /api/v1/platform/tenants/:id.
func (h *TenantHandler) UpdateTenant(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid tenant id")
		return
	}
	operatorID := middleware.GetUserID(c)

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	if err := h.svc.Update(id, updates, operatorID); err != nil {
		h.logger.Error("failed to update tenant", zap.Error(err))
		response.ServerError(c, "failed to update tenant")
		return
	}

	response.OKMessage(c, "tenant updated")
}

// ChangeStatus handles POST /api/v1/platform/tenants/:id/status.
func (h *TenantHandler) ChangeStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid tenant id")
		return
	}
	operatorID := middleware.GetUserID(c)

	var req service.StatusChangeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	if err := h.svc.ChangeStatus(id, req, operatorID); err != nil {
		h.logger.Error("failed to change tenant status", zap.Error(err))
		response.ServerError(c, "failed to change tenant status")
		return
	}

	response.OKMessage(c, "tenant status changed")
}

// Renew handles POST /api/v1/platform/tenants/:id/renew.
func (h *TenantHandler) Renew(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid tenant id")
		return
	}
	operatorID := middleware.GetUserID(c)

	var req struct {
		EffectiveUntil string  `json:"effective_until" binding:"required"`
		PlanType       *string `json:"plan_type"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	if err := h.svc.Renew(id, req.EffectiveUntil, req.PlanType, operatorID); err != nil {
		h.logger.Error("failed to renew tenant", zap.Error(err))
		response.ServerError(c, "failed to renew tenant")
		return
	}

	response.OKMessage(c, "tenant renewed")
}

// RetryInit handles POST /api/v1/platform/tenants/:id/retry-init.
func (h *TenantHandler) RetryInit(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid tenant id")
		return
	}

	tenant, err := h.svc.RetryInit(id)
	if err != nil {
		h.logger.Error("failed to retry tenant initialization", zap.Error(err))
		response.ServerError(c, "failed to retry tenant initialization")
		return
	}

	response.OK(c, gin.H{
		"id":     tenant.ID,
		"status": tenant.Status,
	})
}
