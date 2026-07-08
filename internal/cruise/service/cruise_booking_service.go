package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
	"github.com/travel-booking/server/internal/cruise/repository"
	ordermodel "github.com/travel-booking/server/internal/order/model"
	orderrepo "github.com/travel-booking/server/internal/order/repository"
	orderservice "github.com/travel-booking/server/internal/order/service"
	paymentservice "github.com/travel-booking/server/internal/payment/service"
	"github.com/travel-booking/server/internal/shared/encryption"
	userrepo "github.com/travel-booking/server/internal/user/repository"
)

// CreateCruiseOrderRequest holds the request body for creating a cruise order.
type CreateCruiseOrderRequest struct {
	SailingID        int64              `json:"sailing_id" binding:"required"`
	CabinCategoryID  int64              `json:"cabin_category_id" binding:"required"`
	Guests           []GuestBookingInfo `json:"guests" binding:"required,min=1,max=4"`
	AddonIDs         []int64            `json:"addon_ids"`
	EmergencyContact string             `json:"emergency_contact" binding:"required"`
	EmergencyPhone   string             `json:"emergency_phone" binding:"required"`
	AgreeToPolicy    bool               `json:"agree_to_policy" binding:"required"`
	Channel          string             `json:"channel"`
	Method           string             `json:"method"`
}

// CruiseOrderResult holds the result of a successfully created cruise order.
type CruiseOrderResult struct {
	OrderID         int64           `json:"order_id"`
	OrderNo         string          `json:"order_no"`
	TotalCents      int64           `json:"total_cents"`
	TotalDisplay    string          `json:"total_display"`
	CabinCategoryID int64           `json:"cabin_category_id"`
	SailingID       int64           `json:"sailing_id"`
	PaymentID       int64           `json:"payment_id"`
	PayParams       json.RawMessage `json:"pay_params"`
}

// CruiseBookingService provides business logic for cruise booking operations.
type CruiseBookingService struct {
	db         *gorm.DB
	sailRepo   *repository.SailingRepository
	catRepo    *repository.CabinCategoryRepository
	priceRepo  *repository.CabinPriceRepository
	invSvc     *CabinInventoryService
	orderRepo  *orderrepo.OrderRepository
	userRepo   *userrepo.UserRepository
	paymentSvc *paymentservice.PaymentService
	encryptor  *encryption.Encryptor
	logger     *zap.Logger
}

// NewCruiseBookingService creates a new CruiseBookingService.
func NewCruiseBookingService(
	db *gorm.DB,
	sailRepo *repository.SailingRepository,
	catRepo *repository.CabinCategoryRepository,
	priceRepo *repository.CabinPriceRepository,
	invSvc *CabinInventoryService,
	orderRepo *orderrepo.OrderRepository,
	userRepo *userrepo.UserRepository,
	paymentSvc *paymentservice.PaymentService,
	encryptor *encryption.Encryptor,
	logger *zap.Logger,
) *CruiseBookingService {
	return &CruiseBookingService{
		db:         db,
		sailRepo:   sailRepo,
		catRepo:    catRepo,
		priceRepo:  priceRepo,
		invSvc:     invSvc,
		orderRepo:  orderRepo,
		userRepo:   userRepo,
		paymentSvc: paymentSvc,
		encryptor:  encryptor,
		logger:     logger,
	}
}

