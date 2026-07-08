package repository

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/supplier/model"
)

// WithdrawalRepository provides data access for SupplierWithdrawal.
type WithdrawalRepository struct {
	db *gorm.DB
}

// NewWithdrawalRepository creates a new WithdrawalRepository.
func NewWithdrawalRepository(db *gorm.DB) *WithdrawalRepository {
	return &WithdrawalRepository{db: db}
}

// Create inserts a new withdrawal record using the given DB session (supports transactions).
func (r *WithdrawalRepository) Create(db *gorm.DB, withdrawal *model.SupplierWithdrawal) error {
	return db.Create(withdrawal).Error
}

// FindByID returns a withdrawal by ID with tenant isolation.
func (r *WithdrawalRepository) FindByID(tenantID, id int64) (*model.SupplierWithdrawal, error) {
	var w model.SupplierWithdrawal
	err := r.db.Where("tenant_id = ? AND id = ?", tenantID, id).First(&w).Error
	if err != nil {
		return nil, err
	}
	return &w, nil
}

// ListBySupplier returns paginated withdrawals for a specific supplier.
func (r *WithdrawalRepository) ListBySupplier(tenantID, supplierID int64, status string, page, pageSize int) ([]model.SupplierWithdrawal, int64, error) {
	var withdrawals []model.SupplierWithdrawal
	var total int64

	query := r.db.Model(&model.SupplierWithdrawal{}).
		Where("tenant_id = ? AND supplier_id = ?", tenantID, supplierID)
	if status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&withdrawals).Error
	return withdrawals, total, err
}

// ListPendingReviewBefore returns pending withdrawals whose review deadline is
// approaching (deadline <= before) and have not yet been reviewed. If tenantID
// is 0, all tenants are scanned.
func (r *WithdrawalRepository) ListPendingReviewBefore(tenantID int64, before time.Time) ([]model.SupplierWithdrawal, error) {
	var withdrawals []model.SupplierWithdrawal
	query := r.db.Model(&model.SupplierWithdrawal{}).
		Where("status = ? AND review_deadline IS NOT NULL AND review_deadline <= ?", model.WithdrawalStatusPending, before)
	if tenantID != 0 {
		query = query.Where("tenant_id = ?", tenantID)
	}
	err := query.Order("review_deadline ASC").Find(&withdrawals).Error
	return withdrawals, err
}

// GenerateWithdrawalNo generates a unique withdrawal number in format WDR-YYYYMMDD-NNNN.
func (r *WithdrawalRepository) GenerateWithdrawalNo() (string, error) {
	dateStr := time.Now().Format("20060102")
	prefix := "WDR-" + dateStr + "-"

	var count int64
	err := r.db.Model(&model.SupplierWithdrawal{}).
		Where("withdrawal_no LIKE ?", prefix+"%").
		Count(&count).Error
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s%04d", prefix, count+1), nil
}
