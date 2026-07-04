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

// CheckInDocumentHandler handles HTTP requests for check-in document management.
type CheckInDocumentHandler struct {
	svc    *service.CheckInDocumentService
	logger *zap.Logger
}

// NewCheckInDocumentHandler creates a new CheckInDocumentHandler.
func NewCheckInDocumentHandler(svc *service.CheckInDocumentService, logger *zap.Logger) *CheckInDocumentHandler {
	return &CheckInDocumentHandler{svc: svc, logger: logger}
}

// UploadDocument handles POST /api/v1/admin/checkin-documents.
func (h *CheckInDocumentHandler) UploadDocument(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	userID := middleware.GetUserID(c)

	var req service.UploadDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	doc, err := h.svc.Upload(tenantID, userID, req)
	if err != nil {
		h.logger.Error("failed to upload check-in document", zap.Error(err))
		response.ServerError(c, "failed to upload document")
		return
	}

	response.OK(c, gin.H{
		"id":      doc.ID,
		"version": doc.Version,
	})
}

// ListDocuments handles GET /api/v1/admin/checkin-documents.
func (h *CheckInDocumentHandler) ListDocuments(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	filter := repository.CheckInDocumentFilter{
		Page:     page,
		PageSize: pageSize,
	}

	if shipIDStr := c.Query("cruise_ship_id"); shipIDStr != "" {
		shipID, err := strconv.ParseInt(shipIDStr, 10, 64)
		if err == nil {
			filter.CruiseShipID = &shipID
		}
	}

	docs, total, err := h.svc.List(tenantID, filter)
	if err != nil {
		h.logger.Error("failed to list check-in documents", zap.Error(err))
		response.ServerError(c, "failed to list documents")
		return
	}

	response.OK(c, gin.H{
		"items":     docs,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetDocument handles GET /api/v1/admin/checkin-documents/:id.
func (h *CheckInDocumentHandler) GetDocument(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid document id")
		return
	}

	doc, err := h.svc.Get(tenantID, id)
	if err != nil {
		response.NotFound(c, "document not found")
		return
	}

	response.OK(c, doc)
}

// ListVersions handles GET /api/v1/admin/checkin-documents/:id/versions.
func (h *CheckInDocumentHandler) ListVersions(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	shipID, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid cruise ship id")
		return
	}

	docs, err := h.svc.ListVersions(tenantID, shipID)
	if err != nil {
		h.logger.Error("failed to list document versions", zap.Error(err))
		response.ServerError(c, "failed to list versions")
		return
	}

	response.OK(c, gin.H{"items": docs})
}
