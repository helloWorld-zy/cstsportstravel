// Package repository provides data access for the Distribution domain.
package repository

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/distribution/domain"
	sharedmw "github.com/travel-booking/server/internal/shared/middleware"
)

// DistributorRepository provides data access for Distributor with tenant isolation.
type DistributorRepository struct {
	db *gorm.DB
}

// NewDistributorRepository creates a new DistributorRepository.
func NewDistributorRepository(db *gorm.DB) *DistributorRepository {
	return &DistributorRepository{db: db}
}

// tenantDB returns a GORM DB scoped to the tenant with RLS context set.
// If tenantID is 0, the caller should use r.db directly when no tenant context exists.
func (r *DistributorRepository) tenantDB(tenantID int64) (*gorm.DB, func() error, error) {
	if tenantID == 0 {
		return r.db, func() error { return nil }, nil
	}
	db, cleanup, err := sharedmw.WithTenantSession(context.Background(), r.db, tenantID, zap.NewNop())
	if err != nil {
		return nil, nil, fmt.Errorf("distributor tenant session: %w", err)
	}
	return db.Where("tenant_id = ?", tenantID), cleanup, nil
}

// Create inserts a new distributor record.
func (r *DistributorRepository) Create(d *domain.Distributor) error {
	db, cleanup, err := r.tenantDB(d.TenantID)
	if err != nil {
		return err
	}
	defer cleanup()
	return db.Create(d).Error
}

// FindByID returns a distributor by ID with tenant isolation.
func (r *DistributorRepository) FindByID(tenantID, id int64) (*domain.Distributor, error) {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	var d domain.Distributor
	if err := db.Where("id = ?", id).First(&d).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

// FindByUserID returns a distributor by user ID with tenant isolation.
func (r *DistributorRepository) FindByUserID(tenantID, userID int64) (*domain.Distributor, error) {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	var d domain.Distributor
	if err := db.Where("user_id = ?", userID).First(&d).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

// FindByDistributorNo returns a distributor by distributor number with tenant isolation.
func (r *DistributorRepository) FindByDistributorNo(tenantID int64, distributorNo string) (*domain.Distributor, error) {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	var d domain.Distributor
	if err := db.Where("distributor_no = ?", distributorNo).First(&d).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

// FindByDistributorNoPublic resolves a distributor by its public distributor number
// without a tenant context. It uses a SECURITY DEFINER database function so the
// RLS-restricted application role can resolve cookie-based tracking fallbacks.
func (r *DistributorRepository) FindByDistributorNoPublic(distributorNo string) (*domain.Distributor, error) {
	var d domain.Distributor
	if err := r.db.Raw("SELECT * FROM public.resolve_distributor_by_no(?)", distributorNo).Scan(&d).Error; err != nil {
		return nil, err
	}
	if d.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &d, nil
}

// FindByPhone returns a distributor by phone number with tenant isolation.
func (r *DistributorRepository) FindByPhone(tenantID int64, phone string) (*domain.Distributor, error) {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	var d domain.Distributor
	if err := db.Where("phone = ?", phone).First(&d).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

// FindByInviteCode returns a distributor by invite code with tenant isolation.
func (r *DistributorRepository) FindByInviteCode(tenantID int64, inviteCode string) (*domain.Distributor, error) {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	var d domain.Distributor
	if err := db.Where("invite_code = ?", inviteCode).First(&d).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

// Update updates a distributor record with tenant isolation.
func (r *DistributorRepository) Update(tenantID int64, d *domain.Distributor) error {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return err
	}
	defer cleanup()

	d.UpdatedAt = time.Now()
	return db.Model(&domain.Distributor{}).
		Where("id = ?", d.ID).
		Save(d).Error
}

// UpdateStatus updates the distributor status with transition validation.
func (r *DistributorRepository) UpdateStatus(tenantID, id int64, targetStatus string) error {
	distributor, err := r.FindByID(tenantID, id)
	if err != nil {
		return err
	}
	if !distributor.CanTransitionTo(targetStatus) {
		return fmt.Errorf("invalid status transition from %s to %s", distributor.Status, targetStatus)
	}
	distributor.Status = targetStatus
	distributor.UpdatedAt = time.Now()
	if targetStatus == domain.DistributorStatusActive {
		now := time.Now()
		distributor.AgreementSignedAt = &now
	}

	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return err
	}
	defer cleanup()
	return db.Save(distributor).Error
}

// UpdateGrade updates the distributor grade.
func (r *DistributorRepository) UpdateGrade(tenantID, id int64, grade string) error {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return err
	}
	defer cleanup()

	return db.Model(&domain.Distributor{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"grade":      grade,
			"updated_at": time.Now(),
		}).Error
}

// UpdateCommissionTotals updates the commission totals for a distributor.
func (r *DistributorRepository) UpdateCommissionTotals(tenantID, distributorID int64) error {
	return r.updateCommissionTotals(r.db, tenantID, distributorID)
}

// UpdateCommissionTotalsWithTx updates the commission totals for a distributor within a transaction.
func (r *DistributorRepository) UpdateCommissionTotalsWithTx(tx *gorm.DB, tenantID, distributorID int64) error {
	return r.updateCommissionTotals(tx, tenantID, distributorID)
}

// updateCommissionTotals is the shared implementation for commission total recalculation.
func (r *DistributorRepository) updateCommissionTotals(db *gorm.DB, tenantID, distributorID int64) error {
	var totalFen, withdrawableFen, frozenFen int64

	// Calculate totals from commission_detail table, subtracting any already recovered amounts.
	err := db.Model(&domain.CommissionDetail{}).
		Where("tenant_id = ? AND distributor_id = ? AND status != ?", tenantID, distributorID, domain.CommissionStatusRecovered).
		Select("COALESCE(SUM(commission_amount - COALESCE(recovered_amount, 0)), 0)").
		Scan(&totalFen).Error
	if err != nil {
		return err
	}

	err = db.Model(&domain.CommissionDetail{}).
		Where("tenant_id = ? AND distributor_id = ? AND status = ?", tenantID, distributorID, domain.CommissionStatusWithdrawable).
		Select("COALESCE(SUM(commission_amount - COALESCE(recovered_amount, 0)), 0)").
		Scan(&withdrawableFen).Error
	if err != nil {
		return err
	}

	err = db.Model(&domain.CommissionDetail{}).
		Where("tenant_id = ? AND distributor_id = ? AND status = ?", tenantID, distributorID, domain.CommissionStatusFrozen).
		Select("COALESCE(SUM(commission_amount - COALESCE(recovered_amount, 0)), 0)").
		Scan(&frozenFen).Error
	if err != nil {
		return err
	}

	return db.Model(&domain.Distributor{}).
		Where("tenant_id = ? AND id = ?", tenantID, distributorID).
		Updates(map[string]interface{}{
			"total_commission":    totalFen,
			"withdrawable_amount": withdrawableFen,
			"frozen_amount":       frozenFen,
			"updated_at":          time.Now(),
		}).Error
}

// ListByStatus returns distributors filtered by status with pagination.
func (r *DistributorRepository) ListByStatus(tenantID int64, status string, page, pageSize int) ([]domain.Distributor, int64, error) {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return nil, 0, err
	}
	defer cleanup()

	var distributors []domain.Distributor
	var total int64

	query := db.Model(&domain.Distributor{})
	if status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err = query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&distributors).Error
	return distributors, total, err
}

