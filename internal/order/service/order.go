// Package service provides business logic for the Order domain.
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	distributionrepo "github.com/travel-booking/server/internal/distribution/repository"
	distributionservice "github.com/travel-booking/server/internal/distribution/service"
	ordermodel "github.com/travel-booking/server/internal/order/model"
	orderrepo "github.com/travel-booking/server/internal/order/repository"
	productmodel "github.com/travel-booking/server/internal/product/model"
	productrepo "github.com/travel-booking/server/internal/product/repository"
	productsvc "github.com/travel-booking/server/internal/product/service"
	"github.com/travel-booking/server/internal/shared/encryption"
	marketingservice "github.com/travel-booking/server/internal/marketing/service"
	"github.com/travel-booking/server/internal/shared/validation"
	"github.com/travel-booking/server/internal/tenant/model"
	tenantservice "github.com/travel-booking/server/internal/tenant/service"
	userrepo "github.com/travel-booking/server/internal/user/repository"
)

// Order errors.
var (
	ErrOrderNotFound       = errors.New("order not found")
	ErrOrderNotCancellable = errors.New("order cannot be cancelled")
	ErrNotRealNameVerified = errors.New("user must complete real-name verification before booking")
	ErrInvalidIDCard       = errors.New("invalid ID card format")
	ErrPassportRequired    = errors.New("passport information required for outbound booking")
	ErrOrderBlocked        = errors.New("order blocked by anti-fraud policy")
)

// OrderService provides business logic for order creation, cancellation, and queries.
type OrderService struct {
	orderRepo         *orderrepo.OrderRepository
	productRepo       *productrepo.ProductRepository
	userRepo          *userrepo.UserRepository
	inventorySvc      *productsvc.InventoryService
	antiFraudSvc      *distributionservice.AntiFraudService
	promotionLinkRepo *distributionrepo.PromotionLinkRepository
	activityEngine    *marketingservice.ActivityEngine
	auditSvc          *tenantservice.AuditLogService
	encryptor         *encryption.Encryptor
	logger            *zap.Logger
}

// NewOrderService creates a new OrderService.
func NewOrderService(
	orderRepo *orderrepo.OrderRepository,
	productRepo *productrepo.ProductRepository,
	userRepo *userrepo.UserRepository,
	inventorySvc *productsvc.InventoryService,
	antiFraudSvc *distributionservice.AntiFraudService,
	promotionLinkRepo *distributionrepo.PromotionLinkRepository,
	activityEngine *marketingservice.ActivityEngine,
	auditSvc *tenantservice.AuditLogService,
	encryptor *encryption.Encryptor,
	logger *zap.Logger,
) *OrderService {
	return &OrderService{
		orderRepo:         orderRepo,
		productRepo:       productRepo,
		userRepo:          userRepo,
		inventorySvc:      inventorySvc,
		antiFraudSvc:      antiFraudSvc,
		promotionLinkRepo: promotionLinkRepo,
		activityEngine:    activityEngine,
		auditSvc:          auditSvc,
		encryptor:         encryptor,
		logger:            logger,
	}
}

// CreateOrderRequest is the request body for creating an order.
type CreateOrderRequest struct {
	ProductID         int64            `json:"product_id" binding:"required"`
	DepartureID       int64            `json:"departure_id" binding:"required"`
	AdultCount        int              `json:"adult_count" binding:"required,min=1"`
	ChildCount        int              `json:"child_count"`
	InfantCount       int              `json:"infant_count"`
	Travellers        []TravellerInput `json:"travellers" binding:"required,min=1"`
	Addons            []AddonInput     `json:"addons"`
	ContactName       string           `json:"contact_name" binding:"required"`
	ContactPhone      string           `json:"contact_phone" binding:"required"`
	Remark            string           `json:"remark"`
	PromotionCode     string           `json:"promotion_code"`
	IPAddress         string           `json:"ip_address"`
	DeviceFingerprint string           `json:"device_fingerprint"`
}

