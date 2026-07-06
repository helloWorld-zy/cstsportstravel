package handler

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/cruise/repository"
	"github.com/travel-booking/server/internal/cruise/service"
)

// CruiseRefundRuleHandler handles HTTP requests for cruise refund rule management.
type CruiseRefundRuleHandler struct {
	ruleSvc   *service.CruiseRefundRuleService
	refundSvc *service.CruiseRefundService
	logger    *zap.Logger
}

// NewCruiseRefundRuleHandler creates a new CruiseRefundRuleHandler.
func NewCruiseRefundRuleHandler(
	ruleSvc *service.CruiseRefundRuleService,
	refundSvc *service.CruiseRefundService,
	logger *zap.Logger,
) *CruiseRefundRuleHandler {
	return &CruiseRefundRuleHandler{
		ruleSvc:   ruleSvc,
		refundSvc: refundSvc,
		logger:    logger,
	}
}

// CreateRule handles POST /api/v1/admin/cruise-refund-rules.
func (h *CruiseRefundRuleHandler) CreateRule(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	var req service.CreateRefundRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	rule, err := h.ruleSvc.Create(tenantID, req)
	if err != nil {
		h.logger.Error("failed to create refund rule", zap.Error(err))
		response.ServerError(c, "failed to create refund rule: "+err.Error())
		return
	}

	response.OK(c, gin.H{"id": rule.ID})
}

// ListRules handles GET /api/v1/admin/cruise-refund-rules.
func (h *CruiseRefundRuleHandler) ListRules(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	filter := repository.RefundRuleFilter{
		Page:     page,
		PageSize: pageSize,
	}

	if sailingIDStr := c.Query("sailing_id"); sailingIDStr != "" {
		sailingID, err := strconv.ParseInt(sailingIDStr, 10, 64)
		if err == nil {
			filter.SailingID = &sailingID
		}
	}
	if status := c.Query("status"); status != "" {
		filter.Status = &status
	}

	rules, total, err := h.ruleSvc.List(tenantID, filter)
	if err != nil {
		h.logger.Error("failed to list refund rules", zap.Error(err))
		response.ServerError(c, "failed to list rules")
		return
	}

	response.OK(c, gin.H{
		"items":     rules,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetRule handles GET /api/v1/admin/cruise-refund-rules/:id.
func (h *CruiseRefundRuleHandler) GetRule(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid rule id")
		return
	}

	rule, err := h.ruleSvc.Get(tenantID, id)
	if err != nil {
		response.NotFound(c, "refund rule not found")
		return
	}

	response.OK(c, rule)
}

// GetBySailingID handles GET /api/v1/admin/cruise-refund-rules/by-sailing/:sailing_id.
func (h *CruiseRefundRuleHandler) GetBySailingID(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	sailingID, err := parseID(c, "sailing_id")
	if err != nil {
		response.BadRequest(c, "invalid sailing id")
		return
	}

	includeAll := c.Query("include_inactive") == "true"
	var rules interface{}
	if includeAll {
		rules, err = h.ruleSvc.GetAllBySailingID(tenantID, sailingID)
	} else {
		rules, err = h.ruleSvc.GetBySailingID(tenantID, sailingID)
	}
	if err != nil {
		h.logger.Error("failed to get refund rules by sailing", zap.Error(err))
		response.ServerError(c, "failed to get rules")
		return
	}

	response.OK(c, gin.H{"items": rules})
}

// UpdateRule handles PUT /api/v1/admin/cruise-refund-rules/:id.
func (h *CruiseRefundRuleHandler) UpdateRule(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid rule id")
		return
	}

	var req service.UpdateRefundRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	rule, err := h.ruleSvc.Update(tenantID, id, req)
	if err != nil {
		h.logger.Error("failed to update refund rule", zap.Error(err))
		response.ServerError(c, "failed to update rule: "+err.Error())
		return
	}

	response.OK(c, rule)
}

// DeleteRule handles DELETE /api/v1/admin/cruise-refund-rules/:id.
func (h *CruiseRefundRuleHandler) DeleteRule(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid rule id")
		return
	}

	if err := h.ruleSvc.Delete(tenantID, id); err != nil {
		h.logger.Error("failed to delete refund rule", zap.Error(err))
		response.ServerError(c, "failed to delete rule")
		return
	}

	response.OKMessage(c, "refund rule deleted")
}

