package handler

import (
	"io"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/cruise/repository"
	"github.com/travel-booking/server/internal/cruise/service"
)

// ShipTicketHandler handles HTTP requests for ship ticket management.
type ShipTicketHandler struct {
	svc    *service.ShipTicketService
	logger *zap.Logger
}

// NewShipTicketHandler creates a new ShipTicketHandler.
func NewShipTicketHandler(svc *service.ShipTicketService, logger *zap.Logger) *ShipTicketHandler {
	return &ShipTicketHandler{svc: svc, logger: logger}
}

// UploadTicket handles POST /api/v1/admin/ship-tickets.
func (h *ShipTicketHandler) UploadTicket(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	userID := middleware.GetUserID(c)

	var req service.UploadTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	ticket, err := h.svc.Upload(tenantID, userID, req)
	if err != nil {
		h.logger.Error("failed to upload ship ticket", zap.Error(err))
		response.ServerError(c, "failed to upload ticket")
		return
	}

	response.OK(c, gin.H{
		"id":      ticket.ID,
		"version": ticket.Version,
	})
}

// UploadBatch handles POST /api/v1/admin/ship-tickets/batch.
// Accepts a ZIP file containing ticket PDFs and an Excel template.
func (h *ShipTicketHandler) UploadBatch(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	userID := middleware.GetUserID(c)

	file, _, err := c.Request.FormFile("file")
	if err != nil {
		response.BadRequest(c, "ZIP file is required")
		return
	}
	defer file.Close()

	zipData, err := io.ReadAll(file)
	if err != nil {
		response.BadRequest(c, "failed to read uploaded file")
		return
	}

	result, err := h.svc.UploadBatch(tenantID, userID, zipData)
	if err != nil {
		h.logger.Error("failed to process batch upload", zap.Error(err))
		response.ServerError(c, "failed to process batch: "+err.Error())
		return
	}

	response.OK(c, result)
}

// ListPending handles GET /api/v1/admin/ship-tickets/pending.
// Returns orders with assigned cabins but no ticket uploaded.
func (h *ShipTicketHandler) ListPending(c *gin.Context) {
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

	orderIDs, err := h.svc.ListPending(tenantID, sailingID)
	if err != nil {
		h.logger.Error("failed to list pending tickets", zap.Error(err))
		response.ServerError(c, "failed to list pending tickets")
		return
	}

	response.OK(c, gin.H{
		"order_ids": orderIDs,
		"total":     len(orderIDs),
	})
}

// ListTickets handles GET /api/v1/admin/ship-tickets.
func (h *ShipTicketHandler) ListTickets(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	filter := repository.ShipTicketFilter{
		Page:     page,
		PageSize: pageSize,
	}

	if orderIDStr := c.Query("order_id"); orderIDStr != "" {
		orderID, err := strconv.ParseInt(orderIDStr, 10, 64)
		if err == nil {
			filter.OrderID = &orderID
		}
	}

	tickets, total, err := h.svc.List(tenantID, filter)
	if err != nil {
		h.logger.Error("failed to list ship tickets", zap.Error(err))
		response.ServerError(c, "failed to list tickets")
		return
	}

	response.OK(c, gin.H{
		"items":     tickets,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// DownloadTicket handles GET /api/v1/cruise/my-tickets/:id/download.
// Records the download time and redirects to the file URL.
func (h *ShipTicketHandler) DownloadTicket(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	ticketID, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid ticket id")
		return
	}

	ticket, err := h.svc.GetCurrent(tenantID, ticketID)
	if err != nil {
		response.NotFound(c, "ticket not found")
		return
	}

	// Record download
	if err := h.svc.RecordDownload(tenantID, ticket.OrderID); err != nil {
		h.logger.Warn("failed to record ticket download", zap.Error(err))
	}

	c.Redirect(302, ticket.FileURL)
}