// CreateOrder creates a new cruise booking order after validating all guest
// requirements, inventory availability, and pricing.
func (s *CruiseBookingService) CreateOrder(tenantID, userID int64, req CreateCruiseOrderRequest) (*CruiseOrderResult, error) {
	sailing, err := s.sailRepo.FindByID(tenantID, req.SailingID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("航次 %d 不存在", req.SailingID)
		}
		return nil, fmt.Errorf("查询航次: %w", err)
	}
	if !sailing.IsBookable() {
		return nil, fmt.Errorf("航次 %d 当前不可预订 (状态: %s, 销售状态: %s)",
			req.SailingID, sailing.Status, sailing.SalesStatus)
	}

	_, err = s.catRepo.FindByID(tenantID, req.CabinCategoryID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("舱房类别 %d 不存在", req.CabinCategoryID)
		}
		return nil, fmt.Errorf("查询舱房类别: %w", err)
	}

	var primaryBooker *GuestBookingInfo
	for i := range req.Guests {
		if req.Guests[i].IsPrimaryBooker {
			primaryBooker = &req.Guests[i]
			break
		}
	}
	if primaryBooker == nil {
		return nil, fmt.Errorf("必须指定一名主要预订人")
	}

	bookingDate := time.Now()
	if err := ValidatePrimaryBookerAge(primaryBooker.BirthDate, bookingDate); err != nil {
		return nil, err
	}

	for _, g := range req.Guests {
		if err := ValidatePassportExpiry(g.PassportExpiry, sailing.ReturnDate); err != nil {
			return nil, fmt.Errorf("出游人 %s: %w", g.NameCN, err)
		}
	}

	if err := ValidateEmergencyContact(req.EmergencyContact, req.EmergencyPhone, req.Guests); err != nil {
		return nil, err
	}

	if !req.AgreeToPolicy {
		return nil, fmt.Errorf("请先同意退改政策")
	}

	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, fmt.Errorf("查询用户: %w", err)
	}
	if user.RealNameStatus != "verified" {
		return nil, orderservice.ErrNotRealNameVerified
	}

	guestCount := len(req.Guests)
	ctx := context.Background()
	payload, err := s.invSvc.Reserve(ctx, tenantID, ReserveRequest{
		SailingID:       req.SailingID,
		CabinCategoryID: req.CabinCategoryID,
		Count:           guestCount,
	})
	if err != nil {
		s.logger.Error("failed to reserve inventory",
			zap.Int64("tenant_id", tenantID),
			zap.Int64("sailing_id", req.SailingID),
			zap.Int64("cabin_category_id", req.CabinCategoryID),
			zap.Int("guest_count", guestCount),
			zap.Error(err),
		)
		return nil, fmt.Errorf("预留库存失败: %w", err)
	}

	if payload != nil {
		if err := s.invSvc.ScheduleRelease(payload); err != nil {
			s.logger.Error("failed to schedule inventory release",
				zap.Int64("tenant_id", tenantID),
				zap.Int64("sailing_id", req.SailingID),
				zap.Error(err),
			)
		}
	}

	totalCents, err := s.calculatePrice(tenantID, req.SailingID, req.CabinCategoryID, req.Guests)
	if err != nil {
		if releaseErr := s.invSvc.Release(ctx, tenantID, req.SailingID, req.CabinCategoryID, int64(guestCount)); releaseErr != nil {
			s.logger.Error("failed to release inventory after pricing error",
				zap.Int64("tenant_id", tenantID),
				zap.Int64("sailing_id", req.SailingID),
				zap.Error(releaseErr),
			)
		}
		return nil, fmt.Errorf("计算价格: %w", err)
	}

	order, err := s.persistOrder(tenantID, userID, req, totalCents)
	if err != nil {
		if releaseErr := s.invSvc.Release(ctx, tenantID, req.SailingID, req.CabinCategoryID, int64(guestCount)); releaseErr != nil {
			s.logger.Error("failed to release inventory after order persistence error",
				zap.Int64("tenant_id", tenantID),
				zap.Int64("sailing_id", req.SailingID),
				zap.Error(releaseErr),
			)
		}
		return nil, fmt.Errorf("创建订单: %w", err)
	}

	payload.OrderID = order.ID
	if err := s.invSvc.ScheduleRelease(payload); err != nil {
		s.logger.Error("failed to update release task with order id",
			zap.Int64("tenant_id", tenantID),
			zap.Int64("sailing_id", req.SailingID),
			zap.Int64("order_id", order.ID),
			zap.Error(err),
		)
	}

	if req.Channel == "" {
		req.Channel = "alipay"
	}

	paymentResult, err := s.paymentSvc.CreatePayment(ctx, tenantID, userID, paymentservice.CreatePaymentRequest{
		OrderID: order.ID,
		Channel: req.Channel,
		Method:  req.Method,
	})
	if err != nil {
		s.logger.Error("failed to create payment for cruise order",
			zap.Int64("tenant_id", tenantID),
			zap.Int64("order_id", order.ID),
			zap.Error(err),
		)
		if cancelErr := s.orderRepo.UpdateStatus(ctx, tenantID, order.ID,
			ordermodel.OrderStatusPendingPay,
			ordermodel.OrderStatusCancelled,
			"system", nil, "payment creation failed",
		); cancelErr != nil {
			s.logger.Error("failed to cancel order after payment failure", zap.Int64("order_id", order.ID), zap.Error(cancelErr))
		}
		if releaseErr := s.invSvc.Release(ctx, tenantID, req.SailingID, req.CabinCategoryID, int64(guestCount)); releaseErr != nil {
			s.logger.Error("failed to release inventory after payment failure",
				zap.Int64("tenant_id", tenantID),
				zap.Int64("sailing_id", req.SailingID),
				zap.Error(releaseErr),
			)
		}
		return nil, fmt.Errorf("发起支付失败: %w", err)
	}

	result := &CruiseOrderResult{
		OrderID:         order.ID,
		OrderNo:         order.OrderNo,
		TotalCents:      totalCents,
		TotalDisplay:    formatCents(totalCents),
		CabinCategoryID: req.CabinCategoryID,
		SailingID:       req.SailingID,
		PaymentID:       paymentResult.PaymentID,
		PayParams:       paymentResult.PayParams,
	}

	s.logger.Info("cruise order created",
		zap.Int64("tenant_id", tenantID),
		zap.Int64("user_id", userID),
		zap.Int64("order_id", order.ID),
		zap.Int64("sailing_id", req.SailingID),
		zap.Int64("cabin_category_id", req.CabinCategoryID),
		zap.Int("guest_count", guestCount),
		zap.Int64("total_cents", totalCents),
	)

	return result, nil
}

