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

// CruiseFacilityHandler handles HTTP requests for cruise facility management.
type CruiseFacilityHandler struct {
	svc    *service.CruiseFacilityService
	logger *zap.Logger
}

// NewCruiseFacilityHandler creates a new CruiseFacilityHandler.
func NewCruiseFacilityHandler(svc *service.CruiseFacilityService, logger *zap.Logger) *CruiseFacilityHandler {
	return &CruiseFacilityHandler{svc: svc, logger: logger}
}

// CreateFacility handles POST /api/v1/admin/facilities.
func (h *CruiseFacilityHandler) CreateFacility(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	var req service.CreateFacilityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	f, err := h.svc.Create(tenantID, req)
	if err != nil {
		h.logger.Error("failed to create facility", zap.Error(err))
		response.ServerError(c, "failed to create facility")
		return
	}

	response.OK(c, gin.H{"id": f.ID})
}

// ListFacilities handles GET /api/v1/admin/facilities.
func (h *CruiseFacilityHandler) ListFacilities(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	filter := repository.CruiseFacilityFilter{
		CategoryCode: c.Query("category_code"),
		ChargeType:   c.Query("charge_type"),
		Page:         page,
		PageSize:     pageSize,
	}

	if shipIDStr := c.Query("cruise_ship_id"); shipIDStr != "" {
		shipID, err := strconv.ParseInt(shipIDStr, 10, 64)
		if err == nil {
			filter.CruiseShipID = &shipID
		}
	}

	facilities, total, err := h.svc.List(tenantID, filter)
	if err != nil {
		h.logger.Error("failed to list facilities", zap.Error(err))
		response.ServerError(c, "failed to list facilities")
		return
	}

	response.OK(c, gin.H{
		"items": facilities,
		"total": total,
		"page":  page,
		"page_size": pageSize,
	})
}

// GetFacility handles GET /api/v1/admin/facilities/:id.
func (h *CruiseFacilityHandler) GetFacility(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid facility id")
		return
	}

	f, err := h.svc.Get(tenantID, id)
	if err != nil {
		response.NotFound(c, "facility not found")
		return
	}

	response.OK(c, f)
}

// UpdateFacility handles PUT /api/v1/admin/facilities/:id.
func (h *CruiseFacilityHandler) UpdateFacility(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid facility id")
		return
	}

	var req service.UpdateFacilityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	f, err := h.svc.Update(tenantID, id, req)
	if err != nil {
		h.logger.Error("failed to update facility", zap.Error(err))
		response.ServerError(c, "failed to update facility")
		return
	}

	response.OK(c, f)
}

// DeleteFacility handles DELETE /api/v1/admin/facilities/:id.
func (h *CruiseFacilityHandler) DeleteFacility(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid facility id")
		return
	}

	if err := h.svc.Delete(tenantID, id); err != nil {
		h.logger.Error("failed to delete facility", zap.Error(err))
		response.ServerError(c, "failed to delete facility")
		return
	}

	response.OKMessage(c, "facility deleted")
}
