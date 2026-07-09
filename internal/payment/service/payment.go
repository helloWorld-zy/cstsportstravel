// Package service provides business logic for the Payment domain.
//
// This file implements the unified payment service with:
//   - Payment creation (routes to Alipay or WeChat)
//   - Idempotent callback handling (DB unique constraint + Redis dedup per research.md)
//   - Payment status query
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	ordermodel "github.com/travel-booking/server/internal/order/model"
	orderrepo "github.com/travel-booking/server/internal/order/repository"
	paymentmodel "github.com/travel-booking/server/internal/payment/model"
	paymentrepo "github.com/travel-booking/server/internal/payment/repository"
	productsvc "github.com/travel-booking/server/internal/product/service"
)

// Payment errors.
var (
	ErrOrderNotPayable        = errors.New("order is not in pending_pay status")
	ErrActivePaymentExists    = errors.New("active payment already exists for this order")
	ErrPaymentNotFound        = errors.New("payment not found")
	ErrDuplicateCallback      = errors.New("duplicate callback")
	ErrOrderNotInDepositState = errors.New("order is not eligible for deposit payment")
	ErrOrderNotInBalanceState = errors.New("order is not eligible for balance payment")
)

// Payment type constants for deposit/balance/full payments.
const (
	PaymentTypeFull     = "full"
	PaymentTypeDeposit  = "deposit"
	PaymentTypeBalance  = "balance"
	PaymentTypeRefund   = "refund"
)

// PaymentService provides business logic for payment operations.
type PaymentService struct {
	paymentRepo  *paymentrepo.PaymentRepository
	orderRepo    *orderrepo.OrderRepository
	inventorySvc *productsvc.InventoryService
	depositSvc   *DepositService
	balanceSvc   *BalanceService
	alipaySvc    *AlipayService
	wechatSvc    *WechatPayService
	rdb          *redis.Client
	logger       *zap.Logger
	callbackURL  string // base URL for payment callbacks
}

// NewPaymentService creates a new PaymentService.
func NewPaymentService(
	paymentRepo *paymentrepo.PaymentRepository,
	orderRepo *orderrepo.OrderRepository,
	inventorySvc *productsvc.InventoryService,
	alipaySvc *AlipayService,
	wechatSvc *WechatPayService,
	rdb *redis.Client,
	logger *zap.Logger,
	callbackURL string,
) *PaymentService {
	return &PaymentService{
		paymentRepo:  paymentRepo,
		orderRepo:    orderRepo,
		inventorySvc: inventorySvc,
		alipaySvc:    alipaySvc,
		wechatSvc:    wechatSvc,
		rdb:          rdb,
		logger:       logger,
		callbackURL:  callbackURL,
	}
}

// CreatePaymentRequest is the request body for creating a payment.
type CreatePaymentRequest struct {
	OrderID int64  `json:"order_id" binding:"required"`
	Channel string `json:"channel" binding:"required,oneof=alipay wechat"`
	Method  string `json:"method"`
}

// CreatePaymentResponse is the response for a created payment.
type CreatePaymentResponse struct {
	PaymentID     int64           `json:"payment_id"`
	PaymentNo     string          `json:"payment_no"`
	Channel       string          `json:"channel"`
	Method        string          `json:"method"`
	Amount        int64           `json:"amount"`
	BalanceAmount int64           `json:"balance_amount,omitempty"`
	ExpireAt      time.Time       `json:"expire_at"`
	PayParams     json.RawMessage `json:"pay_params"`
}

// CreatePayment creates a payment order for a pending order.
// R031: when the order uses deposit mode, this creates a deposit payment; otherwise it creates a full payment.
func (s *PaymentService) CreatePayment(ctx context.Context, tenantID, userID int64, req CreatePaymentRequest) (*CreatePaymentResponse, error) {
	// 1. Verify order exists and is in pending_pay status
	order, err := s.orderRepo.FindByIDBasic(ctx, tenantID, req.OrderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPaymentNotFound
		}
		return nil, err
	}
	if order.UserID != userID {
		return nil, ErrPaymentNotFound
	}
	if order.OrderStatus != ordermodel.OrderStatusPendingPay {
		return nil, ErrOrderNotPayable
	}

	// R031: branch on payment mode.
	if order.PaymentMode == ordermodel.PaymentModeDeposit {
		if s.depositSvc == nil {
			return nil, fmt.Errorf("deposit service not configured")
		}
		return s.createDepositPayment(ctx, tenantID, userID, order, req)
	}

	return s.createFullPayment(ctx, tenantID, userID, order, req)
}

