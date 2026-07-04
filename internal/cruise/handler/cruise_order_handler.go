package handler

import (
    "github.com/gin-gonic/gin"
    "go.uber.org/zap"

    "github.com/travel-booking/server/internal/common/middleware"
    "github.com/travel-booking/server/internal/common/response"
    "github.com/travel-booking/server/internal/cruise/service"
)

// CruiseOrderHandler handles HTTP requests for cruise order creation.
type CruiseOrderHandler struct {
    bookingSvc *service.CruiseBookingService
    addonSvc   *service.AddonService
    logger     *zap.Logger
}

// NewCruiseOrderHandler creates a new CruiseOrderHandler.
func NewCruiseOrderHandler(bookingSvc *service.CruiseBookingService, addonSvc *service.AddonService, logger *zap.Logger) *CruiseOrderHandler {
    return &CruiseOrderHandler{bookingSvc: bookingSvc, addonSvc: addonSvc, logger: logger}
}

// CreateOrder handles POST /api/v1/cruise/orders.
func (h *CruiseOrderHandler) CreateOrder(c *gin.Context) {
    tenantID := middleware.GetTenantID(c)
    if tenantID == 0 {
        response.Unauthorized(c, "tenant context required")
        return
    }

    // Get user ID from context (set by auth middleware)
    userID, _ := c.Get("user_id")
    uid, ok := userID.(int64)
    if !ok || uid == 0 {
        response.Unauthorized(c, "user context required")
        return
    }

    var req service.CreateCruiseOrderRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        response.BadRequest(c, "invalid request: "+err.Error())
        return
    }

    result, err := h.bookingSvc.CreateOrder(tenantID, uid, req)
    if err != nil {
        h.logger.Error("failed to create cruise order", zap.Error(err))
        response.BusinessError(c, response.CodeBusiness, err.Error())
        return
    }

    response.OK(c, result)
}

// ListAddons handles GET /api/v1/cruise/sailings/:id/addons.
func (h *CruiseOrderHandler) ListAddons(c *gin.Context) {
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

    addons, err := h.addonSvc.ListBySailing(tenantID, id)
    if err != nil {
        h.logger.Error("failed to list addons", zap.Error(err))
        response.ServerError(c, "failed to list addons")
        return
    }

    response.OK(c, addons)
}
