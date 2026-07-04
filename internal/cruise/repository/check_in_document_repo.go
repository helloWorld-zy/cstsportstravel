package repository

import (
	"time"

	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
)

// CheckInDocumentFilter holds optional filter criteria for document listing.
type CheckInDocumentFilter struct {
	CruiseShipID *int64
	Page         int
	PageSize     int
}

// CheckInDocumentRepository provides data access for CheckInDocument.
type CheckInDocumentRepository struct {
	db *gorm.DB
}

// NewCheckInDocumentRepository creates a new CheckInDocumentRepository.
func NewCheckInDocumentRepository(db *gorm.DB) *CheckInDocumentRepository {
	return &CheckInDocumentRepository{db: db}
}

// Create inserts a new check-in document.
func (r *CheckInDocumentRepository) Create(doc *model.CheckInDocument) error {
	return r.db.Create(doc).Error
}

// FindByID returns a check-in document by ID with tenant isolation.
func (r *CheckInDocumentRepository) FindByID(tenantID, id int64) (*model.CheckInDocument, error) {
	var doc model.CheckInDocument
	err := r.db.Where("tenant_id = ? AND id = ?", tenantID, id).First(&doc).Error
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

// FindCurrentByShipID returns the current version document for a cruise ship.
func (r *CheckInDocumentRepository) FindCurrentByShipID(tenantID, cruiseShipID int64) (*model.CheckInDocument, error) {
	var doc model.CheckInDocument
	err := r.db.Where("tenant_id = ? AND cruise_ship_id = ? AND is_current = true", tenantID, cruiseShipID).
		First(&doc).Error
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

// MarkOldVersionsNotCurrent sets is_current=false for all current documents of a ship.
func (r *CheckInDocumentRepository) MarkOldVersionsNotCurrent(tenantID, cruiseShipID int64) error {
	return r.db.Model(&model.CheckInDocument{}).
		Where("tenant_id = ? AND cruise_ship_id = ? AND is_current = true", tenantID, cruiseShipID).
		Update("is_current", false).Error
}

// GetNextVersion returns the next version number for a ship's documents.
func (r *CheckInDocumentRepository) GetNextVersion(tenantID, cruiseShipID int64) (int, error) {
	var maxVersion int
	err := r.db.Model(&model.CheckInDocument{}).
		Where("tenant_id = ? AND cruise_ship_id = ?", tenantID, cruiseShipID).
		Select("COALESCE(MAX(version), 0)").
		Scan(&maxVersion).Error
	return maxVersion + 1, err
}

// ListVersions returns all versions of a ship's check-in documents.
func (r *CheckInDocumentRepository) ListVersions(tenantID, cruiseShipID int64) ([]model.CheckInDocument, error) {
	var docs []model.CheckInDocument
	err := r.db.Where("tenant_id = ? AND cruise_ship_id = ?", tenantID, cruiseShipID).
		Order("version DESC").
		Find(&docs).Error
	return docs, err
}

// List returns a paginated list of current check-in documents.
func (r *CheckInDocumentRepository) List(tenantID int64, filter CheckInDocumentFilter) ([]model.CheckInDocument, int64, error) {
	var docs []model.CheckInDocument
	var total int64

	query := r.db.Where("tenant_id = ? AND is_current = true", tenantID)

	if filter.CruiseShipID != nil {
		query = query.Where("cruise_ship_id = ?", *filter.CruiseShipID)
	}

	if err := query.Model(&model.CheckInDocument{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&docs).Error; err != nil {
		return nil, 0, err
	}

	return docs, total, nil
}

// DeleteOldVersions removes document versions older than the retention period (90 days).
func (r *CheckInDocumentRepository) DeleteOldVersions(retentionDays int) (int64, error) {
	cutoff := time.Now().AddDate(0, 0, -retentionDays)
	result := r.db.Where("is_current = false AND created_at < ?", cutoff).
		Delete(&model.CheckInDocument{})
	return result.RowsAffected, result.Error
}
