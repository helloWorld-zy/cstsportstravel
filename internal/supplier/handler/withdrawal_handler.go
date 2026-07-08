package handler

import (
	"context"
	"errors"
	"math"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/shared/middleware"
	"github.com/travel-booking/server/internal/supplier/model"
	"github.com/travel-booking/server/internal/supplier/repository"
	"github.com/travel-booking/server/internal/supplier/service"
)

// WithdrawalService defines the business logic required by WithdrawalHandler.
type WithdrawalService interface {
	ApplyWithdrawal(ctx context.Context, tenantID, supplierID, bankAccountID, amountCents int64) (*model.SupplierWithdrawal, error)
	ListWithdrawals(tenantID, supplierID int64, status string, page, pageSize int) ([]model.SupplierWithdrawal, int64, error)
}

// WithdrawalHandler handles supplier withdrawal requests.
type WithdrawalHandler struct {
	supplierRepo *repository.SupplierRepository
	svc          WithdrawalService
	logger       *zap.Logger
}

// NewWithdrawalHandler creates a new WithdrawalHandler.
func NewWithdrawalHandler(supplierRepo *repository.SupplierRepository, svc WithdrawalService, logger *zap.Logger) *WithdrawalHandler {
	return &WithdrawalHandler{
		supplierRepo: supplierRepo,
		svc:          svc,
		logger:       logger,
	}
}

// WithdrawalRequest represents a withdrawal application request.
type WithdrawalRequest struct {
	Amount        float64 `json:"amount" binding:"required,gt=0"`
	BankAccountID int64   `json:"bankAccountId"`
}

// ApplyWithdrawal handles POST /api/v2/supplier/withdrawals.
func (h *WithdrawalHandler) ApplyWithdrawal(c *gin.Context) {
	var req WithdrawalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	tenantID := middleware.GetTenantID(c)
	supplierID := getSupplierID(c)

	supplier, err := h.supplierRepo.FindByID(tenantID, supplierID)
	if err != nil {
		response.NotFound(c, "supplier not found")
		return
	}

	if !supplier.IsActive() {
		response.BusinessError(c, response.CodeForbidden, "supplier account is not active")
		return
	}

	// Check available balance
	amountCents := int64(math.Round(req.Amount * 100))
	withdrawal, err := h.svc.ApplyWithdrawal(c.Request.Context(), tenantID, supplierID, req.BankAccountID, amountCents)
	if err != nil {
		if errors.Is(err, service.ErrInsufficientBalance) {
			response.BusinessError(c, response.CodeInsufficient, "insufficient balance")
			return
		}
		h.logger.Error("withdrawal application failed", zap.Error(err))
		response.ServerError(c, "withdrawal application failed")
		return
	}

	response.OK(c, gin.H{
		"withdrawal_no": withdrawal.WithdrawalNo,
		"amount":        withdrawal.Amount,
		"status":        withdrawal.Status,
	})
}

// ListWithdrawals handles GET /api/v2/supplier/withdrawals.
func (h *WithdrawalHandler) ListWithdrawals(c *gin.Context) {
	tenantID := middleware.GetTenantID(c)
	supplierID := getSupplierID(c)
	status := c.DefaultQuery("status", "all")
	page := parseIntDefault(c, "page", 1)
	pageSize := parseIntDefault(c, "pageSize", 20)

	items, total, err := h.svc.ListWithdrawals(tenantID, supplierID, status, page, pageSize)
	if err != nil {
		h.logger.Error("list withdrawals failed", zap.Error(err))
		response.ServerError(c, "list withdrawals failed")
		return
	}

	response.OK(c, gin.H{
		"items": items,
		"total": total,
	})
}
