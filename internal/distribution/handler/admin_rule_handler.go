package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/distribution/domain"
	"github.com/travel-booking/server/internal/distribution/repository"
)

// AdminRuleHandler handles admin distribution rule configuration operations.
type AdminRuleHandler struct {
	db       *gorm.DB
	ruleRepo *repository.CommissionRuleConfigRepository
	logger   *zap.Logger
}

// NewAdminRuleHandler creates a new AdminRuleHandler.
func NewAdminRuleHandler(db *gorm.DB, logger *zap.Logger) *AdminRuleHandler {
	return &AdminRuleHandler{
		db:       db,
		ruleRepo: repository.NewCommissionRuleConfigRepository(db),
		logger:   logger,
	}
}

// CommissionRuleConfig represents a commission rule configuration.
type CommissionRuleConfig struct {
	ID           int64     `json:"id"`
	TenantID     int64     `json:"tenant_id"`
	ScopeType    string    `json:"scope_type"` // global, category, product
	ScopeID      *int64    `json:"scope_id,omitempty"`
	Level1Rate   float64   `json:"level1_rate"` // 0.1%-50%
	Level2Rate   float64   `json:"level2_rate"` // 0.1%-30%
	EffectiveFrom time.Time `json:"effective_from"`
	EffectiveTo   *time.Time `json:"effective_to,omitempty"`
	Status       string    `json:"status"`
	CreatedBy    int64     `json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
}

func toCommissionRuleConfig(r domain.CommissionRule) CommissionRuleConfig {
	return CommissionRuleConfig{
		ID:            r.ID,
		TenantID:      r.TenantID,
		ScopeType:     r.ScopeType,
		ScopeID:       r.ScopeID,
		Level1Rate:    r.Level1Rate,
		Level2Rate:    r.Level2Rate,
		EffectiveFrom: r.EffectiveFrom,
		EffectiveTo:   r.EffectiveTo,
		Status:        r.Status,
		CreatedBy:     r.CreatedBy,
		CreatedAt:     r.CreatedAt,
	}
}

// ListCommissionRules handles GET /api/v2/admin/distribution/commission-rules
// PRD §8.6.4: 三级佣金比例配置
func (h *AdminRuleHandler) ListCommissionRules(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	scopeType := c.Query("scope_type")
	page, pageSize := parsePagination(c)

	rules, total, err := h.ruleRepo.List(tenantID, scopeType, page, pageSize)
	if err != nil {
		h.logger.Error("failed to list commission rules", zap.Error(err))
		response.ServerError(c, "failed to list commission rules")
		return
	}

	configs := make([]CommissionRuleConfig, 0, len(rules))
	for _, r := range rules {
		configs = append(configs, toCommissionRuleConfig(r))
	}

	response.OK(c, gin.H{
		"rules": configs,
		"total": total,
	})
}

// parsePagination reads page/page_size query params with sane defaults.
func parsePagination(c *gin.Context) (page, pageSize int) {
	page = 1
	pageSize = 20
	if p, err := strconv.Atoi(c.Query("page")); err == nil && p > 0 {
		page = p
	}
	if ps, err := strconv.Atoi(c.Query("page_size")); err == nil && ps > 0 && ps <= 100 {
		pageSize = ps
	}
	return page, pageSize
}

// CreateCommissionRuleRequest represents the request body for creating a commission rule.
type CreateCommissionRuleRequest struct {
	ScopeType    string  `json:"scopeType" binding:"required,oneof=global category product"`
	ScopeID      *int64  `json:"scopeId"`
	Level1Rate   float64 `json:"level1Rate" binding:"required,min=0.1,max=50"`
	Level2Rate   float64 `json:"level2Rate" binding:"required,min=0.1,max=30"`
	EffectiveFrom time.Time `json:"effectiveFrom" binding:"required"`
	EffectiveTo   *time.Time `json:"effectiveTo"`
}

// CreateCommissionRule handles POST /api/v2/admin/distribution/commission-rules
// PRD §8.6.4: 一级佣金比例 ≥ 二级佣金比例
func (h *AdminRuleHandler) CreateCommissionRule(c *gin.Context) {
	var req CreateCommissionRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	// Validate: level1 rate >= level2 rate
	if req.Level2Rate > req.Level1Rate {
		response.BadRequest(c, "Level2 rate cannot exceed level1 rate")
		return
	}

	// Validate scope
	if req.ScopeType != "global" && req.ScopeID == nil {
		response.BadRequest(c, "Scope ID is required for category and product scope types")
		return
	}
	if req.ScopeType != "global" && req.ScopeID != nil && *req.ScopeID <= 0 {
		response.BadRequest(c, "Scope ID must be a positive integer for category and product scope types")
		return
	}

	adminID := middleware.GetUserID(c)
	rule := &domain.CommissionRule{
		TenantID:      middleware.GetTenantID(c),
		ScopeType:     req.ScopeType,
		ScopeID:       req.ScopeID,
		Level1Rate:    req.Level1Rate,
		Level2Rate:    req.Level2Rate,
		EffectiveFrom: req.EffectiveFrom,
		EffectiveTo:   req.EffectiveTo,
		Status:        domain.CommissionRuleStatusActive,
		CreatedBy:     adminID,
	}
	if err := h.ruleRepo.Create(rule); err != nil {
		h.logger.Error("failed to create commission rule", zap.Error(err))
		response.ServerError(c, "failed to create commission rule")
		return
	}

	response.Created(c, toCommissionRuleConfig(*rule))
}

// SettlementRuleConfig represents settlement rule configuration.
type SettlementRuleConfig struct {
	DomesticFreezeDays  int     `json:"domestic_freeze_days"`  // 境内游 T+7
	OutboundFreezeDays  int     `json:"outbound_freeze_days"`  // 出境游 T+15
	CruiseFreezeDays    int     `json:"cruise_freeze_days"`    // 邮轮游 T+15
	MinWithdrawalAmount float64 `json:"min_withdrawal_amount"` // 最低提现门槛
	DailyWithdrawalLimit float64 `json:"daily_withdrawal_limit"` // 单日提现上限
	AutoSettlement      bool    `json:"auto_settlement"`       // 自动结算开关
}

// UpdateSettlementRules handles PUT /api/v2/admin/distribution/settlement-rules
func (h *AdminRuleHandler) UpdateSettlementRules(c *gin.Context) {
	var req SettlementRuleConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid request: " + err.Error()})
		return
	}

	// Validate
	if req.DomesticFreezeDays < 1 {
		req.DomesticFreezeDays = 7
	}
	if req.OutboundFreezeDays < 1 {
		req.OutboundFreezeDays = 15
	}
	if req.CruiseFreezeDays < 1 {
		req.CruiseFreezeDays = 15
	}
	if req.MinWithdrawalAmount < 100 {
		req.MinWithdrawalAmount = 100
	}

	// TODO: Save to database
	// TODO: Log audit trail

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "Settlement rules updated",
		"data":    req,
	})
}