func (s *CruiseBookingService) persistOrder(tenantID, userID int64, req CreateCruiseOrderRequest, totalCents int64) (*ordermodel.MainOrder, error) {
	if s.encryptor == nil {
		return nil, fmt.Errorf("encryptor not configured")
	}

	var primaryBooker *GuestBookingInfo
	for i := range req.Guests {
		if req.Guests[i].IsPrimaryBooker {
			primaryBooker = &req.Guests[i]
			break
		}
	}

	travellers := make([]ordermodel.OrderTraveller, len(req.Guests))
	for i, g := range req.Guests {
		encryptedName, err := s.encryptor.Encrypt(g.NameCN)
		if err != nil {
			return nil, fmt.Errorf("encrypt traveller name: %w", err)
		}
		encryptedPassport, err := s.encryptor.Encrypt(g.PassportNumber)
		if err != nil {
			return nil, fmt.Errorf("encrypt traveller passport: %w", err)
		}

		bd := g.BirthDate
		travellers[i] = ordermodel.OrderTraveller{
			TenantID:  tenantID,
			RealName:  encryptedName,
			IDCardNo:  encryptedPassport,
			BirthDate: &bd,
			Gender:    g.Gender,
		}
	}

	orderNo := orderservice.GenerateOrderNo()
	order := &ordermodel.MainOrder{
		TenantID:      tenantID,
		OrderNo:       orderNo,
		UserID:        userID,
		ProductID:     req.SailingID,
		DepartureID:   req.CabinCategoryID,
		OrderStatus:   ordermodel.OrderStatusPendingPay,
		PaymentStatus: ordermodel.PaymentStatusUnpaid,
		TotalAmount:   totalCents,
		PayableAmount: totalCents,
		AdultCount:    len(req.Guests),
		ChildCount:    0,
		InfantCount:   0,
		AddonAmount:   0,
		ContactName:   primaryBooker.NameCN,
		ContactPhone:  req.EmergencyPhone,
		Channel:       "cruise",
	}

	statusLog := &ordermodel.OrderStatusLog{
		TenantID:     tenantID,
		FromStatus:   "",
		ToStatus:     ordermodel.OrderStatusPendingPay,
		OperatorType: "user",
		Reason:       "cruise order created",
	}

	subOrder := ordermodel.SubOrder{
		TenantID:     tenantID,
		SubOrderNo:   orderNo + "-CR",
		ResourceType: "cruise",
		ResourceID:   &req.SailingID,
		ResourceName: "邮轮订单",
		Status:       "pending",
		Amount:       totalCents,
	}

	if err := s.orderRepo.CreateWithSubOrders(order, travellers, statusLog, []ordermodel.SubOrder{subOrder}); err != nil {
		return nil, err
	}

	return order, nil
}

// calculatePrice computes the total price in cents for all guests based on
// cabin pricing rules and optional age-range overrides.
func (s *CruiseBookingService) calculatePrice(tenantID, sailingID, cabinCategoryID int64, guests []GuestBookingInfo) (int64, error) {
	prices, err := s.priceRepo.FindBySailingAndCategory(tenantID, sailingID, cabinCategoryID)
	if err != nil {
		return 0, fmt.Errorf("查询舱房价格: %w", err)
	}
	if len(prices) == 0 {
		return 0, fmt.Errorf("未找到航次 %d 舱房类别 %d 的价格配置", sailingID, cabinCategoryID)
	}

	priceMap := make(map[int16]*model.CabinPrice, len(prices))
	for i := range prices {
		priceMap[prices[i].GuestOrdinal] = &prices[i]
	}

	var totalCents int64
	now := time.Now()
	for i, g := range guests {
		ordinal := int16(i + 1)
		cp, ok := priceMap[ordinal]
		if !ok {
			return 0, fmt.Errorf("no price for guest_ordinal %d", ordinal)
		}

		age := int16(calculateAge(g.BirthDate, now))
		totalCents += resolveGuestPrice(cp, age)
	}

	return totalCents, nil
}

func resolveGuestPrice(cp *model.CabinPrice, age int16) int64 {
	for _, arp := range cp.AgeRangePrices {
		if arp.MatchesAge(age) {
			return arp.TotalPerPerson()
		}
	}
	return cp.TotalPerPerson()
}

func calculateAge(birthDate, asOf time.Time) int {
	age := asOf.Year() - birthDate.Year()
	if asOf.Month() < birthDate.Month() ||
		(asOf.Month() == birthDate.Month() && asOf.Day() < birthDate.Day()) {
		age--
	}
	return age
}

func formatCents(cents int64) string {
	return fmt.Sprintf("¥%d.%02d", cents/100, cents%100)
}