// AddonInput represents an optional addon service.
type AddonInput struct {
	AddonID  int64 `json:"addon_id"`
	Quantity int   `json:"quantity"`
}

// CreateOrderResponse is the response for a created order.
type CreateOrderResponse struct {
	OrderID              int64          `json:"order_id"`
	OrderNo              string         `json:"order_no"`
	TotalAmount          int64          `json:"total_amount"`
	PayableAmount        int64          `json:"payable_amount"`
	SingleSupplementAmount int64        `json:"single_supplement_amount"`
	FeeBreakdown         *PriceBreakdown `json:"fee_breakdown"`
	ExpireAt             time.Time      `json:"expire_at"`
}

// CreateOrder creates a new booking order.
// Flow: validate user → validate product/departure → lock stock → calculate price → create order.
func (s *OrderService) CreateOrder(ctx context.Context, userID, tenantID int64, req CreateOrderRequest, channel string) (*CreateOrderResponse, error) {
	// 1. Verify user real-name status
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}
	if user.RealNameStatus != "verified" {
		return nil, ErrNotRealNameVerified
	}

	// 2. Fetch departure with product info
	dep, product, err := s.getDepartureWithProduct(ctx, tenantID, req.ProductID, req.DepartureID)
	if err != nil {
		return nil, err
	}

	// 3. Validate departure status and cutoff
	if dep.Status != productmodel.DepartureStatusOpen {
		return nil, productsvc.ErrDepartureNotOpen
	}
	cutoffDate := dep.DepartureDate.AddDate(0, 0, -dep.CutoffDays)
	if time.Now().After(cutoffDate) {
		return nil, productsvc.ErrBookingCutoff
	}

	// 4. Validate travellers
	validationErrs := ValidateTravellers(req.Travellers, req.AdultCount, req.ChildCount, req.InfantCount, dep.DepartureDate)
	if len(validationErrs) > 0 {
		return nil, fmt.Errorf("traveller validation failed: %s", validationErrs[0].Error())
	}

	// 4b. Outbound (visa-required) products must have valid passport info for every traveller
	// before stock is locked (FR-121; constitution Security-by-Design).
	if product.ProductType == productmodel.ProductTypeOutbound {
		if err := s.validateOutboundPassports(req.Travellers, product, dep.ReturnDate); err != nil {
			return nil, err
		}
	}

	// 4c. Anti-fraud checks for distribution orders (R093).
	if err := s.runAntiFraudChecks(tenantID, userID, req); err != nil {
		return nil, err
	}

	// 5. Lock inventory
	totalSeats := req.AdultCount + req.ChildCount + req.InfantCount
	if err := s.inventorySvc.LockStock(ctx, req.DepartureID, totalSeats); err != nil {
		return nil, err
	}

	// 6. Calculate price
	addonAmount := int64(0) // MVP: addons calculated separately
	priceBreakdown := CalculatePrice(
		int64(dep.AdultPrice),
		int64(dep.ChildPrice),
		int64(dep.InfantPrice),
		int64(dep.SingleSupplement),
		req.AdultCount,
		req.ChildCount,
		req.InfantCount,
		addonAmount,
	)

	// 6a. Apply best promotion activity discount (R148).
	var activityID *int64
	var activityDiscount int64
	if s.activityEngine != nil {
		if best, err := s.activityEngine.CalculateBestDiscount(tenantID, req.ProductID, priceBreakdown.PayableAmount, &dep.DepartureDate); err == nil && best != nil && best.DiscountAmount > 0 {
			activityDiscount = best.DiscountAmount
			id := best.ActivityID
			activityID = &id
		}
	}

	// 7. Generate order number
	orderNo := GenerateOrderNo()

	// 8. Build order model
	finalPayable := priceBreakdown.PayableAmount - activityDiscount
	if finalPayable < 0 {
		finalPayable = 0
	}
	order := &ordermodel.MainOrder{
		TenantID:               tenantID,
		OrderNo:                orderNo,
		UserID:                 userID,
		ProductID:              req.ProductID,
		DepartureID:            req.DepartureID,
		OrderStatus:            ordermodel.OrderStatusPendingPay,
		PaymentStatus:          ordermodel.PaymentStatusUnpaid,
		TotalAmount:            priceBreakdown.TotalAmount,
		DiscountAmount:         priceBreakdown.DiscountAmount + activityDiscount,
		PayableAmount:          finalPayable,
		AdultCount:             req.AdultCount,
		ChildCount:             req.ChildCount,
		InfantCount:            req.InfantCount,
		SingleSupplementAmount: priceBreakdown.SupplementSubtotal,
		AddonAmount:            addonAmount,
		ContactName:            req.ContactName,
		ContactPhone:           req.ContactPhone,
		Channel:                channel,
		Remark:                 req.Remark,
		ActivityID:             activityID,
		ActivityDiscount:       activityDiscount,
	}

	// 8a. Resolve distributor attribution from promotion code.
	if err := s.resolvePromotionLink(order, req.PromotionCode); err != nil {
		s.inventorySvc.ReleaseStock(ctx, req.DepartureID, totalSeats)
		return nil, err
	}

	// 9. Build travellers (encrypt sensitive fields)
	travellers := make([]ordermodel.OrderTraveller, len(req.Travellers))
	for i, t := range req.Travellers {
		encryptedName, err := s.encryptor.Encrypt(t.RealName)
		if err != nil {
			return nil, fmt.Errorf("encrypt traveller name: %w", err)
		}
		encryptedIDCard, err := s.encryptor.Encrypt(t.IDCardNo)
		if err != nil {
			return nil, fmt.Errorf("encrypt traveller id_card: %w", err)
		}

		travellers[i] = ordermodel.OrderTraveller{
			TenantID: tenantID,
			RealName: encryptedName,
			IDCardNo: encryptedIDCard,
			Phone:    t.Phone,
			Gender:   t.Gender,
			IsChild:  t.IsChild,
			IsInfant: t.IsInfant,
		}

		// Parse birth date
		if t.BirthDate != "" {
			bd, err := time.Parse("2006-01-02", t.BirthDate)
			if err == nil {
				travellers[i].BirthDate = &bd
			}
		}

		// Set linked adult ID (will be resolved after creation)
		if t.LinkedAdultTravellerIndex != nil {
			linkedID := int64(*t.LinkedAdultTravellerIndex + 1) // placeholder, resolved below
			travellers[i].LinkedAdultID = &linkedID
		}
	}

	// 10. Create initial status log
	statusLog := &ordermodel.OrderStatusLog{
		TenantID:     tenantID,
		FromStatus:   "",
		ToStatus:     ordermodel.OrderStatusPendingPay,
		OperatorType: "user",
		Reason:       "order created",
	}

	// 10a. Deduct promotion activity stock before persisting the order (R148).
	if activityID != nil && activityDiscount > 0 {
		if err := s.activityEngine.DeductActivityStock(ctx, *activityID, 1); err != nil {
			s.inventorySvc.ReleaseStock(ctx, req.DepartureID, totalSeats)
			return nil, fmt.Errorf("deduct activity stock: %w", err)
		}
	}

	// 11. Persist order and audit log in a single transaction (R147).
	if err := s.orderRepo.DB().Transaction(func(tx *gorm.DB) error {
		if err := s.orderRepo.CreateWithTx(tx, order, travellers, statusLog); err != nil {
			return err
		}
		if s.auditSvc != nil {
			if err := s.auditSvc.LogWithTx(tx, tenantID, model.AuditActionCreate, "main_order", &order.ID,
				nil, order, userID, nil, nil); err != nil {
				return fmt.Errorf("audit log: %w", err)
			}
		}
		return nil
	}); err != nil {
		// Release stock on failure
		s.inventorySvc.ReleaseStock(ctx, req.DepartureID, totalSeats)
		if activityID != nil && activityDiscount > 0 {
			if rerr := s.activityEngine.ReturnActivityStock(ctx, *activityID, 1); rerr != nil {
				s.logger.Warn("failed to return activity stock after order creation failure", zap.Int64("activity_id", *activityID), zap.Error(rerr))
			}
		}
		return nil, fmt.Errorf("create order: %w", err)
	}

	// 12. Resolve linked adult IDs (now that we have real IDs)
	s.resolveLinkedAdults(order.ID, travellers, req.Travellers)

	// 13. Calculate expiry time
	expireAt := order.CreatedAt.Add(30 * time.Minute)

	s.logger.Info("order created",
		zap.Int64("order_id", order.ID),
		zap.String("order_no", orderNo),
		zap.Int64("user_id", userID),
		zap.Int64("payable_amount", priceBreakdown.PayableAmount),
	)

	return &CreateOrderResponse{
		OrderID:                order.ID,
		OrderNo:                orderNo,
		TotalAmount:            priceBreakdown.TotalAmount,
		PayableAmount:          priceBreakdown.PayableAmount,
		SingleSupplementAmount: priceBreakdown.SupplementSubtotal,
		FeeBreakdown:           priceBreakdown,
		ExpireAt:               expireAt,
	}, nil
}

