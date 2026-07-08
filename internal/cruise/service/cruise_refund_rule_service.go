package service

import (
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
	"github.com/travel-booking/server/internal/cruise/repository"
)

// CruiseRefundRuleService provides business logic for cruise refund rule management.
type CruiseRefundRuleService struct {
	ruleRepo *repository.CruiseRefundRuleRepository
	sailRepo *repository.SailingRepository
	logger   *zap.Logger
}

// NewCruiseRefundRuleService creates a new CruiseRefundRuleService.
func NewCruiseRefundRuleService(
	ruleRepo *repository.CruiseRefundRuleRepository,
	sailRepo *repository.SailingRepository,
	logger *zap.Logger,
) *CruiseRefundRuleService {
	return &CruiseRefundRuleService{
		ruleRepo: ruleRepo,
		sailRepo: sailRepo,
		logger:   logger,
	}
}

// CreateRefundRuleRequest holds the request body for creating a refund rule.
type CreateRefundRuleRequest struct {
	SailingID              int64   `json:"sailing_id" binding:"required"`
	DaysBeforeDepartureMin int     `json:"days_before_departure_min" binding:"min=0"`
	DaysBeforeDepartureMax int     `json:"days_before_departure_max" binding:"required,min=1"`
	RefundPercentage       float64 `json:"refund_percentage" binding:"required,min=0,max=100"`
	Description            string  `json:"description" binding:"max=200"`
	SortOrder              int     `json:"sort_order"`
}

// UpdateRefundRuleRequest holds the request body for updating a refund rule.
type UpdateRefundRuleRequest struct {
	DaysBeforeDepartureMin *int     `json:"days_before_departure_min" binding:"omitempty,min=0"`
	DaysBeforeDepartureMax *int     `json:"days_before_departure_max" binding:"omitempty,min=1"`
	RefundPercentage       *float64 `json:"refund_percentage" binding:"omitempty,min=0,max=100"`
	Description            *string  `json:"description" binding:"omitempty,max=200"`
	SortOrder              *int     `json:"sort_order"`
	Status                 *string  `json:"status" binding:"omitempty,oneof=active inactive"`
}

// SetSailingRefundRulesRequest holds the request for replacing all refund rules for a sailing.
type SetSailingRefundRulesRequest struct {
	Rules []CreateRefundRuleRequest `json:"rules" binding:"required,min=1"`
}

// RefundCalculationResult holds the result of a refund calculation.
type RefundCalculationResult struct {
	SailingID           int64   `json:"sailing_id"`
	DepartureDate       string  `json:"departure_date"`
	DaysBeforeDeparture int     `json:"days_before_departure"`
	OriginalAmountCents int64   `json:"original_amount_cents"`
	RefundPercentage    float64 `json:"refund_percentage"`
	RefundAmountCents   int64   `json:"refund_amount_cents"`
	DeductedAmountCents int64   `json:"deducted_amount_cents"`
	RuleDescription     string  `json:"rule_description"`
	RuleID              int64   `json:"rule_id"`
}

// Create creates a new refund rule after validation.
func (s *CruiseRefundRuleService) Create(tenantID int64, req CreateRefundRuleRequest) (*model.CruiseRefundRule, error) {
	// Validate sailing exists
	sailing, err := s.sailRepo.FindByID(tenantID, req.SailingID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("sailing %d not found", req.SailingID)
		}
		return nil, err
	}
	_ = sailing

	rule := &model.CruiseRefundRule{
		TenantID:               tenantID,
		SailingID:              req.SailingID,
		DaysBeforeDepartureMin: req.DaysBeforeDepartureMin,
		DaysBeforeDepartureMax: req.DaysBeforeDepartureMax,
		RefundPercentage:       req.RefundPercentage,
		Description:            req.Description,
		SortOrder:              req.SortOrder,
		Status:                 model.RefundRuleStatusActive,
	}

	if err := rule.Validate(); err != nil {
		return nil, err
	}

	if err := s.ruleRepo.Create(rule); err != nil {
		s.logger.Error("failed to create refund rule", zap.Error(err))
		return nil, err
	}

	s.logger.Info("refund rule created",
		zap.Int64("tenant_id", tenantID),
		zap.Int64("sailing_id", req.SailingID),
		zap.Int64("rule_id", rule.ID),
	)

	return rule, nil
}

