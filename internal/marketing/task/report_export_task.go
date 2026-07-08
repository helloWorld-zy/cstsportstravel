// Package task provides Asynq task handlers for the Marketing domain.
package task

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/marketing/service"
)

// ReportExportTaskHandler handles Asynq tasks for report export generation.
type ReportExportTaskHandler struct {
	exportSvc *service.ReportExportService
	logger    *zap.Logger
}

// NewReportExportTaskHandler creates a new ReportExportTaskHandler.
func NewReportExportTaskHandler(exportSvc *service.ReportExportService, logger *zap.Logger) *ReportExportTaskHandler {
	return &ReportExportTaskHandler{
		exportSvc: exportSvc,
		logger:    logger,
	}
}

// HandleTask handles the report:export Asynq task.
// This is called by the Asynq worker to generate the report file.
func (h *ReportExportTaskHandler) HandleTask(ctx context.Context, t *asynq.Task) error {
	var payload service.ReportExportTaskPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		h.logger.Error("failed to unmarshal report export task payload", zap.Error(err))
		return fmt.Errorf("failed to unmarshal report export payload: %w", err)
	}

	h.logger.Info("processing report export task",
		zap.String("task_id", payload.TaskID),
		zap.String("report_type", payload.Request.ReportType),
	)

	if err := h.exportSvc.ProcessExport(ctx, payload.TaskID, payload.TenantID, payload.Request); err != nil {
		h.logger.Error("failed to process report export task",
			zap.String("task_id", payload.TaskID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to process report export: %w", err)
	}

	h.logger.Info("report export task completed",
		zap.String("task_id", payload.TaskID),
	)
	return nil
}

// RegisterReportExportTasks registers report export Asynq task handlers.
func RegisterReportExportTasks(mux *asynq.ServeMux, handler *ReportExportTaskHandler) {
	mux.HandleFunc(service.ReportExportTaskType, handler.HandleTask)
}