// resolveLinkedAdults updates linked_adult_id for children/infants after order creation.
func (s *OrderService) resolveLinkedAdults(orderID int64, travellers []ordermodel.OrderTraveller, inputs []TravellerInput) {
	// Build a map of adult index -> traveller ID
	adultIDs := make(map[int]int64)
	for i, t := range travellers {
		if !t.IsChild && !t.IsInfant {
			adultIDs[i] = t.ID
		}
	}

	// Update linked adults
	for i, input := range inputs {
		if input.LinkedAdultTravellerIndex != nil {
			adultIdx := *input.LinkedAdultTravellerIndex
			if adultID, ok := adultIDs[adultIdx]; ok && i < len(travellers) {
				travellers[i].LinkedAdultID = &adultID
				s.orderRepo.CreateStatusLog(&ordermodel.OrderStatusLog{
					OrderID:      orderID,
					FromStatus:   "",
					ToStatus:     "",
					OperatorType: "system",
					Reason:       fmt.Sprintf("linked traveller %d to adult %d", travellers[i].ID, adultID),
				})
			}
		}
	}
}

// GetOrderList returns a paginated order list for a user.
func (s *OrderService) GetOrderList(ctx context.Context, tenantID, userID int64, status string, page, pageSize int) ([]OrderListItem, int64, error) {
	filter := orderrepo.OrderFilter{
		UserID:  userID,
		Status:  status,
		Page:    page,
		PerPage: pageSize,
	}

	orders, total, err := s.orderRepo.FindByUserID(ctx, tenantID, filter)
	if err != nil {
		return nil, 0, err
	}

	items := make([]OrderListItem, len(orders))
	for i, o := range orders {
		items[i] = s.toOrderListItem(&o)
	}

	return items, total, nil
}

