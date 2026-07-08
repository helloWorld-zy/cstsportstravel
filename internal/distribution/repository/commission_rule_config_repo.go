// Package repository provides data access for the Distribution domain.
package repository

import (
	"time"

	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/distribution/domain"
)

// CommissionRuleConfigRepository provides data access for CommissionRule (R046).
type CommissionRuleConfigRepository struct {
	db *gorm.DB
}

// NewCommissionRuleConfigRepository creates a new CommissionRuleConfigRepository.
func NewCommissionRuleConfigRepository(db *gorm.DB) *CommissionRuleConfigRepository {
	return &CommissionRuleConfigRepository{db: db}
}

// Create inserts a new commission rule.
func (r *CommissionRuleConfigRepository) Create(rule *domain.CommissionRule) error {
	return r.db.Create(rule).Error
}

// List returns all commission rules for a tenant, optionally filtered by scope type.
func (r *CommissionRuleConfigRepository) List(tenantID int64, scopeType string, page, pageSize int) ([]domain.CommissionRule, int64, error) {
	query := r.db.Model(&domain.CommissionRule{}).Where("tenant_id = ?", tenantID)
	if scopeType != "" {
		query = query.Where("scope_type = ?", scopeType)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rules []domain.CommissionRule
	err := query.Order("created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&rules).Error
	return rules, total, err
}

// findEffectiveByScope returns the highest-priority effective rule for a given scope.
func (r *CommissionRuleConfigRepository) findEffectiveByScope(tenantID int64, scopeType string, scopeID *int64) (*domain.CommissionRule, error) {
	var rule domain.CommissionRule
	query := r.db.Where("tenant_id = ? AND scope_type = ? AND status = ? AND effective_from <= ?",
		tenantID, scopeType, domain.CommissionRuleStatusActive, time.Now())
	if scopeID != nil {
		query = query.Where("scope_id = ?", *scopeID)
	} else {
		query = query.Where("scope_id IS NULL")
	}
	err := query.Where("(effective_to IS NULL OR effective_to > ?)", time.Now()).
		Order("effective_from DESC").
		First(&rule).Error
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

// DefaultLevel1Rate / DefaultLevel2Rate are used when no rule is configured at all.
const (
	DefaultLevel1Rate = 10.0
	DefaultLevel2Rate = 5.0
)

// FindApplicableRates resolves the level1/level2 commission rates for an order,
// following the priority chain product > category > global (R046).
func (r *CommissionRuleConfigRepository) FindApplicableRates(tenantID int64, categoryID, productID *int64) (level1Rate, level2Rate float64, err error) {
	if productID != nil {
		if rule, e := r.findEffectiveByScope(tenantID, domain.CommissionRuleScopeProduct, productID); e == nil {
			return rule.Level1Rate, rule.Level2Rate, nil
		}
	}
	if categoryID != nil {
		if rule, e := r.findEffectiveByScope(tenantID, domain.CommissionRuleScopeCategory, categoryID); e == nil {
			return rule.Level1Rate, rule.Level2Rate, nil
		}
	}
	if rule, e := r.findEffectiveByScope(tenantID, domain.CommissionRuleScopeGlobal, nil); e == nil {
		return rule.Level1Rate, rule.Level2Rate, nil
	}

	// No rule configured anywhere: fall back to documented defaults rather than
	// silently using an arbitrary literal (R046).
	return DefaultLevel1Rate, DefaultLevel2Rate, nil
}