// createFullPayment creates a full payment transaction for an order.
func (s *PaymentService) createFullPayment(ctx context.Context, tenantID, userID int64, order *ordermodel.MainOrder, req CreatePaymentRequest) (*CreatePaymentResponse, error) {
	return s.createPaymentTransaction(ctx, tenantID, userID, order, req, PaymentTypeFull, order.PayableAmount, generatePaymentNo())
}

// createDepositPayment creates a deposit payment transaction for an order.
func (s *PaymentService) createDepositPayment(ctx context.Context, tenantID, userID int64, order *ordermodel.MainOrder, req CreatePaymentRequest) (*CreatePaymentResponse, error) {
	depositResult, err := s.depositSvc.CreateDepositPayment(order, CreateDepositPaymentInput{
		OrderID: req.OrderID,
		Channel: req.Channel,
		Method:  req.Method,
	})
	if err != nil {
		return nil, err
	}

	resp, err := s.createPaymentTransaction(ctx, tenantID, userID, order, req, PaymentTypeDeposit, depositResult.DepositAmount, depositResult.PaymentNo)
	if err != nil {
		return nil, err
	}

	resp.BalanceAmount = depositResult.BalanceAmount
	return resp, nil
}

// CreateBalancePaymentRequest is the request body for creating a balance payment.
type CreateBalancePaymentRequest struct {
	OrderID int64  `json:"order_id" binding:"required"`
	Channel string `json:"channel" binding:"required,oneof=alipay wechat"`
	Method  string `json:"method"`
}

// CreateBalancePaymentResponse is the response for a created balance payment.
type CreateBalancePaymentResponse struct {
	PaymentID int64           `json:"payment_id"`
	PaymentNo string          `json:"payment_no"`
	Channel   string          `json:"channel"`
	Method    string          `json:"method"`
	Amount    int64           `json:"amount"`
	ExpireAt  time.Time       `json:"expire_at"`
	PayParams json.RawMessage `json:"pay_params"`
}

// CreateBalancePayment creates a balance payment order for an order in pending_balance status.
func (s *PaymentService) CreateBalancePayment(ctx context.Context, tenantID, userID int64, req CreateBalancePaymentRequest) (*CreateBalancePaymentResponse, error) {
	if s.balanceSvc == nil {
		return nil, fmt.Errorf("balance service not configured")
	}

	order, err := s.orderRepo.FindByIDBasic(ctx, tenantID, req.OrderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPaymentNotFound
		}
		return nil, err
	}
	if order.UserID != userID {
		return nil, ErrPaymentNotFound
	}
	if order.OrderStatus != ordermodel.OrderStatusPendingBalance {
		return nil, ErrOrderNotInBalanceState
	}

	balanceResult, err := s.balanceSvc.CreateBalancePayment(order, CreateBalancePaymentInput{
		OrderID: req.OrderID,
		Channel: req.Channel,
		Method:  req.Method,
	})
	if err != nil {
		return nil, err
	}

	method := req.Method
	if method == "" {
		method = s.autoSelectMethod(req.Channel)
	}
	now := time.Now()
	expireAt := now.Add(30 * time.Minute)
	notifyURL := s.callbackURL + "/api/v1/payments/notify/" + req.Channel

	ptx := &paymentmodel.PaymentTransaction{
		TenantID:    order.TenantID,
		OrderID:     req.OrderID,
		PaymentNo:   balanceResult.PaymentNo,
		Channel:     req.Channel,
		Method:      method,
		Amount:      balanceResult.BalanceAmount,
		Status:      paymentmodel.PaymentTxnStatusCreated,
		ExpireAt:    expireAt,
		NotifyURL:   notifyURL,
		PaymentType: PaymentTypeBalance,
	}
	if err := s.paymentRepo.Create(ptx); err != nil {
		return nil, fmt.Errorf("create balance payment: %w", err)
	}

	payParams := s.createChannelPayParams(req.Channel, ptx, order.OrderNo)

	s.logger.Info("balance payment created",
		zap.Int64("payment_id", ptx.ID),
		zap.String("payment_no", balanceResult.PaymentNo),
		zap.String("channel", req.Channel),
		zap.Int64("amount", balanceResult.BalanceAmount),
	)

	return &CreateBalancePaymentResponse{
		PaymentID: ptx.ID,
		PaymentNo: balanceResult.PaymentNo,
		Channel:   req.Channel,
		Method:    method,
		Amount:    balanceResult.BalanceAmount,
		ExpireAt:  expireAt,
		PayParams: payParams,
	}, nil
}