// GetOrderDetail returns the full order detail for a user.
func (s *OrderService) GetOrderDetail(ctx context.Context, tenantID, userID, orderID int64) (*OrderDetailResponse, error) {
	order, err := s.orderRepo.FindByID(ctx, tenantID, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}

	// Verify ownership
	if order.UserID != userID {
		return nil, ErrOrderNotFound
	}

	return s.toOrderDetailResponse(order), nil
}

// resolvePromotionLink resolves a promotion code to a promotion link and sets the
// distributor tracking fields on the order. Returns nil if no promotion code is provided.
func (s *OrderService) resolvePromotionLink(order *ordermodel.MainOrder, promotionCode string) error {
	if promotionCode == "" {
		return nil
	}

	link, err := s.promotionLinkRepo.FindByShortLink(order.TenantID, promotionCode)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil // invalid code ignored; order is not attributed
		}
		return fmt.Errorf("resolve promotion link: %w", err)
	}

	// N008: verify the promotion link belongs to the same tenant as the order.
	if link.TenantID != order.TenantID {
		return nil
	}

	order.DistributorIDL1 = &link.DistributorID
	order.PromotionCode = promotionCode
	return nil
}

// runAntiFraudChecks performs distribution anti-fraud checks before an order is created.
func (s *OrderService) runAntiFraudChecks(tenantID, buyerUserID int64, req CreateOrderRequest) error {
	if s.antiFraudSvc == nil || req.PromotionCode == "" {
		return nil
	}

	link, err := s.promotionLinkRepo.FindByShortLink(tenantID, req.PromotionCode)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return fmt.Errorf("resolve promotion link for fraud check: %w", err)
	}

	result, err := s.antiFraudSvc.RunAllChecks(
		tenantID,
		link.DistributorID,
		buyerUserID,
		req.IPAddress,
		link.ID,
		req.DeviceFingerprint,
	)
	if err != nil {
		return fmt.Errorf("anti-fraud check failed: %w", err)
	}
	if result.ShouldBlock {
		evidence := fmt.Sprintf("order blocked for buyer %d via promotion %s", buyerUserID, req.PromotionCode)
		if err := s.antiFraudSvc.ApplyPunishmentForResult(tenantID, link.DistributorID, result, evidence); err != nil {
			s.logger.Error("failed to apply anti-fraud punishment",
				zap.Int64("tenant_id", tenantID),
				zap.Int64("distributor_id", link.DistributorID),
				zap.Error(err),
			)
		}
		return ErrOrderBlocked
	}
	return nil
}