// Get returns a refund rule by ID.
func (s *CruiseRefundRuleService) Get(tenantID, id int64) (*model.CruiseRefundRule, error) {
	return s.ruleRepo.FindByID(tenantID, id)
}

// GetBySailingID returns all active refund rules for a sailing.
func (s *CruiseRefundRuleService) GetBySailingID(tenantID, sailingID int64) ([]model.CruiseRefundRule, error) {
	return s.ruleRepo.FindBySailingID(tenantID, sailingID)
}

// GetAllBySailingID returns all refund rules (including inactive) for a sailing.
func (s *CruiseRefundRuleService) GetAllBySailingID(tenantID, sailingID int64) ([]model.CruiseRefundRule, error) {
	return s.ruleRepo.FindAllBySailingID(tenantID, sailingID)
}

// Update updates a refund rule.
func (s *CruiseRefundRuleService) Update(tenantID, id int64, req UpdateRefundRuleRequest) (*model.CruiseRefundRule, error) {
	rule, err := s.ruleRepo.FindByID(tenantID, id)
	if err != nil {
		return nil, err
	}

	if req.DaysBeforeDepartureMin != nil {
		rule.DaysBeforeDepartureMin = *req.DaysBeforeDepartureMin
	}
	if req.DaysBeforeDepartureMax != nil {
		rule.DaysBeforeDepartureMax = *req.DaysBeforeDepartureMax
	}
	if req.RefundPercentage != nil {
		rule.RefundPercentage = *req.RefundPercentage
	}
	if req.Description != nil {
		rule.Description = *req.Description
	}
	if req.SortOrder != nil {
		rule.SortOrder = *req.SortOrder
	}
	if req.Status != nil {
		rule.Status = *req.Status
	}

	if err := rule.Validate(); err != nil {
		return nil, err
	}

	if err := s.ruleRepo.Update(rule); err != nil {
		s.logger.Error("failed to update refund rule", zap.Error(err))
		return nil, err
	}

	return rule, nil
}

// Delete removes a refund rule.
func (s *CruiseRefundRuleService) Delete(tenantID, id int64) error {
	return s.ruleRepo.Delete(tenantID, id)
}

// SetSailingRules replaces all refund rules for a sailing with the given set.
func (s *CruiseRefundRuleService) SetSailingRules(tenantID, sailingID int64, req SetSailingRefundRulesRequest) ([]model.CruiseRefundRule, error) {
	// Validate sailing exists
	sailing, err := s.sailRepo.FindByID(tenantID, sailingID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("sailing %d not found", sailingID)
		}
		return nil, err
	}
	_ = sailing

	// Validate all rules
	for i, r := range req.Rules {
		rule := model.CruiseRefundRule{
			DaysBeforeDepartureMin: r.DaysBeforeDepartureMin,
			DaysBeforeDepartureMax: r.DaysBeforeDepartureMax,
			RefundPercentage:       r.RefundPercentage,
		}
		if err := rule.Validate(); err != nil {
			return nil, fmt.Errorf("rule[%d]: %w", i, err)
		}
	}

	// Build model slice
	rules := make([]model.CruiseRefundRule, len(req.Rules))
	for i, r := range req.Rules {
		rules[i] = model.CruiseRefundRule{
			TenantID:               tenantID,
			SailingID:              sailingID,
			DaysBeforeDepartureMin: r.DaysBeforeDepartureMin,
			DaysBeforeDepartureMax: r.DaysBeforeDepartureMax,
			RefundPercentage:       r.RefundPercentage,
			Description:            r.Description,
			SortOrder:              r.SortOrder,
			Status:                 model.RefundRuleStatusActive,
		}
	}

	if err := s.ruleRepo.UpsertBySailingID(tenantID, sailingID, rules); err != nil {
		s.logger.Error("failed to set sailing refund rules", zap.Error(err))
		return nil, err
	}

	s.logger.Info("sailing refund rules updated",
		zap.Int64("tenant_id", tenantID),
		zap.Int64("sailing_id", sailingID),
		zap.Int("rule_count", len(rules)),
	)

	return rules, nil
}

