package repository

import (
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/tenant/model"
)

// AuditLogFilter holds optional filter criteria for audit log listing.
type AuditLogFilter struct {
	ActionType string
	DateFrom   string
	DateTo     string
	Page       int
	PageSize   int
}

// AuditLogRepository provides data access for AuditLog.
type AuditLogRepository struct {
	db *gorm.DB
}

// NewAuditLogRepository creates a new AuditLogRepository.
func NewAuditLogRepository(db *gorm.DB) *AuditLogRepository {
	return &AuditLogRepository{db: db}
}

// Create inserts a new audit log entry.
func (r *AuditLogRepository) Create(log *model.AuditLog) error {
	return r.db.Create(log).Error
}

// CreateWithTx inserts an audit log entry using the provided transaction.
func (r *AuditLogRepository) CreateWithTx(tx *gorm.DB, log *model.AuditLog) error {
	return tx.Create(log).Error
}

// ListByTenant returns paginated audit logs for a tenant.
func (r *AuditLogRepository) ListByTenant(tenantID int64, filter AuditLogFilter) ([]model.AuditLog, int64, error) {
	var logs []model.AuditLog
	var total int64

	query := r.db.Model(&model.AuditLog{}).Where("tenant_id = ?", tenantID)

	if filter.ActionType != "" {
		query = query.Where("action_type = ?", filter.ActionType)
	}
	if filter.DateFrom != "" {
		query = query.Where("created_at >= ?", filter.DateFrom)
	}
	if filter.DateTo != "" {
		query = query.Where("created_at <= ?", filter.DateTo+" 23:59:59")
	}

	if err := query.Count(&total).Error; err != nil {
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
	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&logs).Error; err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}