// CancelOrder cancels a pending_pay order and releases inventory.
func (s *OrderService) CancelOrder(ctx context.Context, tenantID, userID, orderID int64, reason string) error {
	order, err := s.orderRepo.FindByIDBasic(ctx, tenantID, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrOrderNotFound
		}
		return err
	}

	// Verify ownership
	if order.UserID != userID {
		return ErrOrderNotFound
	}

	// Only pending_pay orders can be cancelled
	if order.OrderStatus != ordermodel.OrderStatusPendingPay {
		return ErrOrderNotCancellable
	}

	// Update status
	if err := s.orderRepo.UpdateStatus(ctx, tenantID, orderID,
		ordermodel.OrderStatusPendingPay,
		ordermodel.OrderStatusCancelled,
		"user", &userID, reason,
	); err != nil {
		return err
	}

	// Release inventory
	totalSeats := order.AdultCount + order.ChildCount + order.InfantCount
	if err := s.inventorySvc.ReleaseStock(ctx, order.DepartureID, totalSeats); err != nil {
		s.logger.Error("failed to release stock on cancel",
			zap.Int64("order_id", orderID),
			zap.Error(err),
		)
	}

	s.logger.Info("order cancelled",
		zap.Int64("order_id", orderID),
		zap.String("reason", reason),
	)

	return nil
}

// --- Helper functions ---

// getDepartureWithProduct fetches a departure and verifies it belongs to the product.
// It returns both the departure and its parent product so callers can access
// product-level attributes (e.g., ProductType, DestinationCountry).
func (s *OrderService) getDepartureWithProduct(ctx context.Context, tenantID, productID, departureID int64) (*productmodel.DepartureDate, *productmodel.Product, error) {
	product, err := s.productRepo.FindByID(ctx, tenantID, productID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, fmt.Errorf("product not found")
		}
		return nil, nil, err
	}

	for _, dep := range product.DepartureDates {
		if dep.ID == departureID {
			return &dep, product, nil
		}
	}

	return nil, nil, fmt.Errorf("departure not found for product")
}

