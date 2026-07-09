package service

import (
	"context"
	"fmt"
	"math"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	orderrepo "github.com/travel-booking/server/internal/order/repository"
	paymentmodel "github.com/travel-booking/server/internal/payment/model"
	paymentrepo "github.com/travel-booking/server/internal/payment/repository"
	"github.com/travel-booking/server/internal/supplier/model"
	"github.com/travel-booking/server/internal/supplier/repository"
)

// Settlement approval role constants.
const (
	ApproverRoleFinance  = "finance"
	ApproverRoleDirector = "director"
)

// Settlement amount thresholds (yuan).
const (
	Tier1ThresholdYuan = 10000
	Tier2ThresholdYuan = 50000
)

const fenPerYuan = 100

// SettlementService implements the 5-step settlement flow.
// Step 1: Auto-generate settlement statement
// Step 2: Supplier 7-day review (confirm or dispute)
// Step 3: Payment approval (tiered by amount)
// Step 4: Execute bank transfer and upload voucher
// Step 5: Archive
type SettlementService struct {
	settlementRepo *repository.SettlementRepository
	supplierRepo   *repository.SupplierRepository
	orderRepo      *orderrepo.OrderRepository
	paymentRepo    *paymentrepo.PaymentRepository
	db             *gorm.DB
	logger         *zap.Logger
}

// NewSettlementService creates a new SettlementService.
func NewSettlementService(
	settlementRepo *repository.SettlementRepository,
	supplierRepo *repository.SupplierRepository,
	orderRepo *orderrepo.OrderRepository,
	paymentRepo *paymentrepo.PaymentRepository,
	db *gorm.DB,
	logger *zap.Logger,
) *SettlementService {
	return &SettlementService{
		settlementRepo: settlementRepo,
		supplierRepo:   supplierRepo,
		orderRepo:      orderRepo,
		paymentRepo:    paymentRepo,
		db:             db,
		logger:         logger,
	}
}

// GenerateSettlementRequest contains the data needed to generate a settlement.
type GenerateSettlementRequest struct {
	TenantID    int64
	SupplierID  int64
	PeriodStart time.Time
	PeriodEnd   time.Time
}

// GenerateResult contains the result of settlement generation.
type GenerateResult struct {
	SettlementNo  string `json:"settlement_no"`
	OrderCount    int    `json:"order_count"`
	TotalAmount   int64  `json:"total_amount"`   // cents
	PayableAmount int64  `json:"payable_amount"` // cents
}

// GenerateSettlement creates a new settlement statement (Step 1).
// Called by Asynq scheduled task at the end of each settlement cycle.
func (s *SettlementService) GenerateSettlement(req GenerateSettlementRequest) (*GenerateResult, error) {
	supplier, err := s.supplierRepo.FindByID(req.TenantID, req.SupplierID)
	if err != nil {
		return nil, fmt.Errorf("supplier not found: %w", err)
	}

	settlementNo, err := s.settlementRepo.GenerateSettlementNo(supplier.SupplierNo)
	if err != nil {
		return nil, fmt.Errorf("generate settlement number: %w", err)
	}

	// Aggregate real order/refund data for the period (amounts in cents).
	agg, err := s.aggregatePeriodData(req.TenantID, req.SupplierID, req.PeriodStart, req.PeriodEnd)
	if err != nil {
		return nil, fmt.Errorf("aggregate period data: %w", err)
	}

	// Determine supplier commission rate (platform commission rate) in basis points.
	rateBps := int64(0)
	if supplier.CommissionRate != nil {
		rateBps = int64(math.Round(*supplier.CommissionRate * 100))
	}

	platformCommission := calcCommission(agg.OrderTotalAmountCents, rateBps)
	refundCommissionDeduct := calcCommission(agg.RefundAmountCents, rateBps)
	payableAmount := agg.OrderTotalAmountCents - agg.RefundAmountCents - platformCommission + refundCommissionDeduct
	if payableAmount < 0 {
		payableAmount = 0
	}

	now := time.Now()
	reviewDeadline := now.Add(7 * 24 * time.Hour)
	settlement := &model.SettlementStatement{
		TenantID:               req.TenantID,
		SettlementNo:           settlementNo,
		SupplierID:             req.SupplierID,
		PeriodStart:            req.PeriodStart,
		PeriodEnd:              req.PeriodEnd,
		OrderCount:             agg.OrderCount,
		OrderTotalAmount:       agg.OrderTotalAmountCents,
		RefundAmount:           agg.RefundAmountCents,
		PlatformCommission:     platformCommission,
		RefundCommissionDeduct: refundCommissionDeduct,
		PayableAmount:          payableAmount,
		Status:                 model.SettlementStatusPending,
		ReviewDeadline:         &reviewDeadline,
		CreatedAt:              now,
		UpdatedAt:              now,
	}

	if err := s.settlementRepo.Create(settlement); err != nil {
		return nil, fmt.Errorf("create settlement: %w", err)
	}

	s.logger.Info("settlement generated",
		zap.String("settlement_no", settlementNo),
		zap.Int64("supplier_id", req.SupplierID),
		zap.Int("order_count", settlement.OrderCount),
		zap.Int64("payable_amount", settlement.PayableAmount),
	)

	return &GenerateResult{
		SettlementNo:  settlementNo,
		OrderCount:    settlement.OrderCount,
		TotalAmount:   settlement.OrderTotalAmount,
		PayableAmount: settlement.PayableAmount,
	}, nil
}

