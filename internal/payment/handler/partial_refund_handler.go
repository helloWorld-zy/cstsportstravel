// Package handler provides HTTP handlers for the Payment domain.
//
// This file implements the partial refund API per FR-166:
//   - Amount validation (cumulative refund ≤ paid amount)
//   - Original-channel return
//   - Support for multiple partial refunds
package handler

import (
	"context"
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	paymentservice "github.com/travel-booking/server/internal/payment/service"
)

// PartialRefundService defines the interface for partial refund operations.
type PartialRefundService interface {
	CreatePartialRefund(ctx context.Context, tenantID, userID int64, orderNo string, amount int64, reason, reasonCategory string, attachments []string) (*paymentservice.PartialRefundResult, error)
	GetRefundPreview(ctx context.Context, tenantID, userID int64, orderNo string) (*paymentservice.RefundPreview, error)
	ListRefunds(ctx context.Context, tenantID int64, status string, page, pageSize int) ([]paymentservice.PartialRefundListItem, int64, error)
	ApproveRefund(ctx context.Context, tenantID, refundID, operatorID int64, note string) error
	RejectRefund(ctx context.Context, tenantID, refundID, operatorID int64, reason string) error
}

// PartialRefundHandler handles partial refund HTTP requests.
type PartialRefundHandler struct {
	svc    PartialRefundService
	logger *zap.Logger
}

// NewPartialRefundHandler creates a new PartialRefundHandler.
func NewPartialRefundHandler(svc PartialRefundService, logger *zap.Logger) *PartialRefundHandler {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &PartialRefundHandler{svc: svc, logger: logger}
}

// ApplyRefundInput is the request body for applying a partial refund.
type ApplyRefundInput struct {
	OrderNo        string   `json:"orderNo" binding:"required"`
	RefundAmount   int64    `json:"refundAmount" binding:"required,gt=0"`
	Reason         string   `json:"reason" binding:"required"`
	ReasonCategory string   `json:"reasonCategory"`
	Attachments    []string `json:"attachments"`
}

// HandleApplyRefund handles POST /api/v1/refunds/apply.
func (h *PartialRefundHandler) HandleApplyRefund(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "authentication required")
		return
	}

	var input ApplyRefundInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "invalid input: "+err.Error())
		return
	}

	validCategories := map[string]bool{
		"user_request":   true,
		"visa_rejected":  true,
		"force_majeure":  true,
		"supplier_issue": true,
	}
	if input.ReasonCategory != "" && !validCategories[input.ReasonCategory] {
		response.BadRequest(c, "invalid reason category")
		return
	}

	result, err := h.svc.CreatePartialRefund(c.Request.Context(), middleware.GetTenantID(c), userID, input.OrderNo, input.RefundAmount, input.Reason, input.ReasonCategory, input.Attachments)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.OK(c, result)
}

// HandleRefundPreview handles GET /api/v1/orders/{orderNo}/refund-preview.
func (h *PartialRefundHandler) HandleRefundPreview(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "authentication required")
		return
	}

	orderNo := c.Param("id")
	if orderNo == "" {
		response.BadRequest(c, "order number required")
		return
	}

	preview, err := h.svc.GetRefundPreview(c.Request.Context(), middleware.GetTenantID(c), userID, orderNo)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.OK(c, preview)
}

// HandleAdminRefundList handles GET /api/v1/admin/partial-refunds.
func (h *PartialRefundHandler) HandleAdminRefundList(c *gin.Context) {
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	if pageSize < 1 {
		pageSize = 20
	}

	items, total, err := h.svc.ListRefunds(c.Request.Context(), middleware.GetTenantID(c), status, page, pageSize)
	if err != nil {
		h.logger.Error("failed to list refunds", zap.Error(err))
		response.ServerError(c, "failed to list refunds")
		return
	}

	response.OK(c, gin.H{
		"items": items,
		"total": total,
	})
}

// HandleAdminRefundApprove handles POST /api/v1/admin/partial-refunds/{id}/approve.
func (h *PartialRefundHandler) HandleAdminRefundApprove(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "refund id required")
		return
	}

	operatorID := middleware.GetUserID(c)
	if operatorID == 0 {
		response.Unauthorized(c, "authentication required")
		return
	}

	var input struct {
		Action         string  `json:"action" binding:"required,oneof=approve reject"`
		AdjustedAmount float64 `json:"adjustedAmount"`
		Reason         string  `json:"reason"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "invalid input: "+err.Error())
		return
	}

	// Adjusted amounts are currently accepted but not applied to keep the refund
	// flow idempotent and avoid bypassing cumulative limit checks. Log for audit.
	if input.AdjustedAmount > 0 {
		h.logger.Info("admin refund approval ignored adjusted amount",
			zap.Int64("refund_id", id),
			zap.Float64("adjusted_amount", input.AdjustedAmount),
		)
	}

	tenantID := middleware.GetTenantID(c)
	switch input.Action {
	case "approve":
		if err := h.svc.ApproveRefund(c.Request.Context(), tenantID, id, operatorID, input.Reason); err != nil {
			h.handleError(c, err)
			return
		}
		response.OKMessage(c, "refund approved")
	case "reject":
		if err := h.svc.RejectRefund(c.Request.Context(), tenantID, id, operatorID, input.Reason); err != nil {
			h.handleError(c, err)
			return
		}
		response.OKMessage(c, "refund rejected")
	}
}

// handleError maps partial refund service errors to HTTP responses.
func (h *PartialRefundHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, paymentservice.ErrPartialRefundOrderNotFound):
		response.NotFound(c, "order not found")
	case errors.Is(err, paymentservice.ErrPartialRefundNotAllowed):
		response.BadRequest(c, "order is not eligible for refund")
	case errors.Is(err, paymentservice.ErrPartialRefundAmountInvalid),
		errors.Is(err, paymentservice.ErrPartialRefundLimitExceeded):
		response.BadRequest(c, err.Error())
	case errors.Is(err, paymentservice.ErrPartialRefundInProgress):
		response.Conflict(c, "a refund is already in progress")
	default:
		h.logger.Error("partial refund operation failed", zap.Error(err))
		response.ServerError(c, "refund operation failed")
	}
}
