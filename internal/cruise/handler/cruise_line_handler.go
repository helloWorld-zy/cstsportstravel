// Package handler provides HTTP handlers for the Cruise domain.
package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/cruise/repository"
	"github.com/travel-booking/server/internal/cruise/service"
)

// CruiseLineHandler handles HTTP requests for cruise line management.
type CruiseLineHandler struct {
	svc    *service.CruiseLineService
	logger *zap.Logger
}

// NewCruiseLineHandler creates a new CruiseLineHandler.
func NewCruiseLineHandler(svc *service.CruiseLineService, logger *zap.Logger) *CruiseLineHandler {
	return &CruiseLineHandler{svc: svc, logger: logger}
}

// CreateCruiseLine handles POST /api/v1/admin/cruise-lines.
func (h *CruiseLineHandler) CreateCruiseLine(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	var req service.CreateCruiseLineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	cl, err := h.svc.Create(tenantID, req)
	if err != nil {
		h.logger.Error("failed to create cruise line", zap.Error(err))
		response.ServerError(c, "failed to create cruise line")
		return
	}

	response.OK(c, gin.H{"id": cl.ID})
}

// ListCruiseLines handles GET /api/v1/admin/cruise-lines.
func (h *CruiseLineHandler) ListCruiseLines(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	filter := repository.CruiseLineFilter{
		Status:   c.Query("status"),
		Keyword:  c.Query("keyword"),
		Page:     page,
		PageSize: pageSize,
	}

	cruiseLines, total, err := h.svc.List(tenantID, filter)
	if err != nil {
		h.logger.Error("failed to list cruise lines", zap.Error(err))
		response.ServerError(c, "failed to list cruise lines")
		return
	}

	response.OK(c, gin.H{
		"items": cruiseLines,
		"total": total,
		"page":  page,
		"page_size": pageSize,
	})
}

// GetCruiseLine handles GET /api/v1/admin/cruise-lines/:id.
func (h *CruiseLineHandler) GetCruiseLine(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid cruise line id")
		return
	}

	cl, err := h.svc.Get(tenantID, id)
	if err != nil {
		response.NotFound(c, "cruise line not found")
		return
	}

	response.OK(c, cl)
}

// UpdateCruiseLine handles PUT /api/v1/admin/cruise-lines/:id.
func (h *CruiseLineHandler) UpdateCruiseLine(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid cruise line id")
		return
	}

	var req service.UpdateCruiseLineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	cl, err := h.svc.Update(tenantID, id, req)
	if err != nil {
		h.logger.Error("failed to update cruise line", zap.Error(err))
		response.ServerError(c, "failed to update cruise line")
		return
	}

	response.OK(c, cl)
}

// DeleteCruiseLine handles DELETE /api/v1/admin/cruise-lines/:id.
// Performs soft delete by setting status to disabled.
func (h *CruiseLineHandler) DeleteCruiseLine(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid cruise line id")
		return
	}

	if err := h.svc.Disable(tenantID, id); err != nil {
		h.logger.Error("failed to disable cruise line", zap.Error(err))
		response.ServerError(c, "failed to disable cruise line")
		return
	}

	response.OKMessage(c, "cruise line disabled")
}

// parseID extracts an int64 path parameter.
func parseID(c *gin.Context, param string) (int64, error) {
	return strconv.ParseInt(c.Param(param), 10, 64)
}