// periodAggregation holds aggregated period data in integer cents.
type periodAggregation struct {
	OrderCount            int
	OrderTotalAmountCents int64
	RefundAmountCents     int64
}

// aggregatePeriodData aggregates order and refund data for a supplier in a period.
func (s *SettlementService) aggregatePeriodData(tenantID, supplierID int64, periodStart, periodEnd time.Time) (*periodAggregation, error) {
	ctx := context.Background()

	agg, err := s.orderRepo.AggregateSupplierSettlementData(ctx, tenantID, supplierID, periodStart, periodEnd)
	if err != nil {
		return nil, fmt.Errorf("aggregate supplier orders: %w", err)
	}

	var refundAmountCents int64
	if len(agg.OrderIDs) > 0 {
		refundAmountCents, err = s.paymentRepo.SumRefundAmountByOrderIDs(ctx, tenantID, agg.OrderIDs, periodStart, periodEnd, []string{paymentmodel.RefundStatusSuccess})
		if err != nil {
			return nil, fmt.Errorf("aggregate refunds: %w", err)
		}
	}

	return &periodAggregation{
		OrderCount:            agg.OrderCount,
		OrderTotalAmountCents: agg.OrderTotal,
		RefundAmountCents:     refundAmountCents,
	}, nil
}

// calcCommission computes the platform commission in cents from a basis-point rate.
func calcCommission(amountCents, rateBps int64) int64 {
	if amountCents == 0 || rateBps == 0 {
		return 0
	}
	return (amountCents*rateBps + 5000) / 10000
}

// CheckPendingReviewTimeout checks for settlements pending review > 7 days.
// Auto-escalates to operations manager if overdue.
func (s *SettlementService) CheckPendingReviewTimeout() error {
	settlements, err := s.settlementRepo.ListPendingReview(0, 7)
	if err != nil {
		return err
	}

	for _, settlement := range settlements {
		s.logger.Warn("settlement review timeout",
			zap.String("settlement_no", settlement.SettlementNo),
			zap.Int64("supplier_id", settlement.SupplierID),
		)
		// TODO: send escalation notification
	}

	return nil
}

// ApprovePayment approves a confirmed settlement for payment (Step 3).
// Tiered approval thresholds (yuan):
//   - amount < 1万: any valid approver
//   - 1万 <= amount < 5万: requires finance (or director) role
//   - amount >= 5万: requires director role
func (s *SettlementService) ApprovePayment(tenantID, settlementID int64, approverID int64, approverRole string) error {
	settlement, err := s.settlementRepo.FindByID(tenantID, settlementID)
	if err != nil {
		return err
	}

	if settlement.Status != model.SettlementStatusConfirmed {
		return fmt.Errorf("settlement must be confirmed before payment approval, current status: %s", settlement.Status)
	}

	if err := s.checkApprovalAuthority(settlement.PayableAmount, approverRole); err != nil {
		return err
	}

	if !settlement.CanTransitionTo(model.SettlementStatusApproved) {
		return fmt.Errorf("invalid status transition from %s to %s", settlement.Status, model.SettlementStatusApproved)
	}

	now := time.Now()
	settlement.ApprovedBy = &approverID
	settlement.ApprovedAt = &now
	settlement.Status = model.SettlementStatusApproved

	return s.settlementRepo.Update(settlement)
}

