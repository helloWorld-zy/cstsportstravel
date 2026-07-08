// Package handler provides HTTP handlers for the Order domain.
package handler

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/order/model"
	"github.com/travel-booking/server/internal/order/repository"
	orderservice "github.com/travel-booking/server/internal/order/service"
	productservice "github.com/travel-booking/server/internal/product/service"
)

// OutboundBookingHandler handles outbound travel booking requests
// with passport validation and visa service selection.
type OutboundBookingHandler struct {
	orderService  *orderservice.OrderService
	passportSvc   *orderservice.PassportService
	visaOrderRepo *repository.VisaOrderRepository
	logger        *zap.Logger
}

// NewOutboundBookingHandler creates a new OutboundBookingHandler.
func NewOutboundBookingHandler(
	orderService *orderservice.OrderService,
	passportSvc *orderservice.PassportService,
	visaOrderRepo *repository.VisaOrderRepository,
	logger *zap.Logger,
) *OutboundBookingHandler {
	return &OutboundBookingHandler{
		orderService:  orderService,
		passportSvc:   passportSvc,
		visaOrderRepo: visaOrderRepo,
		logger:        logger,
	}
}

// OutboundBookingRequest is the request body for outbound travel booking.
type OutboundBookingRequest struct {
	ProductID   int64                    `json:"product_id" binding:"required"`
	DepartureID int64                    `json:"departure_id" binding:"required"`
	AdultCount  int                      `json:"adult_count" binding:"required,min=1"`
	ChildCount  int                      `json:"child_count"`
	InfantCount int                      `json:"infant_count"`
	Travellers  []OutboundTravellerInput `json:"travellers" binding:"required,min=1"`
	VisaService bool                     `json:"visa_service"`
	CountryID   int64                    `json:"country_id"` // required when visa_service=true
	VisaType    string                   `json:"visa_type"`  // required when visa_service=true
	AddonIDs    []int64                  `json:"addon_ids"`
}

// OutboundTravellerInput extends traveller input with passport fields for outbound travel.
type OutboundTravellerInput struct {
	NameCN                    string `json:"name_cn" binding:"required"`
	NamePinyin                string `json:"name_pinyin" binding:"required"`
	IDCardNo                  string `json:"id_card_no" binding:"required"`
	PassportNo                string `json:"passport_no" binding:"required"`
	PassportExpiry            string `json:"passport_expiry" binding:"required"`
	IssuePlace                string `json:"issue_place"`
	Nationality               string `json:"nationality" binding:"required"`
	Phone                     string `json:"phone"`
	BirthDate                 string `json:"birth_date"`
	Gender                    string `json:"gender"`
	IsChild                   bool   `json:"is_child"`
	IsInfant                  bool   `json:"is_infant"`
	LinkedAdultTravellerIndex *int   `json:"linked_adult_traveller_index,omitempty"`
}

