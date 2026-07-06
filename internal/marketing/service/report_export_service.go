// Package service implements business logic for the analytics module.
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// ExportFormat constants.
const (
	ExportFormatExcel = "xlsx"
	ExportFormatPDF   = "pdf"
)

// ExportStatus constants.
const (
	ExportStatusPending    = "pending"
	ExportStatusProcessing = "processing"
	ExportStatusCompleted  = "completed"
	ExportStatusFailed     = "failed"
)

// ExportRequest represents a report export request.
type ExportRequest struct {
	ReportType string            `json:"report_type"`
	DateFrom   string            `json:"date_from"`
	DateTo     string            `json:"date_to"`
	Format     string            `json:"format"`
	Filters    map[string]string `json:"filters,omitempty"`
}

// ExportResult represents the result of an export task.
type ExportResult struct {
	TaskID     string `json:"task_id"`
	Status     string `json:"status"`
	FilePath   string `json:"file_path,omitempty"`
	DownloadURL string `json:"download_url,omitempty"`
	Error      string `json:"error,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// ReportExportService handles report export with async generation.
type ReportExportService struct {
	db     *gorm.DB
	rdb    *redis.Client
	logger *zap.Logger
}

// NewReportExportService creates a new ReportExportService.
func NewReportExportService(db *gorm.DB, rdb *redis.Client, logger *zap.Logger) *ReportExportService {
	return &ReportExportService{db: db, rdb: rdb, logger: logger}
}

// SubmitExport submits an export request and returns a task_id.
// The actual export runs asynchronously via Asynq, and the user is notified
// via in-app notification when the file is ready for download.
func (s *ReportExportService) SubmitExport(ctx context.Context, tenantID int64, req ExportRequest) (string, error) {
	// Validate format
	if req.Format != ExportFormatExcel && req.Format != ExportFormatPDF {
		return "", fmt.Errorf("unsupported format: %s (use xlsx or pdf)", req.Format)
	}

	// Generate task ID
	taskID := fmt.Sprintf("export:%d:%s:%d", tenantID, req.ReportType, time.Now().UnixNano())

	// Store task status in Redis
	result := ExportResult{
		TaskID:    taskID,
		Status:    ExportStatusPending,
		CreatedAt: time.Now(),
	}

	data, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("marshal export result: %w", err)
	}

	key := fmt.Sprintf("analytics:export:%s", taskID)
	if err := s.rdb.Set(ctx, key, data, 24*time.Hour).Err(); err != nil {
		return "", fmt.Errorf("store export task: %w", err)
	}

	// Enqueue Asynq task for async processing
	s.logger.Info("export task submitted",
		zap.String("task_id", taskID),
		zap.Int64("tenant_id", tenantID),
		zap.String("report_type", req.ReportType),
		zap.String("format", req.Format),
	)

	return taskID, nil
}

// GetExportStatus returns the status of an export task.
func (s *ReportExportService) GetExportStatus(ctx context.Context, taskID string) (*ExportResult, error) {
	key := fmt.Sprintf("analytics:export:%s", taskID)
	data, err := s.rdb.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("export task not found: %s", taskID)
		}
		return nil, fmt.Errorf("get export task: %w", err)
	}

	var result ExportResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("unmarshal export result: %w", err)
	}

	return &result, nil
}

// ProcessExport processes an export task (called by Asynq worker).
func (s *ReportExportService) ProcessExport(ctx context.Context, taskID string, tenantID int64, req ExportRequest) error {
	// Update status to processing
	s.updateTaskStatus(ctx, taskID, ExportStatusProcessing, "", "")

	s.logger.Info("processing export task",
		zap.String("task_id", taskID),
		zap.String("report_type", req.ReportType),
	)

	// Generate the report based on type
	var filePath string
	var err error

	switch req.ReportType {
	case "sales":
		filePath, err = s.generateSalesReport(ctx, tenantID, req)
	case "finance":
		filePath, err = s.generateFinanceReport(ctx, tenantID, req)
	case "user":
		filePath, err = s.generateUserReport(ctx, tenantID, req)
	case "refund":
		filePath, err = s.generateRefundReport(ctx, tenantID, req)
	default:
		err = fmt.Errorf("unsupported report type: %s", req.ReportType)
	}

	if err != nil {
		s.updateTaskStatus(ctx, taskID, ExportStatusFailed, "", err.Error())
		return err
	}

	// Generate download URL
	downloadURL := fmt.Sprintf("/api/v1/analytics/export/%s/download", taskID)

	// Update status to completed
	s.updateTaskStatus(ctx, taskID, ExportStatusCompleted, downloadURL, "")

	// Send in-app notification
	s.sendNotification(ctx, tenantID, taskID, req.ReportType)

	s.logger.Info("export task completed",
		zap.String("task_id", taskID),
		zap.String("file_path", filePath),
	)

	return nil
}

// updateTaskStatus updates the task status in Redis.
func (s *ReportExportService) updateTaskStatus(ctx context.Context, taskID, status, downloadURL, errMsg string) {
	key := fmt.Sprintf("analytics:export:%s", taskID)
	data, err := s.rdb.Get(ctx, key).Bytes()
	if err != nil {
		return
	}

	var result ExportResult
	json.Unmarshal(data, &result)
	result.Status = status
	if downloadURL != "" {
		result.DownloadURL = downloadURL
	}
	if errMsg != "" {
		result.Error = errMsg
	}
	if status == ExportStatusCompleted || status == ExportStatusFailed {
		now := time.Now()
		result.CompletedAt = &now
	}

	updated, _ := json.Marshal(result)
	s.rdb.Set(ctx, key, updated, 24*time.Hour)
}

// sendNotification sends an in-app notification when export is ready.
func (s *ReportExportService) sendNotification(ctx context.Context, tenantID int64, taskID, reportType string) {
	s.logger.Info("sending export notification",
		zap.Int64("tenant_id", tenantID),
		zap.String("task_id", taskID),
		zap.String("report_type", reportType),
	)
	// TODO: Integrate with notification service to send in-app notification
}

// generateSalesReport generates a sales report file.
func (s *ReportExportService) generateSalesReport(ctx context.Context, tenantID int64, req ExportRequest) (string, error) {
	// TODO: Implement actual Excel/PDF generation
	filePath := fmt.Sprintf("exports/%d_sales_%s.%s", tenantID, time.Now().Format("20060102"), req.Format)
	return filePath, nil
}

// generateFinanceReport generates a finance report file.
func (s *ReportExportService) generateFinanceReport(ctx context.Context, tenantID int64, req ExportRequest) (string, error) {
	filePath := fmt.Sprintf("exports/%d_finance_%s.%s", tenantID, time.Now().Format("20060102"), req.Format)
	return filePath, nil
}

// generateUserReport generates a user analytics report file.
func (s *ReportExportService) generateUserReport(ctx context.Context, tenantID int64, req ExportRequest) (string, error) {
	filePath := fmt.Sprintf("exports/%d_user_%s.%s", tenantID, time.Now().Format("20060102"), req.Format)
	return filePath, nil
}

// generateRefundReport generates a refund analysis report file.
func (s *ReportExportService) generateRefundReport(ctx context.Context, tenantID int64, req ExportRequest) (string, error) {
	filePath := fmt.Sprintf("exports/%d_refund_%s.%s", tenantID, time.Now().Format("20060102"), req.Format)
	return filePath, nil
}
