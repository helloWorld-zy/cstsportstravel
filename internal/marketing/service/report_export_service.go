// Package service implements business logic for the analytics module.
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"github.com/xuri/excelize/v2"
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

// ReportExportTaskType is the Asynq task type for report export tasks.
const ReportExportTaskType = "report:export"

// ExportRequest represents a report export request.
type ExportRequest struct {
	ReportType string            `json:"report_type"`
	DateFrom   string            `json:"date_from"`
	DateTo     string            `json:"date_to"`
	Format     string            `json:"format"`
	Filters    map[string]string `json:"filters,omitempty"`
}

// ReportExportTaskPayload is the Asynq payload for report export tasks.
type ReportExportTaskPayload struct {
	TaskID   string        `json:"task_id"`
	TenantID int64         `json:"tenant_id"`
	Request  ExportRequest `json:"request"`
}

// ExportResult represents the result of an export task.
type ExportResult struct {
	TaskID      string     `json:"task_id"`
	Status      string     `json:"status"`
	FilePath    string     `json:"file_path,omitempty"`
	DownloadURL string     `json:"download_url,omitempty"`
	Error       string     `json:"error,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// ReportExportService handles report export with async generation.
type ReportExportService struct {
	db       *gorm.DB
	rdb      *redis.Client
	asynqCli *asynq.Client
	logger   *zap.Logger
}

// NewReportExportService creates a new ReportExportService.
func NewReportExportService(db *gorm.DB, rdb *redis.Client, asynqCli *asynq.Client, logger *zap.Logger) *ReportExportService {
	return &ReportExportService{db: db, rdb: rdb, asynqCli: asynqCli, logger: logger}
}

// SubmitExport submits an export request and returns a task_id.
// The actual export runs asynchronously via Asynq, and the user is notified
// via in-app notification when the file is ready for download.
func (s *ReportExportService) SubmitExport(ctx context.Context, tenantID int64, req ExportRequest) (string, error) {
	// Validate format; PDF is not yet implemented, fail closed instead of silently returning xlsx.
	if req.Format == ExportFormatPDF {
		return "", fmt.Errorf("PDF export is not yet implemented")
	}
	if req.Format != ExportFormatExcel {
		return "", fmt.Errorf("unsupported format: %s (use xlsx)", req.Format)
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
	payload := ReportExportTaskPayload{
		TaskID:   taskID,
		TenantID: tenantID,
		Request:  req,
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal export payload: %w", err)
	}

	task := asynq.NewTask(ReportExportTaskType, payloadJSON)
	if _, err := s.asynqCli.Enqueue(task); err != nil {
		return "", fmt.Errorf("enqueue export task: %w", err)
	}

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
	s.updateTaskStatus(ctx, taskID, ExportStatusProcessing, "", "", "")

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
		s.updateTaskStatus(ctx, taskID, ExportStatusFailed, "", "", err.Error())
		return err
	}

	// Generate download URL
	downloadURL := fmt.Sprintf("/api/v1/admin/analytics/export/%s/download", taskID)

	// Update status to completed and record file path
	s.updateTaskStatus(ctx, taskID, ExportStatusCompleted, filePath, downloadURL, "")

	// Send in-app notification
	s.sendNotification(ctx, tenantID, taskID, req.ReportType)

	s.logger.Info("export task completed",
		zap.String("task_id", taskID),
		zap.String("file_path", filePath),
	)

	return nil
}

// updateTaskStatus updates the task status in Redis.
func (s *ReportExportService) updateTaskStatus(ctx context.Context, taskID, status, filePath, downloadURL, errMsg string) {
	key := fmt.Sprintf("analytics:export:%s", taskID)
	data, err := s.rdb.Get(ctx, key).Bytes()
	if err != nil {
		return
	}

	var result ExportResult
	json.Unmarshal(data, &result)
	result.Status = status
	if filePath != "" {
		result.FilePath = filePath
	}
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

// parseDateRange parses the date range from the export request.
func (s *ReportExportService) parseDateRange(req ExportRequest) (time.Time, time.Time, error) {
	dateFrom, err := time.Parse("2006-01-02", req.DateFrom)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid date_from: %w", err)
	}
	dateTo, err := time.Parse("2006-01-02", req.DateTo)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid date_to: %w", err)
	}
	return dateFrom, dateTo, nil
}

// ensureExportDir creates the export directory for a tenant.
func (s *ReportExportService) ensureExportDir(tenantID int64) (string, error) {
	dir := fmt.Sprintf("exports/%d", tenantID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create export dir: %w", err)
	}
	return dir, nil
}

// saveExcel saves an Excel file to the export directory.
func (s *ReportExportService) saveExcel(f *excelize.File, tenantID int64, reportType string) (string, error) {
	dir, err := s.ensureExportDir(tenantID)
	if err != nil {
		return "", err
	}
	fileName := fmt.Sprintf("%s_%s.xlsx", reportType, time.Now().Format("20060102_150405"))
	filePath := filepath.Join(dir, fileName)
	if err := f.SaveAs(filePath); err != nil {
		return "", fmt.Errorf("save excel: %w", err)
	}
	return filePath, nil
}

// writeExcelRow writes a row of values to an Excel sheet.
func writeExcelRow(f *excelize.File, sheet string, row int, values []interface{}) error {
	for col, v := range values {
		cell, _ := excelize.CoordinatesToCellName(col+1, row)
		if err := f.SetCellValue(sheet, cell, v); err != nil {
			return err
		}
	}
	return nil
}

type salesReportRow struct {
	OrderNo        string
	OrderStatus    string
	PaymentStatus  string
	TotalAmount    int64
	PayableAmount  int64
	DiscountAmount int64
	AdultCount     int
	ChildCount     int
	InfantCount    int
	Channel        string
	CreatedAt      time.Time
	PaidAt         *time.Time
	CompletedAt    *time.Time
}

// generateSalesReport generates a sales (order) report file.
func (s *ReportExportService) generateSalesReport(ctx context.Context, tenantID int64, req ExportRequest) (string, error) {
	dateFrom, dateTo, err := s.parseDateRange(req)
	if err != nil {
		return "", err
	}

	var rows []salesReportRow
	err = s.db.WithContext(ctx).Table("main_order").
		Select("order_no, order_status, payment_status, total_amount, payable_amount, discount_amount, adult_count, child_count, infant_count, channel, created_at, paid_at, completed_at").
		Where("tenant_id = ? AND created_at BETWEEN ? AND ?", tenantID, dateFrom, dateTo.AddDate(0, 0, 1)).
		Order("created_at DESC").
		Scan(&rows).Error
	if err != nil {
		return "", fmt.Errorf("query sales data: %w", err)
	}

	f := excelize.NewFile()
	sheet := "Sales"
	if err := f.SetSheetName("Sheet1", sheet); err != nil {
		return "", err
	}

	headers := []interface{}{"OrderNo", "OrderStatus", "PaymentStatus", "TotalAmount", "PayableAmount", "DiscountAmount", "AdultCount", "ChildCount", "InfantCount", "Channel", "CreatedAt", "PaidAt", "CompletedAt"}
	if err := writeExcelRow(f, sheet, 1, headers); err != nil {
		return "", err
	}

	for i, r := range rows {
		paidAt := ""
		if r.PaidAt != nil {
			paidAt = r.PaidAt.Format("2006-01-02 15:04:05")
		}
		completedAt := ""
		if r.CompletedAt != nil {
			completedAt = r.CompletedAt.Format("2006-01-02 15:04:05")
		}
		values := []interface{}{
			r.OrderNo, r.OrderStatus, r.PaymentStatus, r.TotalAmount, r.PayableAmount, r.DiscountAmount,
			r.AdultCount, r.ChildCount, r.InfantCount, r.Channel,
			r.CreatedAt.Format("2006-01-02 15:04:05"), paidAt, completedAt,
		}
		if err := writeExcelRow(f, sheet, i+2, values); err != nil {
			return "", err
		}
	}

	return s.saveExcel(f, tenantID, "sales")
}

type financeReportRow struct {
	Date          string
	OrderCount    int
	GMVCents      int64
	PaidCents     int64
	DiscountCents int64
	RefundCents   int64
}

type financeRawOrder struct {
	CreatedAt     time.Time
	TotalAmount   int64
	PayableAmount int64
	DiscountAmount int64
	OrderStatus   string
}

// generateFinanceReport generates a finance report file.
func (s *ReportExportService) generateFinanceReport(ctx context.Context, tenantID int64, req ExportRequest) (string, error) {
	dateFrom, dateTo, err := s.parseDateRange(req)
	if err != nil {
		return "", err
	}

	var rows []financeRawOrder
	err = s.db.WithContext(ctx).Table("main_order").
		Select("created_at, total_amount, payable_amount, discount_amount, order_status").
		Where("tenant_id = ? AND created_at BETWEEN ? AND ?", tenantID, dateFrom, dateTo.AddDate(0, 0, 1)).
		Order("created_at ASC").
		Scan(&rows).Error
	if err != nil {
		return "", fmt.Errorf("query finance data: %w", err)
	}

	groups := make(map[string]*financeReportRow)
	for _, r := range rows {
		dateKey := r.CreatedAt.Format("2006-01-02")
		g, ok := groups[dateKey]
		if !ok {
			g = &financeReportRow{Date: dateKey}
			groups[dateKey] = g
		}
		g.OrderCount++
		g.GMVCents += r.TotalAmount
		g.PaidCents += r.PayableAmount
		g.DiscountCents += r.DiscountAmount
		if r.OrderStatus == "refunded" {
			g.RefundCents += r.PayableAmount
		}
	}

	sorted := make([]financeReportRow, 0, len(groups))
	for _, g := range groups {
		sorted = append(sorted, *g)
	}
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Date < sorted[j].Date })

	f := excelize.NewFile()
	sheet := "Finance"
	if err := f.SetSheetName("Sheet1", sheet); err != nil {
		return "", err
	}

	if err := writeExcelRow(f, sheet, 1, []interface{}{"Date", "OrderCount", "GMV", "Paid", "Discount", "Refund"}); err != nil {
		return "", err
	}

	for i, r := range sorted {
		if err := writeExcelRow(f, sheet, i+2, []interface{}{r.Date, r.OrderCount, r.GMVCents, r.PaidCents, r.DiscountCents, r.RefundCents}); err != nil {
			return "", err
		}
	}

	return s.saveExcel(f, tenantID, "finance")
}

type userReportRow struct {
	ID             int64
	Nickname       string
	Status         string
	MemberLevel    int
	RealNameStatus string
	CreatedAt      time.Time
	LastLoginAt    *time.Time
}

// generateUserReport generates a user analytics report file.
func (s *ReportExportService) generateUserReport(ctx context.Context, tenantID int64, req ExportRequest) (string, error) {
	dateFrom, dateTo, err := s.parseDateRange(req)
	if err != nil {
		return "", err
	}

	var rows []userReportRow
		err = s.db.WithContext(ctx).Table("user_account").
		Select("id, nickname, status, member_level, real_name_status, created_at, last_login_at").
		Where("created_at BETWEEN ? AND ?", dateFrom, dateTo.AddDate(0, 0, 1)).
		Order("created_at DESC").
		Scan(&rows).Error
	if err != nil {
		return "", fmt.Errorf("query user data: %w", err)
	}

	f := excelize.NewFile()
	sheet := "Users"
	if err := f.SetSheetName("Sheet1", sheet); err != nil {
		return "", err
	}

	if err := writeExcelRow(f, sheet, 1, []interface{}{"ID", "Nickname", "Status", "MemberLevel", "RealNameStatus", "CreatedAt", "LastLogin"}); err != nil {
		return "", err
	}

	for i, r := range rows {
		lastLogin := ""
		if r.LastLoginAt != nil {
			lastLogin = r.LastLoginAt.Format("2006-01-02 15:04:05")
		}
		if err := writeExcelRow(f, sheet, i+2, []interface{}{r.ID, r.Nickname, r.Status, r.MemberLevel, r.RealNameStatus, r.CreatedAt.Format("2006-01-02 15:04:05"), lastLogin}); err != nil {
			return "", err
		}
	}

	return s.saveExcel(f, tenantID, "user")
}

type refundReportRow struct {
	OrderNo       string
	OrderStatus   string
	TotalAmount   int64
	PayableAmount int64
	CancelledAt   *time.Time
	CancelReason  string
}

// generateRefundReport generates a refund analysis report file.
func (s *ReportExportService) generateRefundReport(ctx context.Context, tenantID int64, req ExportRequest) (string, error) {
	dateFrom, dateTo, err := s.parseDateRange(req)
	if err != nil {
		return "", err
	}

	var rows []refundReportRow
	err = s.db.WithContext(ctx).Table("main_order").
		Select("order_no, order_status, total_amount, payable_amount, cancelled_at, cancel_reason").
		Where("tenant_id = ? AND order_status IN ? AND created_at BETWEEN ? AND ?", tenantID, []string{"refunded", "refunding"}, dateFrom, dateTo.AddDate(0, 0, 1)).
		Order("created_at DESC").
		Scan(&rows).Error
	if err != nil {
		return "", fmt.Errorf("query refund data: %w", err)
	}

	f := excelize.NewFile()
	sheet := "Refunds"
	if err := f.SetSheetName("Sheet1", sheet); err != nil {
		return "", err
	}

	if err := writeExcelRow(f, sheet, 1, []interface{}{"OrderNo", "OrderStatus", "TotalAmount", "PayableAmount", "CancelledAt", "CancelReason"}); err != nil {
		return "", err
	}

	for i, r := range rows {
		cancelledAt := ""
		if r.CancelledAt != nil {
			cancelledAt = r.CancelledAt.Format("2006-01-02 15:04:05")
		}
		if err := writeExcelRow(f, sheet, i+2, []interface{}{r.OrderNo, r.OrderStatus, r.TotalAmount, r.PayableAmount, cancelledAt, r.CancelReason}); err != nil {
			return "", err
		}
	}

	return s.saveExcel(f, tenantID, "refund")
}
