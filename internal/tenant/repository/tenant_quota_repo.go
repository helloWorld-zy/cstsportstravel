package repository

import (
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/tenant/model"
)

// TenantQuotaRepository provides data access for TenantQuota.
type TenantQuotaRepository struct {
	db *gorm.DB
}

// NewTenantQuotaRepository creates a new TenantQuotaRepository.
func NewTenantQuotaRepository(db *gorm.DB) *TenantQuotaRepository {
	return &TenantQuotaRepository{db: db}
}

// Create inserts a new quota record.
func (r *TenantQuotaRepository) Create(q *model.TenantQuota) error {
	return r.db.Create(q).Error
}

// FindByTenantAndType returns a quota by tenant ID and type.
func (r *TenantQuotaRepository) FindByTenantAndType(tenantID int64, quotaType string) (*model.TenantQuota, error) {
	var q model.TenantQuota
	err := r.db.Where("tenant_id = ? AND quota_type = ?", tenantID, quotaType).First(&q).Error
	if err != nil {
		return nil, err
	}
	return &q, nil
}

// ListByTenant returns all quotas for a tenant.
func (r *TenantQuotaRepository) ListByTenant(tenantID int64) ([]model.TenantQuota, error) {
	var quotas []model.TenantQuota
	err := r.db.Where("tenant_id = ?", tenantID).Order("quota_type").Find(&quotas).Error
	return quotas, err
}

// Update updates a quota record.
func (r *TenantQuotaRepository) Update(q *model.TenantQuota) error {
	return r.db.Save(q).Error
}

// UpdateWithTx updates a quota record within the given transaction.
func (r *TenantQuotaRepository) UpdateWithTx(tx *gorm.DB, q *model.TenantQuota) error {
	return tx.Save(q).Error
}

// IncrementCurrent atomically increments current_value by delta.
// Returns the updated quota. Uses database-level atomic operation to prevent race conditions.
func (r *TenantQuotaRepository) IncrementCurrent(tenantID int64, quotaType string, delta int64) (*model.TenantQuota, error) {
	var q model.TenantQuota
	err := r.db.Model(&model.TenantQuota{}).
		Where("tenant_id = ? AND quota_type = ?", tenantID, quotaType).
		UpdateColumn("current_value", gorm.Expr("current_value + ?", delta)).
		Error
	if err != nil {
		return nil, err
	}
	// Re-read to get updated value
	err = r.db.Where("tenant_id = ? AND quota_type = ?", tenantID, quotaType).First(&q).Error
	return &q, err
}

// CreateDefaultQuotas creates default quotas for a tenant based on plan type.
func (r *TenantQuotaRepository) CreateDefaultQuotas(tenantID int64, planType string) error {
	return r.CreateDefaultQuotasWithTx(r.db, tenantID, planType)
}

// CreateDefaultQuotasWithTx creates default quotas within the given transaction.
func (r *TenantQuotaRepository) CreateDefaultQuotasWithTx(tx *gorm.DB, tenantID int64, planType string) error {
	defaults, ok := model.DefaultQuotaPlan[planType]
	if !ok {
		defaults = model.DefaultQuotaPlan[model.TenantPlanBasic]
	}

	for quotaType, maxVal := range defaults {
		q := &model.TenantQuota{
			TenantID:         tenantID,
			QuotaType:        quotaType,
			MaxValue:         maxVal,
			CurrentValue:     0,
			WarnThresholdPct: 80,
		}
		if err := tx.Create(q).Error; err != nil {
			return err
		}
	}
	return nil
}
