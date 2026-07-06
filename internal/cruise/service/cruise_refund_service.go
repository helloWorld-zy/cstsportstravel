package service

import (
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/repository"
)

// RefundStatus constants define the lifecycle states of a cruise refund request.
const (
	RefundStatusPending  = "pending"  // 申请中
	RefundStatusApproved = "approved" // 已批准
	RefundStatusRejected = "rejected" // 已驳回
	RefundStatusPaid     = "paid"     // 已退款
)

// CruiseRefundRequest represents a refund application for a cruise order.
type CruiseRefundRequest struct {
	ID              int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID        int64     `gorm:"column:tenant_id;not null;index:idx_cruise_refund_req_tenant" json:"tenant_id"`
	OrderID         int64     `gorm:"column:order_id;not null" json:"order_id"`
	SailingID       int64     `gorm:"column:sailing_id;not null" json:"sailing_id"`
	RuleID          int64     `gorm:"column:rule_id;not null" json:"rule_id"`
	OriginalAmount  int64     `gorm:"column:original_amount_cents;not null" json:"original_amount_cents"`
	RefundAmount    int64     `gorm:"column:refund_amount_cents;not null" json:"refund_amount_cents"`
	DeductedAmount  int64     `gorm:"column:deducted_amount_cents;not null" json:"deducted_amount_cents"`
	RefundPercent   float64   `gorm:"column:refund_percentage;type:decimal(5,2);not null" json:"refund_percentage"`
	Reason          string    `gorm:"column:reason;size:500" json:"reason"`
	Status          string    `gorm:"column:status;size:20;not null;default:pending" json:"status"`
	ReviewedBy      *int64    `gorm:"column:reviewed_by" json:"reviewed_by,omitempty"`
	ReviewedAt      *time.Time `gorm:"column:reviewed_at" json:"reviewed_at,omitempty"`
	ReviewComment   string    `gorm:"column:review_comment;size:500" json:"review_comment"`
	CreatedAt       time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

// TableName overrides the table name.
func (CruiseRefundRequest) TableName() string {
	return "cruise_refund_request"
}

// SubmitRefundRequest holds the request body for submitting a refund application.
type SubmitRefundRequest struct {
	OrderID         int64  `json:"order_id" binding:"required"`
	SailingID       int64  `json:"sailing_id" binding:"required"`
	OriginalAmount  int64  `json:"original_amount_cents" binding:"required,min=1"`
	Reason          string `json:"reason" binding:"max=500"`
}

// ReviewRefundRequest holds the request body for reviewing a refund application.
type ReviewRefundRequest struct {
	Action  string `json:"action" binding:"required,oneof=approve reject"`
	Comment string `json:"comment" binding:"max=500"`
}

// CruiseRefundService provides business logic for cruise refund processing.
type CruiseRefundService struct {
	db            *gorm.DB
	ruleSvc       *CruiseRefundRuleService
	invRepo       *repository.CabinInventoryRepository
	sailRepo      *repository.SailingRepository
	logger        *zap.Logger
}

// NewCruiseRefundService creates a new CruiseRefundService.
func NewCruiseRefundService(
	db *gorm.DB,
	ruleSvc *CruiseRefundRuleService,
	invRepo *repository.CabinInventoryRepository,
	sailRepo *repository.SailingRepository,
	logger *zap.Logger,
) *CruiseRefundService {
	return &CruiseRefundService{
		db:       db,
		ruleSvc:  ruleSvc,
		invRepo:  invRepo,
		sailRepo: sailRepo,
		logger:   logger,
	}
}

// SubmitRefund creates a refund application after calculating the refund amount.
func (s *CruiseRefundService) SubmitRefund(tenantID int64, req SubmitRefundRequest) (*CruiseRefundRequest, error) {
	// Get sailing to know the departure date
	sailing, err := s.sailRepo.FindByID(tenantID, req.SailingID)
	if err != nil {
		return nil, fmt.Errorf("sailing %d not found: %w", req.SailingID, err)
	}

	// Calculate refund amount using the refund rule service
	calcResult, err := s.ruleSvc.CalculateRefund(
		tenantID,
		req.SailingID,
		sailing.DepartureDate,
		req.OriginalAmount,
	)
	if err != nil {
		return nil, fmt.Errorf("refund calculation failed: %w", err)
	}

	// Create refund request record
	refundReq := &CruiseRefundRequest{
		TenantID:       tenantID,
		OrderID:        req.OrderID,
		SailingID:      req.SailingID,
		RuleID:         calcResult.RuleID,
		OriginalAmount: calcResult.OriginalAmountCents,
		RefundAmount:   calcResult.RefundAmountCents,
		DeductedAmount: calcResult.DeductedAmountCents,
		RefundPercent:  calcResult.RefundPercentage,
		Reason:         req.Reason,
		Status:         RefundStatusPending,
	}

	if err := s.db.Create(refundReq).Error; err != nil {
		s.logger.Error("failed to create refund request", zap.Error(err))
		return nil, err
	}

	s.logger.Info("cruise refund request submitted",
		zap.Int64("tenant_id", tenantID),
		zap.Int64("order_id", req.OrderID),
		zap.Int64("refund_amount", calcResult.RefundAmountCents),
		zap.Float64("refund_pct", calcResult.RefundPercentage),
		zap.Int("days_before", calcResult.DaysBeforeDeparture),
	)

	return refundReq, nil
}

// GetRefundRequest returns a refund request by ID.
func (s *CruiseRefundService) GetRefundRequest(tenantID, id int64) (*CruiseRefundRequest, error) {
	var req CruiseRefundRequest
	err := s.db.Where("tenant_id = ? AND id = ?", tenantID, id).First(&req).Error
	if err != nil {
		return nil, err
	}
	return &req, nil
}

// ListRefundRequests returns a paginated list of refund requests.
func (s *CruiseRefundService) ListRefundRequests(tenantID int64, sailingID *int64, status *string, page, pageSize int) ([]CruiseRefundRequest, int64, error) {
	var reqs []CruiseRefundRequest
	var total int64

	query := s.db.Where("tenant_id = ?", tenantID)
	if sailingID != nil {
		query = query.Where("sailing_id = ?", *sailingID)
	}
	if status != nil {
		query = query.Where("status = ?", *status)
	}

	if err := query.Model(&CruiseRefundRequest{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	if err := query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&reqs).Error; err != nil {
		return nil, 0, err
	}

	return reqs, total, nil
}

// ReviewRefund processes a refund review (approve or reject).
func (s *CruiseRefundService) ReviewRefund(tenantID, refundID, reviewerID int64, req ReviewRefundRequest) (*CruiseRefundRequest, error) {
	refundReq, err := s.GetRefundRequest(tenantID, refundID)
	if err != nil {
		return nil, err
	}

	if refundReq.Status != RefundStatusPending {
		return nil, fmt.Errorf("refund request is in status '%s', cannot review", refundReq.Status)
	}

	now := time.Now()
	if req.Action == "approve" {
		refundReq.Status = RefundStatusApproved
	} else {
		refundReq.Status = RefundStatusRejected
	}
	refundReq.ReviewedBy = &reviewerID
	refundReq.ReviewedAt = &now
	refundReq.ReviewComment = req.Comment

	if err := s.db.Save(refundReq).Error; err != nil {
		s.logger.Error("failed to review refund request", zap.Error(err))
		return nil, err
	}

	s.logger.Info("cruise refund request reviewed",
		zap.Int64("tenant_id", tenantID),
		zap.Int64("refund_id", refundID),
		zap.String("action", req.Action),
		zap.Int64("reviewer_id", reviewerID),
	)

	// If approved, release inventory (the cabin goes back to available pool)
	if req.Action == "approve" {
		if err := s.releaseInventoryOnRefund(tenantID, refundReq); err != nil {
			s.logger.Error("failed to release inventory after refund approval",
				zap.Error(err),
				zap.Int64("refund_id", refundID),
			)
			// Don't fail the review - log the error for manual resolution
		}
	}

	return refundReq, nil
}

// ExecuteRefund marks an approved refund as paid after payment-service processes the refund.
func (s *CruiseRefundService) ExecuteRefund(tenantID, refundID int64) (*CruiseRefundRequest, error) {
	refundReq, err := s.GetRefundRequest(tenantID, refundID)
	if err != nil {
		return nil, err
	}

	if refundReq.Status != RefundStatusApproved {
		return nil, fmt.Errorf("refund request must be in 'approved' status to execute, current: '%s'", refundReq.Status)
	}

	// In production, this would call payment-service to process the refund
	// via the original payment channel (原路退回)
	s.logger.Info("executing cruise refund payment",
		zap.Int64("tenant_id", tenantID),
		zap.Int64("refund_id", refundID),
		zap.Int64("refund_amount", refundReq.RefundAmount),
	)

	// TODO: Call payment-service POST /api/v1/refunds to process refund
	// For now, directly mark as paid
	refundReq.Status = RefundStatusPaid
	if err := s.db.Save(refundReq).Error; err != nil {
		return nil, err
	}

	return refundReq, nil
}

// releaseInventoryOnRefund releases one cabin back to the available pool
// when a refund is approved. Released inventory is specific to this sailing
// and cannot be transferred to other sailings.
func (s *CruiseRefundService) releaseInventoryOnRefund(tenantID int64, req *CruiseRefundRequest) error {
	s.logger.Info("releasing inventory for cancelled cruise order",
		zap.Int64("tenant_id", tenantID),
		zap.Int64("order_id", req.OrderID),
		zap.Int64("sailing_id", req.SailingID),
	)

	// In production, this would call the inventory release endpoint
	// POST /api/v1/admin/cabin-inventory/release with the specific sailing_id
	// and cabin_category_id from the order.
	// Released inventory goes back to available_count for this sailing only.
	// Per business rule: "取消后释放的库存不可跨航次复用"

	return nil
}
