package service

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
	"github.com/travel-booking/server/internal/cruise/repository"
)

const (
	maxShipTicketSizeBytes   = 10 * 1024 * 1024 // 10MB
	maxZipUncompressedBytes = 50 * 1024 * 1024 // 50MB total safety limit (R135)
)

// TicketUploadResult represents the result of a single ticket upload in a batch.
type TicketUploadResult struct {
	OrderID int64  `json:"order_id"`
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

// BatchUploadResult represents the overall result of a batch upload.
type BatchUploadResult struct {
	TotalFiles int                  `json:"total_files"`
	Success    int                  `json:"success"`
	Failed     int                  `json:"failed"`
	Results    []TicketUploadResult `json:"results"`
}

// ShipTicketNotificationPayload is published to NATS after ticket upload.
type ShipTicketNotificationPayload struct {
	TenantID int64  `json:"tenant_id"`
	OrderID  int64  `json:"order_id"`
	TicketID int64  `json:"ticket_id"`
	FileURL  string `json:"file_url"`
	Version  int    `json:"version"`
	IsUpdate bool   `json:"is_update"`
}

// ShipTicketService provides business logic for ship ticket management.
type ShipTicketService struct {
	ticketRepo *repository.ShipTicketRepository
	shipRepo   *repository.CruiseShipRepository
	storage    TicketStorage
	notifyFunc func(payload ShipTicketNotificationPayload) // NATS publish callback
	logger     *zap.Logger
}

// NewShipTicketService creates a new ShipTicketService.
func NewShipTicketService(
	ticketRepo *repository.ShipTicketRepository,
	shipRepo *repository.CruiseShipRepository,
	storage TicketStorage,
	notifyFunc func(payload ShipTicketNotificationPayload),
	logger *zap.Logger,
) *ShipTicketService {
	return &ShipTicketService{
		ticketRepo: ticketRepo,
		shipRepo:   shipRepo,
		storage:    storage,
		notifyFunc: notifyFunc,
		logger:     logger,
	}
}

// UploadTicketRequest holds the parameters for uploading a single ship ticket.
type UploadTicketRequest struct {
	OrderID       int64  `json:"order_id" binding:"required"`
	CabinRoomID   *int64 `json:"cabin_room_id"`
	FileURL       string `json:"file_url" binding:"required,max=500"`
	FileSizeBytes int64  `json:"file_size_bytes" binding:"required,min=1"`
}

// Upload uploads a ship ticket for a single order.
// If a current ticket exists, it is replaced (version incremented).
// After upload, a notification is triggered via NATS.
func (s *ShipTicketService) Upload(tenantID, userID int64, req UploadTicketRequest) (*model.ShipTicket, error) {
	// Validate file size
	if req.FileSizeBytes > maxShipTicketSizeBytes {
		return nil, fmt.Errorf("file size %d exceeds maximum %d bytes", req.FileSizeBytes, maxShipTicketSizeBytes)
	}

	// Check if updating existing ticket
	isUpdate := false
	existing, err := s.ticketRepo.FindCurrentByOrderID(tenantID, req.OrderID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if existing != nil {
		isUpdate = true
	}

	// Get next version number
	nextVersion, err := s.ticketRepo.GetNextVersion(tenantID, req.OrderID)
	if err != nil {
		return nil, err
	}

	// Mark old current ticket as not current
	if isUpdate {
		if err := s.ticketRepo.MarkOldVersionsNotCurrent(tenantID, req.OrderID); err != nil {
			s.logger.Error("failed to mark old ticket versions", zap.Error(err))
			return nil, err
		}
	}

	// Create new ticket
	ticket := &model.ShipTicket{
		TenantID:      tenantID,
		OrderID:       req.OrderID,
		CabinRoomID:   req.CabinRoomID,
		FileURL:       req.FileURL,
		FileSizeBytes: req.FileSizeBytes,
		Version:       nextVersion,
		IsCurrent:     true,
		UploadedBy:    userID,
	}

	if err := s.ticketRepo.Create(ticket); err != nil {
		s.logger.Error("failed to create ship ticket", zap.Error(err))
		return nil, err
	}

	s.logger.Info("ship ticket uploaded",
		zap.Int64("tenant_id", tenantID),
		zap.Int64("order_id", req.OrderID),
		zap.Int("version", nextVersion),
		zap.Bool("is_update", isUpdate),
	)

	// Trigger notification with panic recovery (R137).
	if s.notifyFunc != nil {
		go func() {
			defer func() {
				if r := recover(); r != nil {
					s.logger.Error("panic in ship ticket notification callback",
						zap.Any("recover", r),
						zap.Int64("order_id", req.OrderID),
					)
				}
			}()
			s.notifyFunc(ShipTicketNotificationPayload{
				TenantID: tenantID,
				OrderID:  req.OrderID,
				TicketID: ticket.ID,
				FileURL:  req.FileURL,
				Version:  nextVersion,
				IsUpdate: isUpdate,
			})
		}()
	}

	return ticket, nil
}

// UploadBatch processes a ZIP file containing ticket PDFs and an Excel template.
// The Excel template maps order_id/cabin_room/passenger_name to files in the ZIP.
// Each PDF in the ZIP is matched to an order and a ticket record is created.
func (s *ShipTicketService) UploadBatch(tenantID, userID int64, zipData []byte) (*BatchUploadResult, error) {
	result := &BatchUploadResult{}

	reader, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return nil, fmt.Errorf("failed to read ZIP file: %w", err)
	}

	// R135: Pre-check total uncompressed size before reading entries into memory to
	// avoid zip-bomb style resource exhaustion. Individual file limits are enforced later.
	var totalUncompressed uint64
	for _, f := range reader.File {
		totalUncompressed += f.UncompressedSize64
	}
	if totalUncompressed > maxZipUncompressedBytes {
		return nil, fmt.Errorf("ZIP uncompressed total size %d bytes exceeds maximum %d bytes", totalUncompressed, maxZipUncompressedBytes)
	}

	// Find the Excel template in the ZIP
	var templateFile *zip.File
	pdfFiles := make(map[string]*zip.File)
	for _, f := range reader.File {
		name := strings.ToLower(f.Name)
		if strings.HasSuffix(name, ".xlsx") || strings.HasSuffix(name, ".xls") {
			templateFile = f
		} else if strings.HasSuffix(name, ".pdf") {
			pdfFiles[filepath.Base(f.Name)] = f
		}
	}

	if templateFile == nil {
		return nil, fmt.Errorf("ZIP must contain an Excel template (.xlsx)")
	}

	// Parse the Excel template
	mappings, parseFailures, err := s.parseTicketTemplate(templateFile)
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}
	result.Results = append(result.Results, parseFailures...)
	result.Failed += len(parseFailures)

	result.TotalFiles = len(mappings) + len(parseFailures)

	// Process each mapping
	for _, mapping := range mappings {
		pdfFile, ok := pdfFiles[mapping.FileName]
		if !ok {
			result.Results = append(result.Results, TicketUploadResult{
				OrderID: mapping.OrderID,
				Success: false,
				Error:   fmt.Sprintf("PDF file %s not found in ZIP", mapping.FileName),
			})
			result.Failed++
			continue
		}

		// Read PDF content
		rc, err := pdfFile.Open()
		if err != nil {
			result.Results = append(result.Results, TicketUploadResult{
				OrderID: mapping.OrderID,
				Success: false,
				Error:   fmt.Sprintf("failed to open PDF: %v", err),
			})
			result.Failed++
			continue
		}

		pdfData, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			result.Results = append(result.Results, TicketUploadResult{
				OrderID: mapping.OrderID,
				Success: false,
				Error:   fmt.Sprintf("failed to read PDF: %v", err),
			})
			result.Failed++
			continue
		}

		// In a real implementation, this would upload the PDF to object storage
		// and get back a URL. For now, we use the local stub to persist the file.
		var fileURL string
		if s.storage != nil {
			fileURL, err = s.storage.Write(tenantID, mapping.OrderID, mapping.FileName, pdfData)
			if err != nil {
				result.Results = append(result.Results, TicketUploadResult{
					OrderID: mapping.OrderID,
					Success: false,
					Error:   fmt.Sprintf("failed to store ticket: %v", err),
				})
				result.Failed++
				continue
			}
		} else {
			fileURL = fmt.Sprintf("tickets/%d/%d/%s", tenantID, mapping.OrderID, mapping.FileName)
		}
		fileSize := int64(len(pdfData))

		if fileSize > maxShipTicketSizeBytes {
			result.Results = append(result.Results, TicketUploadResult{
				OrderID: mapping.OrderID,
				Success: false,
				Error:   fmt.Sprintf("file size %d exceeds maximum", fileSize),
			})
			result.Failed++
			continue
		}

		req := UploadTicketRequest{
			OrderID:       mapping.OrderID,
			CabinRoomID:   mapping.CabinRoomID,
			FileURL:       fileURL,
			FileSizeBytes: fileSize,
		}

		_, err = s.Upload(tenantID, userID, req)
		if err != nil {
			result.Results = append(result.Results, TicketUploadResult{
				OrderID: mapping.OrderID,
				Success: false,
				Error:   err.Error(),
			})
			result.Failed++
			continue
		}

		result.Results = append(result.Results, TicketUploadResult{
			OrderID: mapping.OrderID,
			Success: true,
		})
		result.Success++
	}

	return result, nil
}