// List returns a paginated list of refund rules.
func (s *CruiseRefundRuleService) List(tenantID int64, filter repository.RefundRuleFilter) ([]model.CruiseRefundRule, int64, error) {
	return s.ruleRepo.List(tenantID, filter)
}

// InitDefaultRules creates the default four-tier refund rules for a sailing.
func (s *CruiseRefundRuleService) InitDefaultRules(tenantID, sailingID int64) ([]model.CruiseRefundRule, error) {
	defaults := model.DefaultCruiseRefundRules(sailingID)
	for i := range defaults {
		defaults[i].TenantID = tenantID
	}

	if err := s.ruleRepo.UpsertBySailingID(tenantID, sailingID, defaults); err != nil {
		s.logger.Error("failed to init default refund rules", zap.Error(err))
		return nil, err
	}

	return defaults, nil
}

// CalculateRefund calculates the refund amount for an order based on the sailing's refund rules.
// Parameters:
//   - tenantID: tenant context
//   - sailingID: the sailing the order belongs to
//   - departureDate: the sailing's departure date
//   - originalAmountCents: the original paid amount in cents
//
// Returns the calculation result with refund amount and matched rule details.
func (s *CruiseRefundRuleService) CalculateRefund(
	tenantID int64,
	sailingID int64,
	departureDate time.Time,
	originalAmountCents int64,
) (*RefundCalculationResult, error) {
	// Get active rules for this sailing
	rules, err := s.ruleRepo.FindBySailingID(tenantID, sailingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get refund rules: %w", err)
	}

	if len(rules) == 0 {
		return nil, fmt.Errorf("no refund rules configured for sailing %d", sailingID)
	}

	// Calculate days before departure using calendar-day truncation (R164).
	now := time.Now()
	daysBefore := daysBetweenCalendar(now, departureDate)
	if daysBefore < 0 {
		daysBefore = 0 // already departed
	}

	// Find matching rule
	matched := model.MatchRefundRule(rules, daysBefore)
	if matched == nil {
		return nil, fmt.Errorf("no matching refund rule for %d days before departure (sailing %d)", daysBefore, sailingID)
	}

	// Calculate refund amount
	refundAmount := int64(float64(originalAmountCents) * matched.RefundPercentage / 100.0)
	deductedAmount := originalAmountCents - refundAmount

	return &RefundCalculationResult{
		SailingID:           sailingID,
		DepartureDate:       departureDate.Format("2006-01-02"),
		DaysBeforeDeparture: daysBefore,
		OriginalAmountCents: originalAmountCents,
		RefundPercentage:    matched.RefundPercentage,
		RefundAmountCents:   refundAmount,
		DeductedAmountCents: deductedAmount,
		RuleDescription:     matched.Description,
		RuleID:              matched.ID,
	}, nil
}

// daysBetweenCalendar returns the number of whole calendar days from `from` to
// `to` (to - from). If from and to are on the same calendar day, it returns 0.
// It truncates both times to the date component in their respective locations
// before subtracting, so the same-day check does not depend on the time of day.
func daysBetweenCalendar(from, to time.Time) int {
	fromDate := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, from.Location())
	toDate := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, to.Location())
	return int(toDate.Sub(fromDate).Hours() / 24)
}
