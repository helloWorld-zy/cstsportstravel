package handler

import (
	"io"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	cruiseevent "github.com/travel-booking/server/internal/cruise/event"
	"github.com/travel-booking/server/internal/cruise/repository"
	"github.com/travel-booking/server/internal/cruise/service"
)

// CabinRoomHandler handles HTTP requests for cabin room management.
type CabinRoomHandler struct {
	svc       *service.CabinRoomService
	publisher *cruiseevent.NATSPublisher
	logger    *zap.Logger
}

// NewCabinRoomHandler creates a new CabinRoomHandler.
func NewCabinRoomHandler(svc *service.CabinRoomService, publisher *cruiseevent.NATSPublisher, logger *zap.Logger) *CabinRoomHandler {
	return &CabinRoomHandler{svc: svc, publisher: publisher, logger: logger}
}

// CreateCabinRoom handles POST /api/v1/admin/cabin-rooms.
func (h *CabinRoomHandler) CreateCabinRoom(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	var req service.CreateCabinRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	room, err := h.svc.Create(tenantID, req)
	if err != nil {
		h.logger.Error("failed to create cabin room", zap.Error(err))
		response.ServerError(c, "failed to create cabin room")
		return
	}

	response.OK(c, gin.H{"id": room.ID})
}

// ImportCabinRooms handles POST /api/v1/admin/cabin-rooms/import.
// Accepts JSON array body for batch import of cabin rooms.
func (h *CabinRoomHandler) ImportCabinRooms(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	shipIDStr := c.Query("cruise_ship_id")
	if shipIDStr == "" {
		response.BadRequest(c, "cruise_ship_id query parameter is required")
		return
	}
	shipID, err := strconv.ParseInt(shipIDStr, 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid cruise_ship_id")
		return
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		response.BadRequest(c, "failed to read request body")
		return
	}

	result, err := h.svc.Import(tenantID, shipID, body)
	if err != nil {
		h.logger.Error("failed to import cabin rooms", zap.Error(err))
		response.ServerError(c, "failed to import cabin rooms")
		return
	}

	response.OK(c, result)
}

// ListCabinRooms handles GET /api/v1/admin/cabin-rooms.
func (h *CabinRoomHandler) ListCabinRooms(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	filter := repository.CabinRoomFilter{
		Page:     page,
		PageSize: pageSize,
	}

	if shipIDStr := c.Query("cruise_ship_id"); shipIDStr != "" {
		shipID, err := strconv.ParseInt(shipIDStr, 10, 64)
		if err == nil {
			filter.CruiseShipID = &shipID
		}
	}

	if catIDStr := c.Query("cabin_category_id"); catIDStr != "" {
		catID, err := strconv.ParseInt(catIDStr, 10, 64)
		if err == nil {
			filter.CabinCategoryID = &catID
		}
	}

	if deckStr := c.Query("deck_level"); deckStr != "" {
		deck, err := strconv.Atoi(deckStr)
		if err == nil {
			filter.DeckLevel = &deck
		}
	}

	rooms, total, err := h.svc.List(tenantID, filter)
	if err != nil {
		h.logger.Error("failed to list cabin rooms", zap.Error(err))
		response.ServerError(c, "failed to list cabin rooms")
		return
	}

	response.OK(c, gin.H{
		"items": rooms,
		"total": total,
		"page":  page,
		"page_size": pageSize,
	})
}

// GetCabinRoom handles GET /api/v1/admin/cabin-rooms/:id.
func (h *CabinRoomHandler) GetCabinRoom(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid cabin room id")
		return
	}

	room, err := h.svc.Get(tenantID, id)
	if err != nil {
		response.NotFound(c, "cabin room not found")
		return
	}

	response.OK(c, room)
}

// DeleteCabinRoom handles DELETE /api/v1/admin/cabin-rooms/:id.
func (h *CabinRoomHandler) DeleteCabinRoom(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid cabin room id")
		return
	}

	if err := h.svc.Delete(tenantID, id); err != nil {
		h.logger.Error("failed to delete cabin room", zap.Error(err))
		response.ServerError(c, "failed to delete cabin room")
		return
	}

	response.OKMessage(c, "cabin room deleted")
}

// AssignToOrder handles POST /api/v1/admin/cabin-rooms/:id/assign.
func (h *CabinRoomHandler) AssignToOrder(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid cabin room id")
		return
	}

	var req struct {
		OrderID   int64 `json:"order_id" binding:"required"`
		SailingID int64 `json:"sailing_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	room, err := h.svc.AssignToOrder(tenantID, id, req.OrderID)
	if err != nil {
		h.logger.Error("failed to assign cabin room to order", zap.Error(err))
		response.BusinessError(c, response.CodeBusiness, err.Error())
		return
	}

	if h.publisher != nil {
		if err := h.publisher.PublishCabinAssigned(tenantID, req.OrderID, room.ID, req.SailingID, room.RoomNumber); err != nil {
			h.logger.Error("failed to publish cabin assigned event", zap.Error(err))
		}
	}

	response.OK(c, gin.H{"id": room.ID, "order_id": req.OrderID})
}

// ExportCabinRooms handles GET /api/v1/admin/cabin-rooms/export.
// Returns JSON template for import.
func (h *CabinRoomHandler) ExportCabinRooms(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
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

	data, err := h.svc.ExportJSON(tenantID, shipID)
	if err != nil {
		h.logger.Error("failed to export cabin rooms", zap.Error(err))
		response.ServerError(c, "failed to export cabin rooms")
		return
	}

	c.Header("Content-Disposition", "attachment; filename=cabin_rooms_template.json")
	c.Data(200, "application/json", data)
}