// validateOutboundPassports enforces FR-121: every traveller on an outbound booking must
// present passport information valid for at least the destination country's configured
// PassportValidityMonths (falls back to 6 months if the country/config is unavailable).
func (s *OrderService) validateOutboundPassports(travellers []TravellerInput, product *productmodel.Product, returnDate time.Time) error {
	requiredMonths := 6
	if product.DestinationCountry != nil && product.DestinationCountry.PassportValidityMonths > 0 {
		requiredMonths = product.DestinationCountry.PassportValidityMonths
	}

	for i, t := range travellers {
		if t.PassportNo == "" || t.PassportExpiry == "" {
			return fmt.Errorf("%w: traveller %d is missing passport_no/passport_expiry", ErrPassportRequired, i+1)
		}
		expiry, err := time.Parse("2006-01-02", t.PassportExpiry)
		if err != nil {
			return fmt.Errorf("%w: traveller %d has invalid passport_expiry format, expected YYYY-MM-DD", ErrPassportRequired, i+1)
		}
		if err := validation.PassportExpiryValid(expiry, returnDate, requiredMonths); err != nil {
			return fmt.Errorf("traveller %d: %w", i+1, err)
		}
	}
	return nil
}

// GenerateOrderNo generates an order number: ORD-YYYYMMDD-HHMMSS-XXXX.
func GenerateOrderNo() string {
	now := time.Now()
	return fmt.Sprintf("ORD-%s-%s-%04d",
		now.Format("20060102"),
		now.Format("150405"),
		now.UnixNano()%10000,
	)
}

// GenerateVisaOrderNo generates a visa order number: VISA-YYYYMMDD-HHMMSS-XXXX.
// Exported so outbound booking handlers can create a linked VisaOrder.
func GenerateVisaOrderNo() string {
	now := time.Now()
	return fmt.Sprintf("VISA-%s-%s-%04d",
		now.Format("20060102"),
		now.Format("150405"),
		now.UnixNano()%10000,
	)
}

// --- Response DTOs ---

// OrderListItem is a summary of an order for list view.
type OrderListItem struct {
	ID               int64   `json:"id"`
	OrderNo          string  `json:"order_no"`
	OrderStatus      string  `json:"order_status"`
	ProductID        int64   `json:"product_id"`
	ProductName      string  `json:"product_name"`
	CoverImage       string  `json:"cover_image"`
	Days             int     `json:"days"`
	AdultCount       int     `json:"adult_count"`
	ChildCount       int     `json:"child_count"`
	InfantCount      int     `json:"infant_count"`
	PayableAmount    int64   `json:"payable_amount"`
	CreatedAt        string  `json:"created_at"`
}

// OrderDetailResponse is the full order detail.
type OrderDetailResponse struct {
	ID                     int64                    `json:"id"`
	OrderNo                string                   `json:"order_no"`
	OrderStatus            string                   `json:"order_status"`
	PaymentStatus          string                   `json:"payment_status"`
	ProductID              int64                    `json:"product_id"`
	ProductName            string                   `json:"product_name"`
	CoverImage             string                   `json:"cover_image"`
	Days                   int                      `json:"days"`
	DepartureDate          string                   `json:"departure_date"`
	ReturnDate             string                   `json:"return_date"`
	AdultCount             int                      `json:"adult_count"`
	ChildCount             int                      `json:"child_count"`
	InfantCount            int                      `json:"infant_count"`
	TotalAmount            int64                    `json:"total_amount"`
	DiscountAmount         int64                    `json:"discount_amount"`
	PayableAmount          int64                    `json:"payable_amount"`
	SingleSupplementAmount int64                    `json:"single_supplement_amount"`
	AddonAmount            int64                    `json:"addon_amount"`
	ContactName            string                   `json:"contact_name"`
	ContactPhone           string                   `json:"contact_phone"`
	Travellers             []OrderTravellerResponse `json:"travellers"`
	StatusLogs             []OrderStatusLogResponse `json:"status_logs"`
	CreatedAt              string                   `json:"created_at"`
	PaidAt                 string                   `json:"paid_at,omitempty"`
	ExpireAt               string                   `json:"expire_at"`
	CancelReason           string                   `json:"cancel_reason,omitempty"`
}

