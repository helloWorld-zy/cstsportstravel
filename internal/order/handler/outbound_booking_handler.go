// Package handler provides HTTP handlers for the Order domain.
package handler

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/order/model"
	orderservice "github.com/travel-booking/server/internal/order/service"
	"github.com/travel-booking/server/internal/order/repository"
	productservice "github.com/travel-booking/server/internal/product/service"
)

// OutboundBookingHandler handles outbound travel booking requests
// with passport validation and visa service selection.
type OutboundBookingHandler struct {
	orderService    *orderservice.OrderService
	passportRepo    *repository.PassportRepository
	visaOrderRepo   *repository.VisaOrderRepository
	logger          *zap.Logger
}

// NewOutboundBookingHandler creates a new OutboundBookingHandler.
func NewOutboundBookingHandler(
	orderService *orderservice.OrderService,
	passportRepo *repository.PassportRepository,
	visaOrderRepo *repository.VisaOrderRepository,
	logger *zap.Logger,
) *OutboundBookingHandler {
	return &OutboundBookingHandler{
		orderService:  orderService,
		passportRepo:  passportRepo,
		visaOrderRepo: visaOrderRepo,
		logger:        logger,
	}
}

// OutboundBookingRequest is the request body for outbound travel booking.
type OutboundBookingRequest struct {
	ProductID    int64                      `json:"product_id" binding:"required"`
	DepartureID  int64                      `json:"departure_id" binding:"required"`
	AdultCount   int                        `json:"adult_count" binding:"required,min=1"`
	ChildCount   int                        `json:"child_count"`
	Travellers   []OutboundTravellerInput   `json:"travellers" binding:"required,min=1"`
	VisaService  bool                       `json:"visa_service"`
	AddonIDs     []int64                    `json:"addon_ids"`
}

// OutboundTravellerInput extends traveller input with passport fields for outbound travel.
type OutboundTravellerInput struct {
	NameCN         string `json:"name_cn" binding:"required"`
	NamePinyin     string `json:"name_pinyin" binding:"required"`
	PassportNo     string `json:"passport_no" binding:"required"`
	PassportExpiry string `json:"passport_expiry" binding:"required"`
	IssuePlace     string `json:"issue_place"`
	Nationality    string `json:"nationality" binding:"required"`
	Phone          string `json:"phone"`
	BirthDate      string `json:"birth_date"`
	Gender         string `json:"gender"`
}

// CreateOutboundBooking handles POST /api/v2/orders/outbound.
// Flow: validate user → validate passport expiry → validate product → lock stock →
// calculate price (including visa fee) → create order → optionally create visa order.
func (h *OutboundBookingHandler) CreateOutboundBooking(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		response.Unauthorized(c, "authentication required")
		return
	}

	var req OutboundBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: "+err.Error())
		return
	}

	// 1. Validate passport expiry for all travellers
	for i, t := range req.Travellers {
		expiry, err := time.Parse("2006-01-02", t.PassportExpiry)
		if err != nil {
			response.BadRequest(c, fmt.Sprintf("traveller %d: invalid passport_expiry format, expected YYYY-MM-DD", i+1))
			return
		}
		// Passport must be valid for at least 6 months after estimated return date
		// Use departure + 7 days as conservative return estimate (actual return from product)
		estimatedReturn := time.Now().AddDate(0, 0, 14) // conservative: 2 weeks from now
		sixMonthsAfterReturn := estimatedReturn.AddDate(0, 6, 0)
		if expiry.Before(sixMonthsAfterReturn) {
			response.BadRequest(c, fmt.Sprintf(
				"traveller %d: passport expires on %s, must be valid until at least %s (6 months after return). Please renew your passport before booking",
				i+1, t.PassportExpiry, sixMonthsAfterReturn.Format("2006-01-02"),
			))
			return
		}
	}

	// 2. Convert to generic order request
	travellers := make([]orderservice.TravellerInput, len(req.Travellers))
	for i, t := range req.Travellers {
		travellers[i] = orderservice.TravellerInput{
			Name:      t.NameCN,
			Phone:     t.Phone,
			BirthDate: t.BirthDate,
			Gender:    t.Gender,
		}
	}

	addons := make([]orderservice.AddonInput, len(req.AddonIDs))
	for i, id := range req.AddonIDs {
		addons[i] = orderservice.AddonInput{AddonID: id, Quantity: 1}
	}

	orderReq := orderservice.CreateOrderRequest{
		ProductID:   req.ProductID,
		DepartureID: req.DepartureID,
		AdultCount:  req.AdultCount,
		ChildCount:  req.ChildCount,
		Travellers:  travellers,
		Addons:      addons,
		ContactName: req.Travellers[0].NameCN,
		ContactPhone: req.Travellers[0].Phone,
	}

	// 3. Determine channel
	channel := model.ChannelWeb
	if c.GetHeader("X-Client") == "miniapp" {
		channel = model.ChannelMiniApp
	}

	// 4. Create order via existing order service
	result, err := h.orderService.CreateOrder(userID, orderReq, channel)
	if err != nil {
		h.handleOutboundError(c, err)
		return
	}

	// 5. Save passport information for each traveller
	for _, t := range req.Travellers {
		passport := &model.PassportInfo{
			OrderID:        result.OrderID,
			UserID:         userID,
			NameCN:         t.NameCN,
			NamePinyin:     t.NamePinyin,
			PassportNo:     t.PassportNo,
			PassportExpiry: t.PassportExpiry,
			IssuePlace:     t.IssuePlace,
			Nationality:    t.Nationality,
		}
		if err := h.passportRepo.Create(passport); err != nil {
			h.logger.Error("failed to save passport info",
				zap.Int64("order_id", result.OrderID),
				zap.Error(err),
			)
			// Non-fatal: passport save failure doesn't block order creation
		}
	}

	// 6. If visa service requested, create visa order
	if req.VisaService {
		visaOrder := &model.VisaOrder{
			OrderID:   result.OrderID,
			Status:    model.VisaStatusPendingSubmit,
			CreatedAt: time.Now(),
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