// SetSailingRules handles POST /api/v1/admin/cruise-refund-rules/by-sailing/:sailing_id.
func (h *CruiseRefundRuleHandler) SetSailingRules(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	sailingID, err := parseID(c, "sailing_id")
	if err != nil {
		response.BadRequest(c, "invalid sailing id")
		return
	}

	var req service.SetSailingRefundRulesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	rules, err := h.ruleSvc.SetSailingRules(tenantID, sailingID, req)
	if err != nil {
		h.logger.Error("failed to set sailing refund rules", zap.Error(err))
		response.ServerError(c, "failed to set rules: "+err.Error())
		return
	}

	response.OK(c, gin.H{"items": rules})
}

// InitDefaultRules handles POST /api/v1/admin/cruise-refund-rules/by-sailing/:sailing_id/init-defaults.
func (h *CruiseRefundRuleHandler) InitDefaultRules(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	sailingID, err := parseID(c, "sailing_id")
	if err != nil {
		response.BadRequest(c, "invalid sailing id")
		return
	}

	rules, err := h.ruleSvc.InitDefaultRules(tenantID, sailingID)
	if err != nil {
		h.logger.Error("failed to init default refund rules", zap.Error(err))
		response.ServerError(c, "failed to init defaults: "+err.Error())
		return
	}

	response.OK(c, gin.H{"items": rules})
}

// CalculateRefund handles POST /api/v1/admin/cruise-refund-rules/calculate.
func (h *CruiseRefundRuleHandler) CalculateRefund(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	var req struct {
		SailingID       int64  `json:"sailing_id" binding:"required"`
		DepartureDate   string `json:"departure_date" binding:"required"`
		OriginalAmount  int64  `json:"original_amount_cents" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	departureDate, err := parseTime(req.DepartureDate)
	if err != nil {
		response.BadRequest(c, "invalid departure_date format, use YYYY-MM-DD")
		return
	}

	result, err := h.ruleSvc.CalculateRefund(tenantID, req.SailingID, departureDate, req.OriginalAmount)
	if err != nil {
		h.logger.Error("failed to calculate refund", zap.Error(err))
		response.ServerError(c, "calculation failed: "+err.Error())
		return
	}

	response.OK(c, result)
}

// --- Refund request endpoints ---

// SubmitRefund handles POST /api/v1/admin/cruise-refund-rules/refund-requests.
func (h *CruiseRefundRuleHandler) SubmitRefund(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	var req service.SubmitRefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	refundReq, err := h.refundSvc.SubmitRefund(tenantID, req)
	if err != nil {
		h.logger.Error("failed to submit refund request", zap.Error(err))
		response.ServerError(c, "failed to submit refund: "+err.Error())
		return
	}

	response.OK(c, gin.H{"id": refundReq.ID})
}

// ListRefundRequests handles GET /api/v1/admin/cruise-refund-rules/refund-requests.
func (h *CruiseRefundRuleHandler) ListRefundRequests(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	var sailingID *int64
	if sidStr := c.Query("sailing_id"); sidStr != "" {
		sid, err := strconv.ParseInt(sidStr, 10, 64)
		if err == nil {
			sailingID = &sid
		}
	}
	var status *string
	if s := c.Query("status"); s != "" {
		status = &s
	}

	reqs, total, err := h.refundSvc.ListRefundRequests(tenantID, sailingID, status, page, pageSize)
	if err != nil {
		h.logger.Error("failed to list refund requests", zap.Error(err))
		response.ServerError(c, "failed to list refund requests")
		return
	}

	response.OK(c, gin.H{
		"items":     reqs,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetRefundRequest handles GET /api/v1/admin/cruise-refund-rules/refund-requests/:id.
func (h *CruiseRefundRuleHandler) GetRefundRequest(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid refund request id")
		return
	}

	req, err := h.refundSvc.GetRefundRequest(tenantID, id)
	if err != nil {
		response.NotFound(c, "refund request not found")
		return
	}

	response.OK(c, req)
}

// ReviewRefund handles PUT /api/v1/admin/cruise-refund-rules/refund-requests/:id/review.
func (h *CruiseRefundRuleHandler) ReviewRefund(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	if tenantID == 0 {
		response.Unauthorized(c, "tenant context required")
		return
	}

	refundID, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid refund request id")
		return
	}

	userID := middleware.GetUserID(c)

	var req service.ReviewRefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	refundReq, err := h.refundSvc.ReviewRefund(tenantID, refundID, userID, req)
	if err != nil {
		h.logger.Error("failed to review refund request", zap.Error(err))
		response.ServerError(c, "failed to review: "+err.Error())
		return
	}

	response.OK(c, refundReq)
}

// parseTime parses a date string in YYYY-MM-DD format.
func parseTime(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}