// OrderTravellerResponse is the traveller info in order detail (with masked sensitive fields).
type OrderTravellerResponse struct {
	ID            int64  `json:"id"`
	RealName      string `json:"real_name"`
	IDCardNo      string `json:"id_card_no"`
	Phone         string `json:"phone"`
	BirthDate     string `json:"birth_date,omitempty"`
	Gender        string `json:"gender"`
	IsChild       bool   `json:"is_child"`
	IsInfant      bool   `json:"is_infant"`
	LinkedAdultID *int64 `json:"linked_adult_id,omitempty"`
}

// OrderStatusLogResponse is the status log entry.
type OrderStatusLogResponse struct {
	FromStatus   string `json:"from_status"`
	ToStatus     string `json:"to_status"`
	OperatorType string `json:"operator_type"`
	Reason       string `json:"reason"`
	CreatedAt    string `json:"created_at"`
}

// toOrderListItem converts a MainOrder to an OrderListItem.
func (s *OrderService) toOrderListItem(order *ordermodel.MainOrder) OrderListItem {
	return OrderListItem{
		ID:            order.ID,
		OrderNo:       order.OrderNo,
		OrderStatus:   order.OrderStatus,
		ProductID:     order.ProductID,
		AdultCount:    order.AdultCount,
		ChildCount:    order.ChildCount,
		InfantCount:   order.InfantCount,
		PayableAmount: order.PayableAmount,
		CreatedAt:     order.CreatedAt.Format(time.RFC3339),
	}
}

// toOrderDetailResponse converts a MainOrder to an OrderDetailResponse.
func (s *OrderService) toOrderDetailResponse(order *ordermodel.MainOrder) *OrderDetailResponse {
	resp := &OrderDetailResponse{
		ID:                     order.ID,
		OrderNo:                order.OrderNo,
		OrderStatus:            order.OrderStatus,
		PaymentStatus:          order.PaymentStatus,
		ProductID:              order.ProductID,
		AdultCount:             order.AdultCount,
		ChildCount:             order.ChildCount,
		InfantCount:            order.InfantCount,
		TotalAmount:            order.TotalAmount,
		DiscountAmount:         order.DiscountAmount,
		PayableAmount:          order.PayableAmount,
		SingleSupplementAmount: order.SingleSupplementAmount,
		AddonAmount:            order.AddonAmount,
		ContactName:            order.ContactName,
		ContactPhone:           order.ContactPhone,
		CreatedAt:              order.CreatedAt.Format(time.RFC3339),
		ExpireAt:               order.CreatedAt.Add(30 * time.Minute).Format(time.RFC3339),
		CancelReason:           order.CancelReason,
	}

	if order.PaidAt != nil {
		resp.PaidAt = order.PaidAt.Format(time.RFC3339)
	}

	// Convert travellers (decrypt and mask)
	resp.Travellers = make([]OrderTravellerResponse, len(order.Travellers))
	for i, t := range order.Travellers {
		tr := OrderTravellerResponse{
			ID:            t.ID,
			Phone:         t.Phone,
			Gender:        t.Gender,
			IsChild:       t.IsChild,
			IsInfant:      t.IsInfant,
			LinkedAdultID: t.LinkedAdultID,
		}

		// Decrypt and mask sensitive fields
		if s.encryptor != nil {
			if name, err := s.encryptor.Decrypt(t.RealName); err == nil {
				tr.RealName = maskName(name)
			}
			if idCard, err := s.encryptor.Decrypt(t.IDCardNo); err == nil {
				tr.IDCardNo = maskIDCard(idCard)
			}
		}

		if t.BirthDate != nil {
			tr.BirthDate = t.BirthDate.Format("2006-01-02")
		}

		resp.Travellers[i] = tr
	}

	// Convert status logs
	resp.StatusLogs = make([]OrderStatusLogResponse, len(order.StatusLogs))
	for i, l := range order.StatusLogs {
		resp.StatusLogs[i] = OrderStatusLogResponse{
			FromStatus:   l.FromStatus,
			ToStatus:     l.ToStatus,
			OperatorType: l.OperatorType,
			Reason:       l.Reason,
			CreatedAt:    l.CreatedAt.Format(time.RFC3339),
		}
	}

	return resp
}

