package repository

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/travel-booking/server/internal/cruise/model"
)

// RefundRuleFilter holds optional filter criteria for refund rule listing.
type RefundRuleFilter struct {
	SailingID *int64
	Status    *string
	Page      int
	PageSize  int
}

// CruiseRefundRuleRepository provides data access for CruiseRefundRule.
type CruiseRefundRuleRepository struct {
	db *gorm.DB
}

// NewCruiseRefundRuleRepository creates a new CruiseRefundRuleRepository.
func NewCruiseRefundRuleRepository(db *gorm.DB) *CruiseRefundRuleRepository {
	return &CruiseRefundRuleRepository{db: db}
}

// Create inserts a new refund rule.
func (r *CruiseRefundRuleRepository) Create(rule *model.CruiseRefundRule) error {
	return r.db.Create(rule).Error
}

// FindByID returns a refund rule by ID with tenant isolation.
func (r *CruiseRefundRuleRepository) FindByID(tenantID, id int64) (*model.CruiseRefundRule, error) {
	var rule model.CruiseRefundRule
	err := r.db.Where("tenant_id = ? AND id = ?", tenantID, id).First(&rule).Error
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

// FindBySailingID returns all active refund rules for a sailing, ordered by sort_order.
func (r *CruiseRefundRuleRepository) FindBySailingID(tenantID, sailingID int64) ([]model.CruiseRefundRule, error) {
	var rules []model.CruiseRefundRule
	err := r.db.Where("tenant_id = ? AND sailing_id = ? AND status = ?", tenantID, sailingID, model.RefundRuleStatusActive).
		Order("sort_order ASC").
		Find(&rules).Error
	return rules, err
}

// FindAllBySailingID returns all refund rules (including inactive) for a sailing.
func (r *CruiseRefundRuleRepository) FindAllBySailingID(tenantID, sailingID int64) ([]model.CruiseRefundRule, error) {
	var rules []model.CruiseRefundRule
	err := r.db.Where("tenant_id = ? AND sailing_id = ?", tenantID, sailingID).
		Order("sort_order ASC").
		Find(&rules).Error
	return rules, err
}

// Update updates a refund rule.
func (r *CruiseRefundRuleRepository) Update(rule *model.CruiseRefundRule) error {
	return r.db.Save(rule).Error
}

// Delete removes a refund rule by ID with tenant isolation.
func (r *CruiseRefundRuleRepository) Delete(tenantID, id int64) error {
	return r.db.Where("tenant_id = ? AND id = ?", tenantID, id).
		Delete(&model.CruiseRefundRule{}).Error
}

// DeleteBySailingID removes all refund rules for a sailing.
func (r *CruiseRefundRuleRepository) DeleteBySailingID(tenantID, sailingID int64) error {
	return r.db.Where("tenant_id = ? AND sailing_id = ?", tenantID, sailingID).
		Delete(&model.CruiseRefundRule{}).Error
}

// UpsertBySailingID replaces all refund rules for a sailing with the given set.
// This is done in a transaction: delete existing + insert new.
func (r *CruiseRefundRuleRepository) UpsertBySailingID(tenantID, sailingID int64, rules []model.CruiseRefundRule) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Delete existing rules for this sailing
		if err := tx.Where("tenant_id = ? AND sailing_id = ?", tenantID, sailingID).
			Delete(&model.CruiseRefundRule{}).Error; err != nil {
			return err
		}

		// Insert new rules
		if len(rules) > 0 {
			for i := range rules {
				rules[i].TenantID = tenantID
				rules[i].SailingID = sailingID
			}
			if err := tx.Create(&rules).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// List returns a paginated list of refund rules with optional filters.
func (r *CruiseRefundRuleRepository) List(tenantID int64, filter RefundRuleFilter) ([]model.CruiseRefundRule, int64, error) {
	var rules []model.CruiseRefundRule
	var total int64

	query := r.db.Where("tenant_id = ?", tenantID)

	if filter.SailingID != nil {
		query = query.Where("sailing_id = ?", *filter.SailingID)
	}
	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}

	if err := query.Model(&model.CruiseRefundRule{}).Count(&total).Error; err != nil {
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
	if err := query.Order("sailing_id ASC, sort_order ASC").Offset(offset).Limit(pageSize).Find(&rules).Error; err != nil {
		return nil, 0, err
	}

	return rules, total, nil
}

// UpsertBatch performs a batch upsert of refund rules using ON CONFLICT.
// This is useful for importing rules from templates.
func (r *CruiseRefundRuleRepository) UpsertBatch(rules []model.CruiseRefundRule) error {
	if len(rules) == 0 {
		return nil
	}
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "sailing_id"}, {Name: "days_before_departure_min"}, {Name: "days_before_departure_max"}},
		DoUpdates: clause.AssignmentColumns([]string{"refund_percentage", "description", "sort_order", "status", "updated_at"}),
	}).Create(&rules).Error
}
