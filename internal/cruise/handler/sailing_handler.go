package handler

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/cruise/repository"
	"github.com/travel-booking/server/internal/cruise/service"
)

// SailingHandler handles HTTP requests for sailing management.
type SailingHandler struct {
	svc    *service.SailingService
	logger *zap.Logger
}

// NewSailingHandler creates a new SailingHandler.
func NewSailingHandler(svc *service.SailingService, logger *zap.Logger) *SailingHandler {
	return &SailingHandler{svc: svc, logger: logger}
}

// CreateSailing handles POST /api/v1/admin/sailings.
func (h *SailingHandler) CreateSailing(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	var req service.CreateSailingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	sailing, err := h.svc.Create(tenantID, req)
	if err != nil {
		h.logger.Error("failed to create sailing", zap.Error(err))
		response.ServerError(c, "failed to create sailing: "+err.Error())
		return
	}

	response.OK(c, gin.H{"id": sailing.ID})
}

// ListSailings handles GET /api/v1/admin/sailings.
func (h *SailingHandler) ListSailings(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	filter := repository.SailingFilter{
		Status:   c.Query("status"),
		Page:     page,
		PageSize: pageSize,
	}

	if shipIDStr := c.Query("cruise_ship_id"); shipIDStr != "" {
		shipID, err := strconv.ParseInt(shipIDStr, 10, 64)
		if err == nil {
			filter.CruiseShipID = shipID
		}
	}

	if fromStr := c.Query("departure_date_from"); fromStr != "" {
		if t, err := time.Parse("2006-01-02", fromStr); err == nil {
			filter.DepartureDateFrom = &t
		}
	}
	if toStr := c.Query("departure_date_to"); toStr != "" {
		if t, err := time.Parse("2006-01-02", toStr); err == nil {
			filter.DepartureDateTo = &t
		}
	}

	sailings, total, err := h.svc.List(tenantID, filter)
	if err != nil {
		h.logger.Error("failed to list sailings", zap.Error(err))
		response.ServerError(c, "failed to list sailings")
		return
	}

	response.OK(c, gin.H{
		"items":     sailings,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetSailing handles GET /api/v1/admin/sailings/:id.
func (h *SailingHandler) GetSailing(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid sailing id")
		return
	}

	sailing, err := h.svc.Get(tenantID, id)
	if err != nil {
		response.NotFound(c, "sailing not found")
		return
	}

	response.OK(c, sailing)
}

// UpdateSailing handles PUT /api/v1/admin/sailings/:id.
func (h *SailingHandler) UpdateSailing(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid sailing id")
		return
	}

	var req service.UpdateSailingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	sailing, err := h.svc.Update(tenantID, id, req)
	if err != nil {
		h.logger.Error("failed to update sailing", zap.Error(err))
		response.ServerError(c, "failed to update sailing")
		return
	}

	response.OK(c, sailing)
}

// TransitionSailingStatus handles POST /api/v1/admin/sailings/:id/transition.
func (h *SailingHandler) TransitionSailingStatus(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid sailing id")
		return
	}

	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	if err := h.svc.TransitionStatus(tenantID, id, req.Status); err != nil {
		h.logger.Error("failed to transition sailing status", zap.Error(err))
		response.BusinessError(c, response.CodeBusiness, err.Error())
		return
	}

	response.OKMessage(c, "sailing status transitioned to "+req.Status)
}

// ReplacePortsOfCall handles PUT /api/v1/admin/sailings/:id/ports.
func (h *SailingHandler) ReplacePortsOfCall(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid sailing id")
		return
	}

	var req []service.CreatePortOfCallRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	if err := h.svc.ReplacePortsOfCall(tenantID, id, req); err != nil {
		h.logger.Error("failed to replace ports of call", zap.Error(err))
		response.ServerError(c, "failed to replace ports of call")
		return
	}

	response.OKMessage(c, "ports of call replaced")
}

// GetPortsOfCall handles GET /api/v1/admin/sailings/:id/ports.
func (h *SailingHandler) GetPortsOfCall(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid sailing id")
		return
	}

	ports, err := h.svc.GetPortsOfCall(tenantID, id)
	if err != nil {
		h.logger.Error("failed to get ports of call", zap.Error(err))
		response.ServerError(c, "failed to get ports of call")
		return
	}

	response.OK(c, ports)
}

// FromTemplate handles POST /api/v1/admin/sailings/from-template.
func (h *SailingHandler) FromTemplate(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	var req service.FromTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	sailings, err := h.svc.FromTemplate(tenantID, req)
	if err != nil {
		h.logger.Error("failed to generate sailings from template", zap.Error(err))
		response.ServerError(c, "failed to generate sailings: "+err.Error())
		return
	}

	response.OK(c, gin.H{
		"created": len(sailings),
		"sailings": sailings,
	})
}