// CreateOutboundBooking handles POST /api/v2/orders/outbound.
// Flow: validate user → validate product/departure → validate travellers (incl.
// age-category cross-check) → validate passport expiry (per FR-121, using the
// destination country's configured validity window) → lock stock → calculate
// price → create order. Passport validation happens centrally inside
// OrderService.CreateOrder for outbound-type products (see R028/R029) so it
// cannot be bypassed by calling the generic order endpoint directly.
func (h *OutboundBookingHandler) CreateOutboundBooking(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "authentication required")
		return
	}
	tenantID := middleware.GetTenantID(c)

	var req OutboundBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}
	if req.VisaService && (req.CountryID == 0 || req.VisaType == "") {
		response.BadRequest(c, "country_id and visa_type are required when visa_service is true")
		return
	}

	// 1. Convert to generic order request (passport expiry + age-category
	// validation happens inside OrderService.CreateOrder).
	travellers := make([]orderservice.TravellerInput, len(req.Travellers))
	for i, t := range req.Travellers {
		travellers[i] = orderservice.TravellerInput{
			RealName:                  t.NameCN,
			IDCardNo:                  t.IDCardNo,
			Phone:                     t.Phone,
			BirthDate:                 t.BirthDate,
			Gender:                    t.Gender,
			IsChild:                   t.IsChild,
			IsInfant:                  t.IsInfant,
			LinkedAdultTravellerIndex: t.LinkedAdultTravellerIndex,
			PassportNo:                t.PassportNo,
			PassportExpiry:            t.PassportExpiry,
		}
	}

	addons := make([]orderservice.AddonInput, len(req.AddonIDs))
	for i, id := range req.AddonIDs {
		addons[i] = orderservice.AddonInput{AddonID: id, Quantity: 1}
	}

	orderReq := orderservice.CreateOrderRequest{
		ProductID:    req.ProductID,
		DepartureID:  req.DepartureID,
		AdultCount:   req.AdultCount,
		ChildCount:   req.ChildCount,
		InfantCount:  req.InfantCount,
		Travellers:   travellers,
		Addons:       addons,
		ContactName:  req.Travellers[0].NameCN,
		ContactPhone: req.Travellers[0].Phone,
	}

	// 2. Determine channel
	channel := model.ChannelWeb
	if c.GetHeader("X-Client") == "miniapp" {
		channel = model.ChannelMiniApp
	}

	// 3. Create order via the generic order service (enforces passport +
	// age-category validation for outbound products, locks stock, calculates price).
	result, err := h.orderService.CreateOrder(c.Request.Context(), tenantID, userID, orderReq, channel)
	if err != nil {
		h.handleOutboundError(c, err)
		return
	}

	// 4. Save passport information for each traveller as a reusable profile
	// record (best-effort; failure here must not roll back the already-created order).
	for _, t := range req.Travellers {
		if _, err := h.passportSvc.Create(tenantID, userID, orderservice.UpsertPassportInput{
			NameCN:         t.NameCN,
			NamePinyin:     t.NamePinyin,
			PassportNumber: t.PassportNo,
			PassportExpiry: t.PassportExpiry,
			IssuePlace:     t.IssuePlace,
			Nationality:    t.Nationality,
			Gender:         t.Gender,
			BirthDate:      t.BirthDate,
		}); err != nil {
			h.logger.Error("failed to save passport info",
				zap.Int64("order_id", result.OrderID),
				zap.Error(err),
			)
			// Non-fatal: passport save failure doesn't block order creation
		}
	}

	// 5. If visa service requested, create a linked visa order
	if req.VisaService {
		visaOrder := &model.VisaOrder{
			TenantID:    tenantID,
			VisaOrderNo: orderservice.GenerateVisaOrderNo(),
			MainOrderID: result.OrderID,
			UserID:      userID,
			CountryID:   req.CountryID,
			VisaType:    req.VisaType,
			Status:      model.VisaStatusPendingSubmit,
		}
		if err := h.visaOrderRepo.Create(visaOrder); err != nil {
			h.logger.Error("failed to create visa order",
				zap.Int64("order_id", result.OrderID),
				zap.Error(err),
			)
			// Non-fatal: visa order creation failure is logged but doesn't block booking
		}
	}

	h.logger.Info("outbound booking created",
		zap.Int64("user_id", userID),
		zap.Int64("order_id", result.OrderID),
		zap.String("order_no", result.OrderNo),
		zap.Bool("visa_service", req.VisaService),
		zap.Int("travellers", len(req.Travellers)),
	)

	response.OK(c, result)
}

// handleOutboundError maps service errors to HTTP responses.
func (h *OutboundBookingHandler) handleOutboundError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, orderservice.ErrNotRealNameVerified):
		response.BadRequest(c, "请先完成实名认证后再预订")
	case errors.Is(err, orderservice.ErrPassportRequired):
		response.BadRequest(c, fmt.Sprintf("护照信息不满足出境要求：%s", err.Error()))
	case errors.Is(err, productservice.ErrDepartureNotOpen):
		response.BadRequest(c, "该团期暂不可预订")
	case errors.Is(err, productservice.ErrBookingCutoff):
		response.BadRequest(c, "该团期已过预订截止时间")
	case errors.Is(err, productservice.ErrInsufficientStock):
		response.Conflict(c, "库存不足，请选择其他团期")
	default:
		h.logger.Error("outbound booking failed", zap.Error(err))
		response.InternalServerError(c, "预订处理失败，请稍后重试")
	}
}

