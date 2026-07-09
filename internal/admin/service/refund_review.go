// Package service provides business logic for the Admin domain.
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	adminmodel "github.com/travel-booking/server/internal/admin/model"
	"github.com/travel-booking/server/internal/common/response"
	ordermodel "github.com/travel-booking/server/internal/order/model"
	orderrepo "github.com/travel-booking/server/internal/order/repository"
	orderservice "github.com/travel-booking/server/internal/order/service"
	paymentmodel "github.com/travel-booking/server/internal/payment/model"
	productmodel "github.com/travel-booking/server/internal/product/model"
	"github.com/travel-booking/server/internal/shared/auth"
)

// Refund review errors.
var (
	ErrRefundNotFound       = errors.New("refund not found")
	ErrRefundNotPending     = errors.New("refund is not in pending status")
	ErrInsufficientApproval = errors.New("insufficient approval authority for this amount")
	ErrRefundAccessDenied   = errors.New("refund access denied")
)

// AdminRefundReviewService provides business logic for admin refund review.
type AdminRefundReviewService struct {
	db                   *gorm.DB
	orderRepo            *orderrepo.OrderRepository
	logger               *zap.Logger
	fieldPermissionCheck auth.FieldPermissionChecker
}

// NewAdminRefundReviewService creates a new AdminRefundReviewService.
func NewAdminRefundReviewService(db *gorm.DB, orderRepo *orderrepo.OrderRepository, logger *zap.Logger, checker ...auth.FieldPermissionChecker) *AdminRefundReviewService {
	svc := &AdminRefundReviewService{db: db, orderRepo: orderRepo, logger: logger}
	if len(checker) > 0 {
		svc.fieldPermissionCheck = checker[0]
	}
	return svc
}

// --- Request/Response DTOs ---

// RefundListRequest holds query parameters for refund listing.
type RefundListRequest struct {
	Status     string `form:"status" binding:"omitempty,oneof=pending approved processing success failed"`
	OrderNo    string `form:"order_no"`
	SupplierID *int64 `form:"supplier_id"` // injected by middleware for supplier isolation
	Page       int    `form:"page" binding:"min=1"`
	PageSize   int    `form:"page_size" binding:"min=1,max=100"`
}

// RefundListItem is a single refund in the list.
type RefundListItem struct {
	ID              int64  `json:"id"`
	OrderID         int64  `json:"order_id"`
	OrderNo         string `json:"order_no"`
	UserPhone       string `json:"user_phone"`
	ProductName     string `json:"product_name"`
	RefundNo        string `json:"refund_no"`
	RefundAmount    int64  `json:"refund_amount"`
	RefundReason    string `json:"refund_reason"`
	RefundType      string `json:"refund_type"`
	Status          string `json:"status"`
	ApprovalLevel   string `json:"approval_level"`
	ApprovalLevelCN string `json:"approval_level_cn"`
	CreatedAt       string `json:"created_at"`
}

// RefundDetailResponse is the full refund detail.
type RefundDetailResponse struct {
	RefundListItem
	PayableAmount       int64               `json:"payable_amount"`
	DaysBeforeDeparture int                 `json:"days_before_departure"`
	MatchingRule        string              `json:"matching_rule"`
	RefundPercentage    float64             `json:"refund_percentage"`
	ApprovedBy          *int64              `json:"approved_by,omitempty"`
	ApprovedAt          *string             `json:"approved_at,omitempty"`
	CompletedAt         *string             `json:"completed_at,omitempty"`
	Order               *AdminOrderResponse `json:"order,omitempty"`
}