// ListByTypeAndGrade returns distributors filtered by type and grade.
func (r *DistributorRepository) ListByTypeAndGrade(tenantID int64, distributorType, grade, status, keyword string, page, pageSize int) ([]domain.Distributor, int64, error) {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return nil, 0, err
	}
	defer cleanup()

	var distributors []domain.Distributor
	var total int64

	query := db.Model(&domain.Distributor{})
	if distributorType != "" {
		query = query.Where("distributor_type = ?", distributorType)
	}
	if grade != "" {
		query = query.Where("grade = ?", grade)
	}
	if status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}
	if keyword != "" {
		query = query.Where("(real_name LIKE ? OR enterprise_name LIKE ? OR phone LIKE ? OR distributor_no LIKE ?)",
			"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err = query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&distributors).Error
	return distributors, total, err
}

// ListPendingAuditBefore returns distributors whose audit deadline is approaching
// (deadline <= before) and are still in pending status. If tenantID is 0, all
// tenants are scanned using the unscoped db.
func (r *DistributorRepository) ListPendingAuditBefore(tenantID int64, before time.Time) ([]domain.Distributor, error) {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	var distributors []domain.Distributor
	err = db.Model(&domain.Distributor{}).
		Where("status = ? AND audit_deadline IS NOT NULL AND audit_deadline <= ?", domain.DistributorStatusPending, before).
		Order("audit_deadline ASC").
		Find(&distributors).Error
	return distributors, err
}

// GenerateDistributorNo generates a unique 8-character alphanumeric distributor code.
// If tenantID is provided, uniqueness is enforced within that tenant.
func (r *DistributorRepository) GenerateDistributorNo(tenantID int64) (string, error) {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	const length = 8

	for attempts := 0; attempts < 100; attempts++ {
		code := make([]byte, length)
		for i := range code {
			n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
			if err != nil {
				return "", err
			}
			code[i] = charset[n.Int64()]
		}

		codeStr := string(code)
		db, cleanup, err := r.tenantDB(tenantID)
		if err != nil {
			return "", err
		}
		var count int64
		err = db.Model(&domain.Distributor{}).Where("distributor_no = ?", codeStr).Count(&count).Error
		cleanup()
		if err != nil {
			return "", err
		}
		if count == 0 {
			return codeStr, nil
		}
	}

	return "", fmt.Errorf("failed to generate unique distributor number after 100 attempts")
}

// GenerateInviteCode generates a unique 6-character uppercase invite code.
// If tenantID is provided, uniqueness is enforced within that tenant.
func (r *DistributorRepository) GenerateInviteCode(tenantID int64) (string, error) {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	const length = 6

	for attempts := 0; attempts < 100; attempts++ {
		code := make([]byte, length)
		for i := range code {
			n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
			if err != nil {
				return "", err
			}
			code[i] = charset[n.Int64()]
		}

		codeStr := string(code)
		db, cleanup, err := r.tenantDB(tenantID)
		if err != nil {
			return "", err
		}
		var count int64
		err = db.Model(&domain.Distributor{}).Where("invite_code = ?", codeStr).Count(&count).Error
		cleanup()
		if err != nil {
			return "", err
		}
		if count == 0 {
			return codeStr, nil
		}
	}

	return "", fmt.Errorf("failed to generate unique invite code after 100 attempts")
}

// CountByStatus counts distributors by status for a tenant.
func (r *DistributorRepository) CountByStatus(tenantID int64) (map[string]int64, error) {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	type StatusCount struct {
		Status string
		Count  int64
	}
	var results []StatusCount

	err = db.Model(&domain.Distributor{}).
		Select("status, COUNT(*) as count").
		Group("status").
		Find(&results).Error
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64)
	for _, r := range results {
		counts[r.Status] = r.Count
	}
	return counts, nil
}