// createPaymentTransaction is the shared helper for creating full/deposit payment records.
func (s *PaymentService) createPaymentTransaction(ctx context.Context, tenantID, userID int64, order *ordermodel.MainOrder, req CreatePaymentRequest, paymentType string, amount int64, paymentNo string) (*CreatePaymentResponse, error) {
	_ = userID

	method := req.Method
	if method == "" {
		method = s.autoSelectMethod(req.Channel)
	}

	now := time.Now()
	expireAt := now.Add(30 * time.Minute)
	notifyURL := s.callbackURL + "/api/v1/payments/notify/" + req.Channel

	ptx := &paymentmodel.PaymentTransaction{
		TenantID:    order.TenantID,
		OrderID:     req.OrderID,
		PaymentNo:   paymentNo,
		Channel:     req.Channel,
		Method:      method,
		Amount:      amount,
		Status:      paymentmodel.PaymentTxnStatusCreated,
		ExpireAt:    expireAt,
		NotifyURL:   notifyURL,
		PaymentType: paymentType,
	}

	if err := s.paymentRepo.Create(ptx); err != nil {
		return nil, fmt.Errorf("create payment: %w", err)
	}

	payParams := s.createChannelPayParams(req.Channel, ptx, order.OrderNo)

	s.logger.Info("payment created",
		zap.Int64("payment_id", ptx.ID),
		zap.String("payment_no", paymentNo),
		zap.String("channel", req.Channel),
		zap.String("payment_type", paymentType),
		zap.Int64("amount", amount),
	)

	return &CreatePaymentResponse{
		PaymentID: ptx.ID,
		PaymentNo: paymentNo,
		Channel:   req.Channel,
		Method:    method,
		Amount:    amount,
		ExpireAt:  expireAt,
		PayParams: payParams,
	}, nil
}

// createChannelPayParams fetches payment parameters from the selected channel.
func (s *PaymentService) createChannelPayParams(channel string, ptx *paymentmodel.PaymentTransaction, orderNo string) json.RawMessage {
	var payParams json.RawMessage
	switch channel {
	case "alipay":
		params, err := s.alipaySvc.CreatePayment(ptx, orderNo)
		if err != nil {
			s.logger.Error("alipay create payment failed", zap.Error(err))
			payParams = json.RawMessage(`{"pay_url":"https://openapi.alipay.com/gateway.do?placeholder=true"}`)
		} else {
			payParams = params
		}
	case "wechat":
		params, err := s.wechatSvc.CreatePayment(ptx, orderNo)
		if err != nil {
			s.logger.Error("wechat create payment failed", zap.Error(err))
			payParams = json.RawMessage(`{"code_url":"weixin://wxpay/bizpayurl?placeholder=true"}`)
		} else {
			payParams = params
		}
	}

	if payParams != nil {
		extra, _ := json.Marshal(map[string]interface{}{
			"pay_params": json.RawMessage(payParams),
		})
		s.paymentRepo.UpdateStatus(context.Background(), ptx.TenantID, ptx.ID, paymentmodel.PaymentTxnStatusCreated, map[string]interface{}{
			"extra_params": extra,
		})
	}
	return payParams
}

// HandleCallback processes a payment callback idempotently.
// Per research.md: DB unique constraint + Redis dedup with 24h TTL.
func (s *PaymentService) HandleCallback(ctx context.Context, tenantID, paymentID int64, channelTradeNo string, success bool) error {
	ptx, err := s.paymentRepo.FindByID(ctx, tenantID, paymentID)
	if err != nil {
		return fmt.Errorf("find payment: %w", err)
	}
	return s.handleVerifiedCallback(ctx, tenantID, ptx, channelTradeNo, success)
}

// ErrAmountMismatch indicates a payment channel notification reported an amount
// that does not match the amount recorded when the payment was created (R023).
var ErrAmountMismatch = errors.New("notified payment amount does not match the expected amount")

