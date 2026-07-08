// Package handler provides HTTP handlers for the Marketing domain.
package handler

import (
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"

	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/marketing/service"
)

// ReportExportHandler handles report export download requests.
type ReportExportHandler struct {
	exportSvc *service.ReportExportService
}

// NewReportExportHandler creates a new ReportExportHandler.
func NewReportExportHandler(exportSvc *service.ReportExportService) *ReportExportHandler {
	return &ReportExportHandler{exportSvc: exportSvc}
}

// DownloadExport handles GET /admin/analytics/export/:task_id/download
// and serves the generated export file.
func (h *ReportExportHandler) DownloadExport(c *gin.Context) {
	taskID := c.Param("task_id")

	result, err := h.exportSvc.GetExportStatus(c.Request.Context(), taskID)
	if err != nil {
		response.Fail(c, http.StatusNotFound, response.CodeNotFound, "export task not found")
		return
	}

	if result.Status != service.ExportStatusCompleted {
		response.Fail(c, http.StatusBadRequest, response.CodeBadRequest, "export not ready")
		return
	}

	if result.FilePath == "" {
		response.Fail(c, http.StatusNotFound, response.CodeNotFound, "file not found")
		return
	}

	c.FileAttachment(result.FilePath, filepath.Base(result.FilePath))
}
