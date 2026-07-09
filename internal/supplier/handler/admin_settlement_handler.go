package handler

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/shared/middleware"
	"github.com/travel-booking/server/internal/supplier/service"
)

// AdminSettlementHandler handles admin-side supplier settlement operations.
type AdminSettlementHandler struct {
	settlementSvc *service.SettlementService
	logger        *zap.Logger
}

// NewAdminSettlementHandler creates a new AdminSettlementHandler.
func NewAdminSettlementHandler(settlementSvc *service.SettlementService, logger *zap.Logger) *AdminSettlementHandler {
	return &AdminSettlementHandler{
		settlementSvc: settlementSvc,
		logger:        logger,
	}
}

// ListSettlements handles GET /api/v1/admin/suppliers/settlements.
func (h *AdminSettlementHandler) ListSettlements(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	status := c.DefaultQuery("status", "all")
	supplierID := parseIntDefault(c, "supplier_id", 0)
	page := parseIntDefault(c, "page", 1)
	pageSize := parseIntDefault(c, "pageSize", 20)

	settlements, total, err := h.settlementSvc.ListSettlements(tenantID, status, int64(supplierID), page, pageSize)
	if err != nil {
		h.logger.Error("failed to list settlements", zap.Error(err))
		response.ServerError(c, "failed to list settlements")
		return
	}

	response.OK(c, gin.H{
		"items": settlements,
		"total": total,
		"page":  page,
		"page_size": pageSize,
	})
}

// GenerateSettlementRequest is the request body for manual settlement generation.
type GenerateSettlementRequest struct {
	SupplierID  int64  `json:"supplier_id" binding:"required"`
	PeriodStart string `json:"period_start" binding:"required"`
	PeriodEnd   string `json:"period_end" binding:"required"`
}

// GenerateSettlement handles POST /api/v1/admin/suppliers/settlements/generate.
func (h *AdminSettlementHandler) GenerateSettlement(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)

	var req GenerateSettlementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	const dateLayout = "2006-01-02"
	start, err := time.Parse(dateLayout, req.PeriodStart)
	if err != nil {
		response.BadRequest(c, "invalid period_start format, expected YYYY-MM-DD")
		return
	}
	end, err := time.Parse(dateLayout, req.PeriodEnd)
	if err != nil {
		response.BadRequest(c, "invalid period_end format, expected YYYY-MM-DD")
		return
	}
	end = end.Add(24*time.Hour - time.Second)

	result, err := h.settlementSvc.GenerateSettlement(service.GenerateSettlementRequest{
		TenantID:    tenantID,
		SupplierID:  req.SupplierID,
		PeriodStart: start,
		PeriodEnd:   end,
	})
	if err != nil {
		h.logger.Error("failed to generate settlement", zap.Error(err))
		response.ServerError(c, "failed to generate settlement")
		return
	}

	response.OK(c, result)
}

// ApproveSettlementRequest is the request body for approving settlement payment.
type ApproveSettlementRequest struct {
	ApproverRole string `json:"approver_role" binding:"required,oneof=finance director"`
}

// ApproveSettlement handles POST /api/v1/admin/suppliers/settlements/:id/approve.
func (h *AdminSettlementHandler) ApproveSettlement(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	operatorID := middleware.GetUserID(c)

	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid settlement id")
		return
	}

	var req ApproveSettlementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	if err := h.settlementSvc.ApprovePayment(tenantID, id, operatorID, req.ApproverRole); err != nil {
		h.logger.Error("failed to approve settlement", zap.Int64("id", id), zap.Error(err))
		response.ServerError(c, "failed to approve settlement: "+err.Error())
		return
	}

	response.OKMessage(c, "settlement approved")
}

// ExecuteSettlementPaymentRequest is the request body for executing settlement payment.
type ExecuteSettlementPaymentRequest struct {
	VoucherURL string `json:"voucher_url" binding:"required,url"`
}

// ExecuteSettlementPayment handles POST /api/v1/admin/suppliers/settlements/:id/pay.
func (h *AdminSettlementHandler) ExecuteSettlementPayment(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)

	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid settlement id")
		return
	}

	var req ExecuteSettlementPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	if err := h.settlementSvc.ExecutePayment(tenantID, id, req.VoucherURL); err != nil {
		h.logger.Error("failed to execute settlement payment", zap.Int64("id", id), zap.Error(err))
		response.ServerError(c, "failed to execute settlement payment: "+err.Error())
		return
	}

	response.OKMessage(c, "settlement payment executed")
}

// ArchiveSettlement handles POST /api/v1/admin/suppliers/settlements/:id/archive.
func (h *AdminSettlementHandler) ArchiveSettlement(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)

	id, err := parseID(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid settlement id")
		return
	}

	if err := h.settlementSvc.ArchiveSettlement(tenantID, id); err != nil {
		h.logger.Error("failed to archive settlement", zap.Int64("id", id), zap.Error(err))
		response.ServerError(c, "failed to archive settlement: "+err.Error())
		return
	}

	response.OKMessage(c, "settlement archived")
}