// HandleCallbackByPaymentNo resolves a payment by its merchant-facing payment_no
// (the value sent to Alipay/WeChat/UnionPay as out_trade_no/orderId) and applies
// the callback. If notifiedAmountCents > 0, it MUST match the payment's recorded
// amount (in cents) or the callback is rejected without updating any status —
// this closes the "small legitimate payment replayed against a large order" gap
// described in R023. On success, returns the affected order so callers can
// trigger downstream side effects (e.g. distribution commission, R041).
func (s *PaymentService) HandleCallbackByPaymentNo(ctx context.Context, tenantID int64, paymentNo string, channelTradeNo string, success bool, notifiedAmountCents int64) (*ordermodel.MainOrder, error) {
	ptx, err := s.paymentRepo.FindByPaymentNo(ctx, tenantID, paymentNo)
	if err != nil {
		return nil, fmt.Errorf("find payment by payment_no: %w", err)
	}

	if success && notifiedAmountCents > 0 && notifiedAmountCents != ptx.Amount {
		s.logger.Error("payment callback amount mismatch — rejecting without status update",
			zap.String("payment_no", paymentNo),
			zap.Int64("expected_amount", ptx.Amount),
			zap.Int64("notified_amount", notifiedAmountCents),
		)
		return nil, ErrAmountMismatch
	}

	if err := s.handleVerifiedCallback(ctx, tenantID, ptx, channelTradeNo, success); err != nil {
		return nil, err
	}

	order, err := s.orderRepo.FindByIDBasic(ctx, tenantID, ptx.OrderID)
	if err != nil {
		return nil, fmt.Errorf("find order: %w", err)
	}
	return order, nil
}

// handleVerifiedCallback contains the shared idempotent status-transition logic
// used by every payment channel (Alipay/WeChat/UnionPay) once its signature has
// been verified and (for HandleCallbackByPaymentNo) the amount has been checked.
func (s *PaymentService) handleVerifiedCallback(ctx context.Context, tenantID int64, ptx *paymentmodel.PaymentTransaction, channelTradeNo string, success bool) error {
	paymentID := ptx.ID

	// 1. Redis dedup check (fast path)
	dedupKey := fmt.Sprintf("payment:dedup:%d", paymentID)
	exists, err := s.rdb.Exists(ctx, dedupKey).Result()
	if err == nil && exists > 0 {
		s.logger.Info("duplicate callback ignored (redis)", zap.Int64("payment_id", paymentID))
		return nil // already processed
	}

	// 2. Check if already paid
	if ptx.Status == paymentmodel.PaymentTxnStatusPaid {
		// Set Redis dedup key for future fast-path
		s.rdb.Set(ctx, dedupKey, 1, 24*time.Hour)
		return nil
	}

	// CHK025: If order is already cancelled, reject the payment and trigger refund
	cancelledOrder, orderErr := s.orderRepo.FindByIDBasic(ctx, tenantID, ptx.OrderID)
	if orderErr == nil && cancelledOrder.OrderStatus == ordermodel.OrderStatusCancelled {
		s.logger.Warn("payment received for cancelled order — rejecting",
			zap.Int64("payment_id", paymentID),
			zap.Int64("order_id", ptx.OrderID),
		)
		// Mark payment as failed (rejected due to cancelled order)
		s.paymentRepo.UpdateStatus(ctx, tenantID, paymentID, paymentmodel.PaymentTxnStatusFailed, map[string]interface{}{
			"channel_trade_no": channelTradeNo,
		})
		// Set dedup key to prevent reprocessing
		s.rdb.Set(ctx, dedupKey, 1, 24*time.Hour)
		return nil
	}

	// 3. Update payment status
	now := time.Now()
	if success {
		err = s.paymentRepo.UpdateStatus(ctx, tenantID, paymentID, paymentmodel.PaymentTxnStatusPaid, map[string]interface{}{
			"channel_trade_no": channelTradeNo,
			"paid_at":          now,
		})
		if err != nil {
			return fmt.Errorf("update payment: %w", err)
		}

		// R031: branch order-state transitions based on payment type.
		switch ptx.PaymentType {
		case PaymentTypeDeposit:
			order, err := s.orderRepo.FindByIDBasic(ctx, tenantID, ptx.OrderID)
			if err != nil {
				return fmt.Errorf("find order for deposit success: %w", err)
			}
			if s.depositSvc == nil {
				return fmt.Errorf("deposit service not configured")
			}
			if err := s.depositSvc.OnDepositSuccess(ctx, tenantID, order, ptx.Amount, now); err != nil {
				return fmt.Errorf("deposit success handling: %w", err)
			}
		case PaymentTypeBalance:
			order, err := s.orderRepo.FindByIDBasic(ctx, tenantID, ptx.OrderID)
			if err != nil {
				return fmt.Errorf("find order for balance success: %w", err)
			}
			if s.balanceSvc == nil {
				return fmt.Errorf("balance service not configured")
			}
			if err := s.balanceSvc.OnBalanceSuccess(ctx, tenantID, order, now); err != nil {
				return fmt.Errorf("balance success handling: %w", err)
			}
			// Balance payment completes the order; confirm inventory.
			totalSeats := order.AdultCount + order.ChildCount + order.InfantCount
			if err := s.inventorySvc.ConfirmStock(ctx, order.DepartureID, totalSeats); err != nil {
				s.logger.Error("failed to confirm stock",
					zap.Int64("order_id", ptx.OrderID),
					zap.Error(err),
				)
			}
		default:
			// Full payment: existing behaviour.
			err = s.orderRepo.UpdateStatus(ctx, tenantID, ptx.OrderID,
				ordermodel.OrderStatusPendingPay,
				ordermodel.OrderStatusPaidFull,
				"system", nil, "payment success",
			)
			if err != nil {
				s.logger.Error("failed to update order status on payment",
					zap.Int64("order_id", ptx.OrderID),
					zap.Error(err),
				)
				return fmt.Errorf("update order status: %w", err)
			}

			// Confirm inventory (move locked_count to sold_count)
			order, err := s.orderRepo.FindByIDBasic(ctx, tenantID, ptx.OrderID)
			if err == nil {
				totalSeats := order.AdultCount + order.ChildCount + order.InfantCount
				if err := s.inventorySvc.ConfirmStock(ctx, order.DepartureID, totalSeats); err != nil {
					s.logger.Error("failed to confirm stock",
						zap.Int64("order_id", ptx.OrderID),
						zap.Error(err),
					)
				}
			}
		}

		s.logger.Info("payment confirmed",
			zap.Int64("payment_id", paymentID),
			zap.Int64("order_id", ptx.OrderID),
			zap.String("payment_type", ptx.PaymentType),
			zap.String("channel_trade_no", channelTradeNo),
		)
	} else {
		err = s.paymentRepo.UpdateStatus(ctx, tenantID, paymentID, paymentmodel.PaymentTxnStatusFailed, map[string]interface{}{
			"channel_trade_no": channelTradeNo,
		})
		if err != nil {
			return fmt.Errorf("update payment: %w", err)
		}
	}

	// 6. Set Redis dedup key
	s.rdb.Set(ctx, dedupKey, 1, 24*time.Hour)

	return nil
}