// PaginatedRefundListResponse is the paginated refund list.
type PaginatedRefundListResponse struct {
	Items    []RefundListItem `json:"items"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
}

// ApproveRefundRequest is the request body for approving a refund.
type ApproveRefundRequest struct {
	Note string `json:"note"`
}

// RejectRefundRequest is the request body for rejecting a refund.
type RejectRefundRequest struct {
	Reason string `json:"reason" binding:"required,max=500"`
}

// --- Service Methods ---

// ListRefundRequests returns a paginated refund request list.
func (s *AdminRefundReviewService) ListRefundRequests(req RefundListRequest, roles []string) (*PaginatedRefundListResponse, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 {
		req.PageSize = 20
	}

	query := s.db.Model(&paymentmodel.RefundRecord{})

	// Apply filters
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}
	if req.OrderNo != "" {
		query = query.Where("order_id IN (SELECT id FROM main_order WHERE order_no = ?)", req.OrderNo)
	}
	// R006: supplier data isolation — suppliers only see refunds for their products.
	if req.SupplierID != nil && *req.SupplierID > 0 {
		query = query.Where("order_id IN (SELECT id FROM main_order WHERE product_id IN (SELECT id FROM product WHERE supplier_id = ?))", *req.SupplierID)
	}

	// Count total
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("count refunds: %w", err)
	}

	// Paginate
	offset := (req.Page - 1) * req.PageSize
	var records []paymentmodel.RefundRecord
	if err := query.
		Order("created_at DESC").
		Offset(offset).
		Limit(req.PageSize).
		Find(&records).Error; err != nil {
		return nil, fmt.Errorf("find refunds: %w", err)
	}

	// Batch load orders and products
	orderIDs := make(map[int64]bool)
	for _, r := range records {
		orderIDs[r.OrderID] = true
	}

	ordersMap := make(map[int64]*ordermodel.MainOrder)
	productIDs := make(map[int64]bool)
	if len(orderIDs) > 0 {
		var ids []int64
		for id := range orderIDs {
			ids = append(ids, id)
		}
		var orders []ordermodel.MainOrder
		if err := s.db.Where("id IN ?", ids).Find(&orders).Error; err != nil {
			return nil, fmt.Errorf("load orders for refund list: %w", err)
		}
		for i := range orders {
			ordersMap[orders[i].ID] = &orders[i]
			productIDs[orders[i].ProductID] = true
		}
	}

	productsMap := make(map[int64]*productmodel.Product)
	if len(productIDs) > 0 {
		var ids []int64
		for id := range productIDs {
			ids = append(ids, id)
		}
		var products []productmodel.Product
		if err := s.db.Where("id IN ?", ids).Find(&products).Error; err != nil {
			return nil, fmt.Errorf("load products for refund list: %w", err)
		}
		for i := range products {
			productsMap[products[i].ID] = &products[i]
		}
	}

	canViewPhone := s.hasFieldPermission(roles, "user", "phone")

	// Build response
	items := make([]RefundListItem, len(records))
	for i, r := range records {
		orderNo := ""
		prodName := ""
		userPhone := ""
		if o, ok := ordersMap[r.OrderID]; ok {
			orderNo = o.OrderNo
			userPhone = s.maskPhone(o.ContactPhone, canViewPhone)
			if p, ok := productsMap[o.ProductID]; ok {
				prodName = p.ProductName
			}
		}

		items[i] = RefundListItem{
			ID:              r.ID,
			OrderID:         r.OrderID,
			OrderNo:         orderNo,
			UserPhone:       userPhone,
			ProductName:     prodName,
			RefundNo:        r.RefundNo,
			RefundAmount:    r.RefundAmount,
			RefundReason:    r.RefundReason,
			RefundType:      r.RefundType,
			Status:          r.Status,
			ApprovalLevel:   r.ApprovalLevel,
			ApprovalLevelCN: approvalLevelCN(r.ApprovalLevel),
			CreatedAt:       r.CreatedAt.Format(time.RFC3339),
		}
	}

	return &PaginatedRefundListResponse{
		Items:    items,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

// GetRefundDetail returns the full refund detail.
func (s *AdminRefundReviewService) GetRefundDetail(refundID int64, supplierID int64, roles []string) (*RefundDetailResponse, error) {
	var record paymentmodel.RefundRecord
	if err := s.db.First(&record, refundID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRefundNotFound
		}
		return nil, fmt.Errorf("find refund: %w", err)
	}

	// R006: supplier data isolation check.
	if err := s.checkRefundSupplier(record.OrderID, supplierID); err != nil {
		return nil, err
	}

	// Load order
	var order ordermodel.MainOrder
	if err := s.db.First(&order, record.OrderID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRefundAccessDenied
		}
		return nil, fmt.Errorf("load order for refund detail: %w", err)
	}

	// Load product for name and refund rules
	var product productmodel.Product
	if err := s.db.First(&product, order.ProductID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s.logger.Warn("product not found for refund detail",
				zap.Int64("order_id", order.ID),
				zap.Int64("product_id", order.ProductID))
		} else {
			return nil, fmt.Errorf("load product for refund detail: %w", err)
		}
	}

	// Load departure to calculate days before
	var departure productmodel.DepartureDate
	if err := s.db.Where("id = ?", order.DepartureID).First(&departure).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s.logger.Warn("departure not found for refund detail",
				zap.Int64("order_id", order.ID),
				zap.Int64("departure_id", order.DepartureID))
		} else {
			return nil, fmt.Errorf("load departure for refund detail: %w", err)
		}
	}

	daysBefore := orderservice.CalculateDaysBeforeDeparture(departure.DepartureDate)

	// Match cancellation rule, falling back to platform default template when
	// the product has no configured rules (R124).
	engine := orderservice.NewCancellationEngine()
	match := engine.MatchRuleWithDefault(product.RefundRules, daysBefore)
	matchingRuleDesc := "无匹配退改规则"
	var refundPct float64
	if match != nil {
		matchingRuleDesc = orderservice.FormatRefundRuleDescription(match, daysBefore)
		refundPct = match.RefundPercentage
	}

	// Build timestamps
	var approvedAt, completedAt *string
	if record.ApprovedAt != nil {
		s := record.ApprovedAt.Format(time.RFC3339)
		approvedAt = &s
	}
	if record.CompletedAt != nil {
		s := record.CompletedAt.Format(time.RFC3339)
		completedAt = &s
	}

	orderNo := order.OrderNo
	canViewPhone := s.hasFieldPermission(roles, "user", "phone")

	return &RefundDetailResponse{
		RefundListItem: RefundListItem{
			ID:              record.ID,
			OrderID:         record.OrderID,
			OrderNo:         orderNo,
			UserPhone:       s.maskPhone(order.ContactPhone, canViewPhone),
			ProductName:     product.ProductName,
			RefundNo:        record.RefundNo,
			RefundAmount:    record.RefundAmount,
			RefundReason:    record.RefundReason,
			RefundType:      record.RefundType,
			Status:          record.Status,
			ApprovalLevel:   record.ApprovalLevel,
			ApprovalLevelCN: approvalLevelCN(record.ApprovalLevel),
			CreatedAt:       record.CreatedAt.Format(time.RFC3339),
		},
		PayableAmount:       order.PayableAmount,
		DaysBeforeDeparture: daysBefore,
		MatchingRule:        matchingRuleDesc,
		RefundPercentage:    refundPct,
		ApprovedBy:          record.ApprovedBy,
		ApprovedAt:          approvedAt,
		CompletedAt:         completedAt,
	}, nil
}

// ApproveRefund approves a pending refund with tiered authority check.
func (s *AdminRefundReviewService) ApproveRefund(refundID int64, operatorID int64, operatorRoles []string, supplierID int64, note string) error {
	record, err := s.findRefundByID(refundID)
	if err != nil {
		return err
	}

	// R006: supplier data isolation check.
	if err := s.checkRefundSupplier(record.OrderID, supplierID); err != nil {
		return err
	}

	if record.Status != paymentmodel.RefundStatusPending {
		return ErrRefundNotPending
	}

	// Check tiered approval authority
	if !canApprove(record.ApprovalLevel, operatorRoles) {
		return ErrInsufficientApproval
	}

	// Update refund status
	now := time.Now()
	if err := s.db.Model(&paymentmodel.RefundRecord{}).
		Where("id = ?", refundID).
		Updates(map[string]interface{}{
			"status":      paymentmodel.RefundStatusApproved,
			"approved_by": operatorID,
			"approved_at": now,
		}).Error; err != nil {
		return fmt.Errorf("update refund: %w", err)
	}

	createAuditLog(s.db, s.logger, operatorID, adminmodel.OperatorTypeAdmin, "refund_approved", "refund", &refundID, map[string]interface{}{
		"order_id":       record.OrderID,
		"approval_level": record.ApprovalLevel,
		"refund_amount":  record.RefundAmount,
		"note":           note,
	}, "", "")

	s.logger.Info("refund approved by admin",
		zap.Int64("refund_id", refundID),
		zap.Int64("operator_id", operatorID),
		zap.String("approval_level", record.ApprovalLevel),
		zap.String("note", note),
	)

	return nil
}

// RejectRefund rejects a pending refund.
func (s *AdminRefundReviewService) RejectRefund(refundID int64, operatorID int64, supplierID int64, reason string) error {
	record, err := s.findRefundByID(refundID)
	if err != nil {
		return err
	}

	// R006: supplier data isolation check.
	if err := s.checkRefundSupplier(record.OrderID, supplierID); err != nil {
		return err
	}

	if record.Status != paymentmodel.RefundStatusPending {
		return ErrRefundNotPending
	}

	// Update refund status to failed
	now := time.Now()
	if err := s.db.Model(&paymentmodel.RefundRecord{}).
		Where("id = ?", refundID).
		Updates(map[string]interface{}{
			"status":      paymentmodel.RefundStatusFailed,
			"approved_by": operatorID,
			"approved_at": now,
		}).Error; err != nil {
		return fmt.Errorf("update refund: %w", err)
	}

	createAuditLog(s.db, s.logger, operatorID, adminmodel.OperatorTypeAdmin, "refund_rejected", "refund", &refundID, map[string]interface{}{
		"order_id":      record.OrderID,
		"reject_reason": reason,
		"refund_amount": record.RefundAmount,
	}, "", "")

	// Revert order status back to the real pre-refund state.
	previousStatus := record.PreviousOrderStatus
	if previousStatus == "" {
		previousStatus = ordermodel.OrderStatusPaidFull
	}

	if err := s.orderRepo.UpdateStatus(context.Background(), 0, record.OrderID,
		ordermodel.OrderStatusRefunding,
		previousStatus,
		"admin", &operatorID,
		fmt.Sprintf("refund rejected: %s", reason),
	); err != nil {
		s.logger.Error("failed to revert order status after refund rejection",
			zap.Int64("order_id", record.OrderID),
			zap.Error(err),
		)
	}

	s.logger.Info("refund rejected by admin",
		zap.Int64("refund_id", refundID),
		zap.Int64("operator_id", operatorID),
		zap.String("reason", reason),
	)

	return nil
}

// findRefundByID finds a refund record by ID.
func (s *AdminRefundReviewService) findRefundByID(id int64) (*paymentmodel.RefundRecord, error) {
	var record paymentmodel.RefundRecord
	if err := s.db.First(&record, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRefundNotFound
		}
		return nil, err
	}
	return &record, nil
}

// canApprove checks if the operator with given roles can approve at the required level.
// Tiered approval per spec: ≤1000 operator, 1000-5000 finance_director, >5000 director.
func canApprove(requiredLevel string, operatorRoles []string) bool {
	// Admin role can approve everything
	for _, r := range operatorRoles {
		if r == "admin" || r == "director" {
			return true
		}
	}

	switch requiredLevel {
	case paymentmodel.ApprovalLevelOperator:
		// Any operator/finance_director/director can approve
		return true
	case paymentmodel.ApprovalLevelFinanceDirector:
		for _, r := range operatorRoles {
			if r == "finance_director" || r == "finance" {
				return true
			}
		}
		return false
	case paymentmodel.ApprovalLevelDirector:
		for _, r := range operatorRoles {
			if r == "director" {
				return true
			}
		}
		return false
	default:
		return false
	}
}

// approvalLevelCN returns the Chinese label for an approval level.
func approvalLevelCN(level string) string {
	switch level {
	case paymentmodel.ApprovalLevelOperator:
		return "运营审批"
	case paymentmodel.ApprovalLevelFinanceDirector:
		return "财务主管审批"
	case paymentmodel.ApprovalLevelDirector:
		return "总监审批"
	default:
		return level
	}
}

// checkRefundSupplier verifies that a refund belongs to the supplier's products.
// supplierID == 0 means platform admin and bypasses the check.
func (s *AdminRefundReviewService) checkRefundSupplier(orderID, supplierID int64) error {
	if supplierID == 0 {
		return nil
	}
	var order ordermodel.MainOrder
	if err := s.db.First(&order, orderID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRefundAccessDenied
		}
		return fmt.Errorf("load order for supplier check: %w", err)
	}
	var productID int64
	if err := s.db.Model(&productmodel.Product{}).Select("id").Where("id = ? AND supplier_id = ?", order.ProductID, supplierID).Scan(&productID).Error; err != nil || productID == 0 {
		return ErrRefundAccessDenied
	}
	return nil
}

// hasFieldPermission checks if the given roles have permission to view a sensitive field.
// It uses the injected FieldPermissionChecker if available; otherwise it falls back
// to the shared default checker so behavior remains consistent across services.
func (s *AdminRefundReviewService) hasFieldPermission(roles []string, resource, field string) bool {
	if s.fieldPermissionCheck != nil {
		return s.fieldPermissionCheck(roles, resource, field)
	}
	return auth.DefaultFieldPermissionChecker(roles, resource, field)
}

// maskPhone masks or reveals a phone number based on the field permission.
func (s *AdminRefundReviewService) maskPhone(phone string, canView bool) string {
	if canView {
		return phone
	}
	return response.MaskPhone(phone)
}