// maskName masks a real name, showing only the surname.
func maskName(name string) string {
	runes := []rune(name)
	if len(runes) <= 1 {
		return name
	}
	return string(runes[0]) + "**"
}

// maskIDCard masks an ID card number.
func maskIDCard(idCard string) string {
	if len(idCard) < 14 {
		return "****"
	}
	return idCard[:6] + "********" + idCard[14:]
}

// OrderStatsResponse holds order count statistics by status.
type OrderStatsResponse struct {
	PendingPay    int64 `json:"pending_pay"`
	PaidFull      int64 `json:"paid_full"`
	PendingTravel int64 `json:"pending_travel"`
	Refunding     int64 `json:"refunding"`
	Completed     int64 `json:"completed"`
	Cancelled     int64 `json:"cancelled"`
	Total         int64 `json:"total"`
}

// GetOrderStats returns order counts grouped by status for a user.
func (s *OrderService) GetOrderStats(ctx context.Context, tenantID, userID int64) (*OrderStatsResponse, error) {
	stats := &OrderStatsResponse{}

	// Count by each status group
	statuses := []struct {
		status string
		target *int64
	}{
		{ordermodel.OrderStatusPendingPay, &stats.PendingPay},
		{ordermodel.OrderStatusPaidFull, &stats.PaidFull},
		{ordermodel.OrderStatusPendingTravel, &stats.PendingTravel},
		{ordermodel.OrderStatusRefunding, &stats.Refunding},
		{ordermodel.OrderStatusCompleted, &stats.Completed},
		{ordermodel.OrderStatusCancelled, &stats.Cancelled},
	}

	for _, st := range statuses {
		count, err := s.orderRepo.CountByUserAndStatus(ctx, tenantID, userID, st.status)
		if err != nil {
			return nil, fmt.Errorf("count orders by status %s: %w", st.status, err)
		}
		*st.target = count
	}

	stats.Total = stats.PendingPay + stats.PaidFull + stats.PendingTravel +
		stats.Refunding + stats.Completed + stats.Cancelled

	return stats, nil
}

// ValidateConfirmTransition checks if an order status allows confirmation (FR-017).
// Only in_travel and completed (idempotent) orders can be confirmed.
func ValidateConfirmTransition(currentStatus string) error {
	switch currentStatus {
	case ordermodel.OrderStatusInTravel, ordermodel.OrderStatusCompleted:
		return nil
	default:
		return fmt.Errorf("order with status '%s' cannot be confirmed", currentStatus)
	}
}

// ConfirmOrder confirms travel completion for an order.
// Transitions from in_travel to completed.
func (s *OrderService) ConfirmOrder(ctx context.Context, tenantID, userID, orderID int64) error {
	order, err := s.orderRepo.FindByID(ctx, tenantID, orderID)
	if err != nil {
		return ErrOrderNotFound
	}

	// Verify ownership
	if order.UserID != userID {
		return ErrOrderNotFound
	}

	// Validate status transition
	if err := ValidateConfirmTransition(order.OrderStatus); err != nil {
		return err
	}

	// Already completed (idempotent)
	if order.OrderStatus == ordermodel.OrderStatusCompleted {
		return nil
	}

	// Transition to completed using repository's transactional UpdateStatus
	if err := s.orderRepo.UpdateStatus(
		ctx, tenantID, orderID,
		ordermodel.OrderStatusInTravel,
		ordermodel.OrderStatusCompleted,
		"user",
		&userID,
		"travel confirmed by user",
	); err != nil {
		return fmt.Errorf("update order status: %w", err)
	}

	return nil
}