// DistributorRelationRepository provides data access for DistributorRelation.
type DistributorRelationRepository struct {
	db *gorm.DB
}

// NewDistributorRelationRepository creates a new DistributorRelationRepository.
func NewDistributorRelationRepository(db *gorm.DB) *DistributorRelationRepository {
	return &DistributorRelationRepository{db: db}
}

// tenantDB returns a GORM DB scoped to the tenant with RLS context set.
// If tenantID is 0, the caller should use r.db directly when no tenant context exists.
func (r *DistributorRelationRepository) tenantDB(tenantID int64) (*gorm.DB, func() error, error) {
	if tenantID == 0 {
		return r.db, func() error { return nil }, nil
	}
	db, cleanup, err := sharedmw.WithTenantSession(context.Background(), r.db, tenantID, zap.NewNop())
	if err != nil {
		return nil, nil, fmt.Errorf("distributor relation tenant session: %w", err)
	}
	return db.Where("tenant_id = ?", tenantID), cleanup, nil
}

// Create inserts a new distributor relation record.
func (r *DistributorRelationRepository) Create(rel *domain.DistributorRelation) error {
	db, cleanup, err := r.tenantDB(rel.TenantID)
	if err != nil {
		return err
	}
	defer cleanup()
	return db.Create(rel).Error
}

// FindByDistributorID returns the relation for a specific distributor with tenant isolation.
func (r *DistributorRelationRepository) FindByDistributorID(tenantID, distributorID int64) (*domain.DistributorRelation, error) {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	var rel domain.DistributorRelation
	if err := db.Where("distributor_id = ?", distributorID).First(&rel).Error; err != nil {
		return nil, err
	}
	return &rel, nil
}

// FindChildren returns all children of a parent distributor with tenant isolation.
func (r *DistributorRelationRepository) FindChildren(tenantID, parentID int64) ([]domain.DistributorRelation, error) {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	var relations []domain.DistributorRelation
	err = db.Where("parent_id = ? AND status = ?", parentID, domain.RelationStatusActive).
		Order("bind_time DESC").
		Find(&relations).Error
	return relations, err
}

// CountChildren counts active children of a parent distributor with tenant isolation.
func (r *DistributorRelationRepository) CountChildren(tenantID, parentID int64) (int64, error) {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return 0, err
	}
	defer cleanup()

	var count int64
	err = db.Model(&domain.DistributorRelation{}).
		Where("parent_id = ? AND status = ?", parentID, domain.RelationStatusActive).
		Count(&count).Error
	return count, err
}