// ticketMapping represents a row from the Excel template.
type ticketMapping struct {
	OrderID     int64
	CabinRoomID *int64
	FileName    string
}

// parseTicketTemplate parses the Excel template in the ZIP.
// Expected columns: order_id, cabin_room_id (optional), file_name
// Returns successfully-parsed mappings and a list of parse-failure records (R136).
func (s *ShipTicketService) parseTicketTemplate(f *zip.File) ([]ticketMapping, []TicketUploadResult, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, nil, err
	}
	defer rc.Close()

	data, err := io.ReadAll(rc)
	if err != nil {
		return nil, nil, err
	}

	xl, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, nil, err
	}
	defer xl.Close()

	sheetName := xl.GetSheetName(0)
	rows, err := xl.GetRows(sheetName)
	if err != nil {
		return nil, nil, err
	}

	var mappings []ticketMapping
	var failures []TicketUploadResult
	for i, row := range rows {
		if i == 0 {
			continue // skip header
		}
		if len(row) < 2 {
			failures = append(failures, TicketUploadResult{
				OrderID: 0,
				Success: false,
				Error:   fmt.Sprintf("row %d: insufficient columns", i+1),
			})
			continue
		}

		var orderID int64
		if _, err := fmt.Sscanf(row[0], "%d", &orderID); err != nil {
			s.logger.Warn("invalid order_id in template", zap.String("value", row[0]), zap.Int("row", i+1))
			failures = append(failures, TicketUploadResult{
				OrderID: 0,
				Success: false,
				Error:   fmt.Sprintf("row %d: invalid order_id '%s'", i+1, row[0]),
			})
			continue
		}

		var cabinRoomID *int64
		if len(row) > 1 && row[1] != "" {
			var crID int64
			if _, err := fmt.Sscanf(row[1], "%d", &crID); err == nil {
				cabinRoomID = &crID
			}
		}

		fileName := ""
		if len(row) > 2 {
			fileName = row[2]
		}
		if fileName == "" {
			fileName = fmt.Sprintf("%d.pdf", orderID)
		}

		mappings = append(mappings, ticketMapping{
			OrderID:     orderID,
			CabinRoomID: cabinRoomID,
			FileName:    fileName,
		})
	}

	return mappings, failures, nil
}

// RecordDownload records that a passenger has downloaded their ticket.
func (s *ShipTicketService) RecordDownload(tenantID, orderID int64) error {
	return s.ticketRepo.RecordDownload(tenantID, orderID)
}

// GetCurrent returns the current ticket for an order.
func (s *ShipTicketService) GetCurrent(tenantID, orderID int64) (*model.ShipTicket, error) {
	return s.ticketRepo.FindCurrentByOrderID(tenantID, orderID)
}

// ListPending returns orders with assigned cabins but no ticket uploaded.
func (s *ShipTicketService) ListPending(tenantID, sailingID int64) ([]int64, error) {
	return s.ticketRepo.ListPendingBySailing(tenantID, sailingID)
}

// List returns a paginated list of ship tickets.
func (s *ShipTicketService) List(tenantID int64, filter repository.ShipTicketFilter) ([]model.ShipTicket, int64, error) {
	return s.ticketRepo.List(tenantID, filter)
}

// MarshalBatchResultJSON serializes a BatchUploadResult to JSON for error record download.
func MarshalBatchResultJSON(result *BatchUploadResult) ([]byte, error) {
	return json.MarshalIndent(result, "", "  ")
}
