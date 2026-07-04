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

// CruiseShipHandler handles HTTP requests for cruise ship management.
type CruiseShipHandler struct {
	svc    *service.CruiseShipService
	logger *zap.Logger
}

// NewCruiseShipHandler creates a new CruiseShipHandler.
func NewCruiseShipHandler(svc *service.CruiseShipService, logger *zap.Logger) *CruiseShipHandler {
	return &CruiseShipHandler{svc: svc, logger: logger}
}

// CreateCruiseShip handles POST /api/v1/admin/cruise-ships.
func (h *CruiseShipHandler) CreateCruiseShip(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	var req service.CreateCruiseShipRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	ship, err := h.svc.Create(tenantID, req)
	if err != nil {
		h.logger.Error("failed to create cruise ship", zap.Error(err))
		response.ServerError(c, "failed to create cruise ship")
		return
	}

	response.OK(c, gin.H{"id": ship.ID})
}

// ListCruiseShips handles GET /api/v1/admin/cruise-ships.
func (h *CruiseShipHandler) ListCruiseShips(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	filter := repository.CruiseShipFilter{
		Status:   c.Query("status"),
		Keyword:  c.Query("keyword"),
		Page:     page,
		PageSize: pageSize,
	}

	if lineIDStr := c.Query("cruise_line_id"); lineIDStr != "" {
		lineID, err := strconv.ParseInt(lineIDStr, 10, 64)
		if err == nil {
			filter.CruiseLineID = &lineID
		}
	}

	ships, total, err := h.svc.List(tenantID, filter)
	if err != nil {
		h.logger.Error("failed to list cruise ships", zap.Error(err))
		response.ServerError(c, "failed to list cruise ships")
		return
	}

	response.OK(c, gin.H{
		"items": ships,
		"total": total,
		"page":  page,
		"page_size": pageSize,
	})
}

// GetCruiseShip handles GET /api/v1/admin/cruise-ships/:id.
func (h *CruiseShipHandler) GetCruiseShip(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid cruise ship id")
		return
	}

	ship, err := h.svc.Get(tenantID, id)
	if err != nil {
		response.NotFound(c, "cruise ship not found")
		return
	}

	response.OK(c, ship)
}

// UpdateCruiseShip handles PUT /api/v1/admin/cruise-ships/:id.
func (h *CruiseShipHandler) UpdateCruiseShip(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid cruise ship id")
		return
	}

	var req service.UpdateCruiseShipRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	ship, err := h.svc.Update(tenantID, id, req)
	if err != nil {
		h.logger.Error("failed to update cruise ship", zap.Error(err))
		response.ServerError(c, "failed to update cruise ship")
		return
	}

	response.OK(c, ship)
}

// UpdateCheckinConfig handles PUT /api/v1/admin/cruise-ships/:id/checkin-config.
func (h *CruiseShipHandler) UpdateCheckinConfig(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid cruise ship id")
		return
	}

	var req service.UpdateCheckinConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	if err := h.svc.UpdateCheckinConfig(tenantID, id, req); err != nil {
		h.logger.Error("failed to update checkin config", zap.Error(err))
		response.ServerError(c, "failed to update checkin config")
		return
	}

	response.OKMessage(c, "checkin config updated")
}

// UpdateProfile handles PUT /api/v1/admin/cruise-ships/:id/profile.
// Updates only the profile display fields, independent from basic CRUD.
func (h *CruiseShipHandler) UpdateProfile(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid cruise ship id")
		return
	}

	var req service.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	if err := h.svc.UpdateProfile(tenantID, id, req); err != nil {
		h.logger.Error("failed to update ship profile", zap.Error(err))
		response.ServerError(c, "failed to update ship profile")
		return
	}

	response.OKMessage(c, "profile updated")
}