// checkApprovalAuthority validates the approver role against the payable amount.
func (s *SettlementService) checkApprovalAuthority(payableAmountCents int64, approverRole string) error {
	if payableAmountCents < Tier1ThresholdYuan*fenPerYuan {
		return nil
	}
	if payableAmountCents < Tier2ThresholdYuan*fenPerYuan {
		if approverRole == "" {
			return fmt.Errorf("amount >= %d yuan requires finance role approval", Tier1ThresholdYuan)
		}
		if approverRole != ApproverRoleFinance && approverRole != ApproverRoleDirector {
			return fmt.Errorf("amount >= %d yuan requires finance or director role, got %s", Tier1ThresholdYuan, approverRole)
		}
		return nil
	}
	if approverRole != ApproverRoleDirector {
		return fmt.Errorf("amount >= %d yuan requires director role, got %s", Tier2ThresholdYuan, approverRole)
	}
	return nil
}

// ExecutePayment records the bank transfer and uploads the voucher (Step 4).
func (s *SettlementService) ExecutePayment(tenantID, settlementID int64, voucherURL string) error {
	settlement, err := s.settlementRepo.FindByID(tenantID, settlementID)
	if err != nil {
		return err
	}

	if settlement.Status != model.SettlementStatusApproved {
		return fmt.Errorf("settlement must be approved before payment execution, current status: %s", settlement.Status)
	}

	if settlement.ApprovedBy == nil || settlement.ApprovedAt == nil {
		return fmt.Errorf("settlement must be approved before payment execution")
	}

	if err := s.settlementRepo.UpdateStatus(tenantID, settlementID, model.SettlementStatusPaid); err != nil {
		return err
	}

	settlement.Status = model.SettlementStatusPaid
	settlement.PaymentVoucherURL = voucherURL
	now := time.Now()
	settlement.PaidAt = &now
	return s.settlementRepo.Update(settlement)
}

// ArchiveSettlement archives a paid settlement (Step 5).
func (s *SettlementService) ArchiveSettlement(tenantID, settlementID int64) error {
	return s.settlementRepo.UpdateStatus(tenantID, settlementID, model.SettlementStatusArchived)
}

// ListSettlements returns paginated settlement statements for admin management.
func (s *SettlementService) ListSettlements(tenantID int64, status string, supplierID int64, page, pageSize int) ([]model.SettlementStatement, int64, error) {
	return s.settlementRepo.ListByTenant(tenantID, status, supplierID, page, pageSize)
}

// GenerateSettlementsForPeriod generates settlement statements for all active
// suppliers in a tenant for the given period. If tenantID is 0, all tenants are
// processed.
func (s *SettlementService) GenerateSettlementsForPeriod(tenantID int64, periodStart, periodEnd time.Time) (int, error) {
	suppliers, err := s.supplierRepo.ListActive(tenantID)
	if err != nil {
		return 0, fmt.Errorf("list active suppliers: %w", err)
	}

	generated := 0
	var lastErr error
	for _, supplier := range suppliers {
		_, err := s.GenerateSettlement(GenerateSettlementRequest{
			TenantID:    supplier.TenantID,
			SupplierID:  supplier.ID,
			PeriodStart: periodStart,
			PeriodEnd:   periodEnd,
		})
		if err != nil {
			lastErr = err
			s.logger.Error("failed to generate settlement",
				zap.Int64("tenant_id", supplier.TenantID),
				zap.Int64("supplier_id", supplier.ID),
				zap.Error(err),
			)
			continue
		}
		generated++
	}
	return generated, lastErr
}
