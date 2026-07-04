package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/cruise/service"
)

// CruiseSearchHandler handles C端 (consumer-facing) cruise search requests.
type CruiseSearchHandler struct {
	searchSvc *service.CruiseSearchService
	priceSvc  *service.CabinPriceService
	logger    *zap.Logger
}

// NewCruiseSearchHandler creates a new CruiseSearchHandler.
func NewCruiseSearchHandler(searchSvc *service.CruiseSearchService, priceSvc *service.CabinPriceService, logger *zap.Logger) *CruiseSearchHandler {
	return &CruiseSearchHandler{searchSvc: searchSvc, priceSvc: priceSvc, logger: logger}
}

// Search handles GET /api/v1/cruise/search.
// Performs cruise product search with filters.
func (h *CruiseSearchHandler) Search(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	var filter service.SearchFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		response.BadRequest(c, "invalid query params: "+err.Error())
		return
	}

	result, err := h.searchSvc.Search(tenantID, filter)
	if err != nil {
		h.logger.Error("failed to search cruise products", zap.Error(err))
		response.ServerError(c, "failed to search cruise products")
		return
	}

	response.OK(c, result)
}

// GetCalendar handles GET /api/v1/cruise/calendar.
// Returns sailing calendar view for a cruise ship.
func (h *CruiseSearchHandler) GetCalendar(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	shipIDStr := c.Query("cruise_ship_id")
	if shipIDStr == "" {
		response.BadRequest(c, "cruise_ship_id is required")
		return
	}

	shipID, err := strconv.ParseInt(shipIDStr, 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid cruise_ship_id")
		return
	}

	entries, err := h.searchSvc.GetCalendar(tenantID, shipID)
	if err != nil {
		h.logger.Error("failed to get sailing calendar", zap.Error(err))
		response.ServerError(c, "failed to get sailing calendar")
		return
	}

	response.OK(c, entries)
}

// GetShipDetail handles GET /api/v1/cruise/ships/:id.
// Returns ship detail with profile display fields.
func (h *CruiseSearchHandler) GetShipDetail(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid ship id")
		return
	}

	detail, err := h.searchSvc.GetShipDetail(tenantID, id)
	if err != nil {
		h.logger.Error("failed to get ship detail", zap.Int64("ship_id", id), zap.Error(err))
		response.NotFound(c, "ship not found")
		return
	}

	response.OK(c, detail)
}

// GetCabinComparison handles GET /api/v1/cruise/sailings/:id/cabin-comparison.
// Returns cabin categories grouped by main type for comparison.
func (h *CruiseSearchHandler) GetCabinComparison(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid sailing id")
		return
	}

	categories, err := h.searchSvc.GetCabinComparison(tenantID, id)
	if err != nil {
		h.logger.Error("failed to get cabin comparison", zap.Int64("sailing_id", id), zap.Error(err))
		response.ServerError(c, "failed to get cabin comparison")
		return
	}

	response.OK(c, gin.H{"categories": categories})
}

// CalculatePrice handles POST /api/v1/cruise/sailings/:id/calculate-price.
// Performs real-time price calculation for a set of guests.
func (h *CruiseSearchHandler) CalculatePrice(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid sailing id")
		return
	}

	var req service.CalculatePriceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	result, err := h.priceSvc.CalculatePrice(tenantID, id, req)
	if err != nil {
		h.logger.Error("failed to calculate price", zap.Int64("sailing_id", id), zap.Error(err))
		response.BusinessError(c, response.CodeBusiness, err.Error())
		return
	}

	response.OK(c, result)
}
