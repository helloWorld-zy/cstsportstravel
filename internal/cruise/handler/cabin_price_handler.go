package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/cruise/service"
)

// CabinPriceHandler handles HTTP requests for cabin price management.
type CabinPriceHandler struct {
	svc    *service.CabinPriceService
	logger *zap.Logger
}

// NewCabinPriceHandler creates a new CabinPriceHandler.
func NewCabinPriceHandler(svc *service.CabinPriceService, logger *zap.Logger) *CabinPriceHandler {
	return &CabinPriceHandler{svc: svc, logger: logger}
}

// SetPrices handles PUT /api/v1/admin/cabin-prices.
// Configures per-guest pricing for a (sailing, cabin_category) combination.
func (h *CabinPriceHandler) SetPrices(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	var req service.SetPricesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	if err := h.svc.SetPrices(tenantID, req); err != nil {
		h.logger.Error("failed to set cabin prices", zap.Error(err))
		response.ServerError(c, "failed to set cabin prices: "+err.Error())
		return
	}

	response.OKMessage(c, "cabin prices configured")
}

// GetPrices handles GET /api/v1/admin/cabin-prices.
// Returns cabin prices for a (sailing, cabin_category) combination or all prices for a sailing.
func (h *CabinPriceHandler) GetPrices(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	sailingIDStr := c.Query("sailing_id")
	if sailingIDStr == "" {
		response.BadRequest(c, "sailing_id is required")
		return
	}

	sailingID, err := strconv.ParseInt(sailingIDStr, 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid sailing_id")
		return
	}

	categoryIDStr := c.Query("cabin_category_id")
	if categoryIDStr != "" {
		// Get prices for specific cabin category
		categoryID, err := strconv.ParseInt(categoryIDStr, 10, 64)
		if err != nil {
			response.BadRequest(c, "invalid cabin_category_id")
			return
		}

		prices, err := h.svc.GetPrices(tenantID, sailingID, categoryID)
		if err != nil {
			h.logger.Error("failed to get cabin prices", zap.Error(err))
			response.ServerError(c, "failed to get cabin prices")
			return
		}

		response.OK(c, prices)
	} else {
		// Get all prices for the sailing
		prices, err := h.svc.GetPricesBySailing(tenantID, sailingID)
		if err != nil {
			h.logger.Error("failed to get cabin prices", zap.Error(err))
			response.ServerError(c, "failed to get cabin prices")
			return
		}

		response.OK(c, prices)
	}
}

// CalculatePrice handles POST /api/v1/sailings/:id/calculate-price.
// Calculates the total price for a set of guests in a cabin category.
func (h *CabinPriceHandler) CalculatePrice(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	sailingID, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid sailing id")
		return
	}

	var req service.CalculatePriceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	result, err := h.svc.CalculatePrice(tenantID, sailingID, req)
	if err != nil {
		h.logger.Error("failed to calculate price", zap.Error(err))
		response.BusinessError(c, response.CodeBusiness, err.Error())
		return
	}

	response.OK(c, result)
}