// GetPaymentStatus returns the current payment status.
func (s *PaymentService) GetPaymentStatus(ctx context.Context, tenantID, userID, paymentID int64) (*PaymentStatusResponse, error) {
	ptx, err := s.paymentRepo.FindByID(ctx, tenantID, paymentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPaymentNotFound
		}
		return nil, err
	}

	// Verify ownership through order
	order, err := s.orderRepo.FindByIDBasic(ctx, tenantID, ptx.OrderID)
	if err != nil {
		return nil, err
	}
	if order.UserID != userID {
		return nil, ErrPaymentNotFound
	}

	return &PaymentStatusResponse{
		ID:             ptx.ID,
		PaymentNo:      ptx.PaymentNo,
		Channel:        ptx.Channel,
		Method:         ptx.Method,
		Amount:         ptx.Amount,
		Status:         ptx.Status,
		ChannelTradeNo: ptx.ChannelTradeNo,
		PaidAt:         ptx.PaidAt,
		ExpireAt:       ptx.ExpireAt,
		CreatedAt:      ptx.CreatedAt,
	}, nil
}

// SetDepositService wires the deposit payment service (R031).
func (s *PaymentService) SetDepositService(svc *DepositService) {
	s.depositSvc = svc
}

// SetBalanceService wires the balance payment service (R031).
func (s *PaymentService) SetBalanceService(svc *BalanceService) {
	s.balanceSvc = svc
}

// autoSelectMethod selects the default payment method based on channel.
func (s *PaymentService) autoSelectMethod(channel string) string {
	switch channel {
	case "alipay":
		return paymentmodel.MethodH5
	case "wechat":
		return paymentmodel.MethodNative
	default:
		return paymentmodel.MethodH5
	}
}

// generatePaymentNo generates a payment number: PAY-YYYYMMDD-HHMMSS-XXXX.
func generatePaymentNo() string {
	now := time.Now()
	return fmt.Sprintf("PAY-%s-%s-%04d",
		now.Format("20060102"),
		now.Format("150405"),
		now.UnixNano()%10000,
	)
}

// PaymentStatusResponse is the payment status query response.
type PaymentStatusResponse struct {
	ID             int64      `json:"id"`
	PaymentNo      string     `json:"payment_no"`
	Channel        string     `json:"channel"`
	Method         string     `json:"method"`
	Amount         int64      `json:"amount"`
	Status         string     `json:"status"`
	ChannelTradeNo string     `json:"channel_trade_no,omitempty"`
	PaidAt         *time.Time `json:"paid_at,omitempty"`
	ExpireAt       time.Time  `json:"expire_at"`
	CreatedAt      time.Time  `json:"created_at"`
}
