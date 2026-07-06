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

// TenantAuditLogHandler handles HTTP requests for tenant audit logs.
type TenantAuditLogHandler struct {
	svc    *service.AuditLogService
	logger *zap.Logger
}

// NewTenantAuditLogHandler creates a new TenantAuditLogHandler.
func NewTenantAuditLogHandler(svc *service.AuditLogService, logger *zap.Logger) *TenantAuditLogHandler {
	return &TenantAuditLogHandler{svc: svc, logger: logger}
}

// GetAuditLogs handles GET /api/v1/platform/tenants/:id/audit-logs.
func (h *TenantAuditLogHandler) GetAuditLogs(c *gin.Context) {
	tenantID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid tenant id")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	filter := repository.AuditLogFilter{
		ActionType: c.Query("action_type"),
		DateFrom:   c.Query("date_from"),
		DateTo:     c.Query("date_to"),
		Page:       page,
		PageSize:   pageSize,
	}

	logs, total, err := h.svc.ListByTenant(tenantID, filter)
	if err != nil {
		h.logger.Error("failed to get audit logs", zap.Error(err))
		response.ServerError(c, "failed to get audit logs")
		return
	}

	response.OK(c, gin.H{
		"audit_logs": logs,
		"total":      total,
		"page":       page,
		"page_size":  pageSize,
	})
}

// GetMyAuditLogs handles GET /api/v1/platform/tenant/audit-logs (tenant admin).
func (h *TenantAuditLogHandler) GetMyAuditLogs(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	filter := repository.AuditLogFilter{
		ActionType: c.Query("action_type"),
		DateFrom:   c.Query("date_from"),
		DateTo:     c.Query("date_to"),
		Page:       page,
		PageSize:   pageSize,
	}

	logs, total, err := h.svc.ListByTenant(tenantID, filter)
	if err != nil {
		h.logger.Error("failed to get audit logs", zap.Error(err))
		response.ServerError(c, "failed to get audit logs")
		return
	}

	response.OK(c, gin.H{
		"audit_logs": logs,
		"total":      total,
		"page":       page,
		"page_size":  pageSize,
	})
}
