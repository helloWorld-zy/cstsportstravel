package service

import (
	"errors"
	"fmt"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
	"github.com/travel-booking/server/internal/cruise/repository"
)

const (
	maxCheckInDocSizeBytes  = 20 * 1024 * 1024 // 20MB
	checkInDocRetentionDays = 90
)

// CheckInDocumentService provides business logic for check-in document management.
type CheckInDocumentService struct {
	docRepo  *repository.CheckInDocumentRepository
	shipRepo *repository.CruiseShipRepository
	logger   *zap.Logger
}

// NewCheckInDocumentService creates a new CheckInDocumentService.
func NewCheckInDocumentService(
	docRepo *repository.CheckInDocumentRepository,
	shipRepo *repository.CruiseShipRepository,
	logger *zap.Logger,
) *CheckInDocumentService {
	return &CheckInDocumentService{
		docRepo:  docRepo,
		shipRepo: shipRepo,
		logger:   logger,
	}
}

// UploadDocumentRequest holds the parameters for uploading a check-in document.
type UploadDocumentRequest struct {
	CruiseShipID  int64  `json:"cruise_ship_id" binding:"required"`
	FileURL       string `json:"file_url" binding:"required,max=500"`
	FileSizeBytes int64  `json:"file_size_bytes" binding:"required,min=1"`
}

// Upload uploads a new check-in document for a cruise ship.
// If a current version exists, it is replaced (is_current=false) and the new document
// becomes the current version. Historical versions are retained for 90 days.
func (s *CheckInDocumentService) Upload(tenantID, userID int64, req UploadDocumentRequest) (*model.CheckInDocument, error) {
	// Validate file size
	if req.FileSizeBytes > maxCheckInDocSizeBytes {
		return nil, fmt.Errorf("file size %d exceeds maximum %d bytes", req.FileSizeBytes, maxCheckInDocSizeBytes)
	}

	// Validate cruise ship exists
	ship, err := s.shipRepo.FindByID(tenantID, req.CruiseShipID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("cruise ship %d not found", req.CruiseShipID)
		}
		return nil, err
	}
	_ = ship // ship exists

	// Get next version number
	nextVersion, err := s.docRepo.GetNextVersion(tenantID, req.CruiseShipID)
	if err != nil {
		return nil, err
	}

	// Mark old current version as not current
	if err := s.docRepo.MarkOldVersionsNotCurrent(tenantID, req.CruiseShipID); err != nil {
		s.logger.Error("failed to mark old document versions", zap.Error(err))
		return nil, err
	}

	// Create new document
	doc := &model.CheckInDocument{
		TenantID:      tenantID,
		CruiseShipID:  req.CruiseShipID,
		FileURL:       req.FileURL,
		FileSizeBytes: req.FileSizeBytes,
		Version:       nextVersion,
		IsCurrent:     true,
		UploadedBy:    userID,
	}

	if err := s.docRepo.Create(doc); err != nil {
		s.logger.Error("failed to create check-in document", zap.Error(err))
		return nil, err
	}

	s.logger.Info("check-in document uploaded",
		zap.Int64("tenant_id", tenantID),
		zap.Int64("cruise_ship_id", req.CruiseShipID),
		zap.Int("version", nextVersion),
	)

	return doc, nil
}

// Get returns a check-in document by ID.
func (s *CheckInDocumentService) Get(tenantID, id int64) (*model.CheckInDocument, error) {
	return s.docRepo.FindByID(tenantID, id)
}

// GetCurrent returns the current version document for a cruise ship.
func (s *CheckInDocumentService) GetCurrent(tenantID, cruiseShipID int64) (*model.CheckInDocument, error) {
	return s.docRepo.FindCurrentByShipID(tenantID, cruiseShipID)
}

// ListVersions returns all versions of a ship's check-in documents.
func (s *CheckInDocumentService) ListVersions(tenantID, cruiseShipID int64) ([]model.CheckInDocument, error) {
	return s.docRepo.ListVersions(tenantID, cruiseShipID)
}

// List returns a paginated list of current check-in documents.
func (s *CheckInDocumentService) List(tenantID int64, filter repository.CheckInDocumentFilter) ([]model.CheckInDocument, int64, error) {
	return s.docRepo.List(tenantID, filter)
}

// CleanupOldVersions removes document versions older than 90 days.
func (s *CheckInDocumentService) CleanupOldVersions() (int64, error) {
	return s.docRepo.DeleteOldVersions(checkInDocRetentionDays)
}
