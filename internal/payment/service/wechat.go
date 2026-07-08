package service

import (
	"context"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/core/auth/verifiers"
	"github.com/wechatpay-apiv3/wechatpay-go/core/downloader"
	"github.com/wechatpay-apiv3/wechatpay-go/core/notify"
	"github.com/wechatpay-apiv3/wechatpay-go/core/option"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments/jsapi"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments/native"
	"github.com/wechatpay-apiv3/wechatpay-go/services/refunddomestic"
	"github.com/wechatpay-apiv3/wechatpay-go/utils"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/config"
	paymentmodel "github.com/travel-booking/server/internal/payment/model"
)

// stringPtr returns a pointer to the given string.
func stringPtr(s string) *string {
	return &s
}

// WechatPayService handles WeChat Pay integration.
// Uses wechatpay-go V3 SDK for production.
type WechatPayService struct {
	cfg           config.WechatConfig
	client        *core.Client
	privateKey    *rsa.PrivateKey
	notifyHandler *notify.Handler
	logger        *zap.Logger
}

// NewWechatPayService creates a new WechatPayService.
func NewWechatPayService(cfg config.WechatConfig, logger *zap.Logger) *WechatPayService {
	svc := &WechatPayService{cfg: cfg, logger: logger}

	// Initialize SDK client if configured
	if cfg.MchID != "" && cfg.CertPath != "" {
		privateKey, err := utils.LoadPrivateKeyWithPath(cfg.CertPath)
		if err != nil {
			logger.Error("failed to load wechat private key", zap.Error(err))
			return svc
		}

		ctx := context.Background()
		client, err := core.NewClient(ctx,
			option.WithMerchantCredential(cfg.MchID, "", privateKey),
		)
		if err != nil {
			logger.Error("failed to create wechat client", zap.Error(err))
			return svc
		}

		svc.client = client
		svc.privateKey = privateKey

		// Best-effort: register the platform certificate downloader so inbound
		// notification signatures can be verified (R020). This makes a live call
		// to WeChat Pay's certificate API; if it fails (e.g. dev/test
		// credentials with no network access, or SerialNo not configured),
		// notification verification fails CLOSED (VerifyAndParseNotification
		// returns an error) rather than silently accepting unverified callbacks.
		if cfg.SerialNo == "" {
			logger.Warn("wechat serial_no not configured; notification verification will fail closed")
		} else {
			mgr := downloader.MgrInstance()
			if err := mgr.RegisterDownloaderWithPrivateKey(ctx, privateKey, cfg.SerialNo, cfg.MchID, cfg.APIKey); err != nil {
				logger.Warn("failed to register wechat platform certificate downloader; "+
					"notification verification will fail closed until this succeeds",
					zap.Error(err))
			} else {
				verifier := verifiers.NewSHA256WithRSAVerifier(mgr.GetCertificateVisitor(cfg.MchID))
				handler, err := notify.NewRSANotifyHandler(cfg.APIKey, verifier)
				if err != nil {
					logger.Warn("failed to create wechat notify handler", zap.Error(err))
				} else {
					svc.notifyHandler = handler
				}
			}
		}
	}

	return svc
}

// CreatePayment creates a WeChat Pay payment and returns pay parameters.
func (s *WechatPayService) CreatePayment(ptx *paymentmodel.PaymentTransaction, orderNo string) (json.RawMessage, error) {
	if s.cfg.MchID == "" {
		return nil, fmt.Errorf("wechat pay not configured")
	}

	// If client is not initialized (invalid config), return stub
	if s.client == nil {
		return s.createStubPayment(ptx, orderNo)
	}

	ctx := context.Background()

	switch ptx.Method {
	case paymentmodel.MethodNative:
		return s.createNativePayment(ctx, ptx, orderNo)
	case paymentmodel.MethodJSAPI:
		return s.createJSAPIPayment(ctx, ptx, orderNo)
	default:
		return s.createNativePayment(ctx, ptx, orderNo)
	}
}

// createNativePayment creates a Native QR code payment using V3 API.
func (s *WechatPayService) createNativePayment(ctx context.Context, ptx *paymentmodel.PaymentTransaction, orderNo string) (json.RawMessage, error) {
	svc := native.NativeApiService{Client: s.client}

	totalAmount := int64(ptx.Amount)
	req := native.PrepayRequest{
		Mchid:       stringPtr(s.cfg.MchID),
		Appid:       stringPtr(s.cfg.AppID),
		Description: stringPtr(fmt.Sprintf("订单 %s", orderNo)),
		OutTradeNo:  stringPtr(ptx.PaymentNo),
		NotifyUrl:   stringPtr(ptx.NotifyURL),
		Amount: &native.Amount{
			Total: &totalAmount,
		},
	}

	// Set expiry to 30 minutes from now
	expiry := time.Now().Add(30 * time.Minute)
	req.TimeExpire = &expiry

	resp, _, err := svc.Prepay(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("wechat native prepay: %w", err)
	}

	s.logger.Info("wechat native payment created",
		zap.String("payment_no", ptx.PaymentNo),
		zap.String("order_no", orderNo),
	)

	codeURL := ""
	if resp.CodeUrl != nil {
		codeURL = *resp.CodeUrl
	}

	return json.Marshal(map[string]string{
		"code_url": codeURL,
	})
}

// createJSAPIPayment creates a JSAPI payment for mini program using V3 API.
func (s *WechatPayService) createJSAPIPayment(ctx context.Context, ptx *paymentmodel.PaymentTransaction, orderNo string) (json.RawMessage, error) {
	svc := jsapi.JsapiApiService{Client: s.client}

	totalAmount := int64(ptx.Amount)
	req := jsapi.PrepayRequest{
		Mchid:       stringPtr(s.cfg.MchID),
		Appid:       stringPtr(s.cfg.AppID),
		Description: stringPtr(fmt.Sprintf("订单 %s", orderNo)),
		OutTradeNo:  stringPtr(ptx.PaymentNo),
		NotifyUrl:   stringPtr(ptx.NotifyURL),
		Amount: &jsapi.Amount{
			Total: &totalAmount,
		},
	}

	// Set expiry to 30 minutes from now
	expiry := time.Now().Add(30 * time.Minute)
	req.TimeExpire = &expiry

	// Use PrepayWithRequestPayment to get the parameters needed for wx.requestPayment
	resp, _, err := svc.PrepayWithRequestPayment(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("wechat jsapi prepay: %w", err)
	}

	s.logger.Info("wechat JSAPI payment created",
		zap.String("payment_no", ptx.PaymentNo),
		zap.String("order_no", orderNo),
	)

	// Build response with parameters needed for mini program wx.requestPayment
	result := map[string]interface{}{}
	if resp.PrepayId != nil {
		result["prepay_id"] = *resp.PrepayId
	}
	if resp.PaySign != nil {
		result["pay_sign"] = *resp.PaySign
	}
	if resp.SignType != nil {
		result["sign_type"] = *resp.SignType
	}
	if resp.NonceStr != nil {
		result["nonce_str"] = *resp.NonceStr
	}
	if resp.TimeStamp != nil {
		result["timestamp"] = *resp.TimeStamp
	}
	if resp.Package != nil {
		result["package"] = *resp.Package
	}

	return json.Marshal(result)
}

// createStubPayment returns placeholder params for development/testing.
func (s *WechatPayService) createStubPayment(ptx *paymentmodel.PaymentTransaction, orderNo string) (json.RawMessage, error) {
	s.logger.Info("wechat payment created (stub)",
		zap.String("payment_no", ptx.PaymentNo),
		zap.String("method", ptx.Method),
	)

	switch ptx.Method {
	case paymentmodel.MethodNative:
		return json.Marshal(map[string]string{
			"code_url": fmt.Sprintf("weixin://wxpay/bizpayurl?pr=%s", ptx.PaymentNo),
		})
	case paymentmodel.MethodJSAPI:
		return json.Marshal(map[string]interface{}{
			"prepay_id": "wx_prepay_placeholder",
			"nonce_str": "nonce_placeholder",
			"timestamp": fmt.Sprintf("%d", ptx.CreatedAt.Unix()),
			"sign_type": "RSA",
			"pay_sign":  "sign_placeholder",
		})
	default:
		return json.Marshal(map[string]string{
			"code_url": fmt.Sprintf("weixin://wxpay/bizpayurl?pr=%s", ptx.PaymentNo),
		})
	}
}

// VerifyAndParseNotification verifies a WeChat Pay V3 callback signature using
// the platform certificate (fetched via the SDK's certificate downloader) and
// returns the decrypted transaction payload (R020). It fails CLOSED: any
// missing configuration, verification failure, or decryption error returns a
// non-nil error and a nil transaction, and callers MUST NOT update payment
// status in that case.
func (s *WechatPayService) VerifyAndParseNotification(request *http.Request) (*payments.Transaction, error) {
	if s.cfg.MchID == "" || s.client == nil {
		return nil, fmt.Errorf("wechat pay not configured")
	}
	if s.notifyHandler == nil {
		return nil, fmt.Errorf("wechat notify handler not initialized (platform certificate unavailable)")
	}

	transaction := new(payments.Transaction)
	if _, err := s.notifyHandler.ParseNotifyRequest(request.Context(), request, transaction); err != nil {
		return nil, fmt.Errorf("parse/verify notify request: %w", err)
	}
	return transaction, nil
}

// VerifyNotification is retained for backward compatibility with older call
// sites/tests; it only checks that verification infrastructure is present and
// that expected headers exist. Prefer VerifyAndParseNotification, which
// performs and requires a real signature check (R020).
func (s *WechatPayService) VerifyNotification(body []byte, headers map[string]string) bool {
	if s.cfg.MchID == "" || s.client == nil || s.notifyHandler == nil {
		return false
	}

	signature := headers["Wechatpay-Signature"]
	timestamp := headers["Wechatpay-Timestamp"]
	nonce := headers["Wechatpay-Nonce"]
	serial := headers["Wechatpay-Serial"]

	if signature == "" || timestamp == "" || nonce == "" || serial == "" {
		s.logger.Warn("wechat notification missing required headers")
		return false
	}
	if len(body) == 0 {
		s.logger.Warn("wechat notification body is empty")
		return false
	}

	return true
}

// QueryOrder queries the status of a WeChat Pay order using V3 API.
func (s *WechatPayService) QueryOrder(paymentNo string) (string, error) {
	if s.client == nil {
		return "", fmt.Errorf("wechat client not initialized")
	}

	svc := native.NativeApiService{Client: s.client}

	req := native.QueryOrderByOutTradeNoRequest{
		OutTradeNo: &paymentNo,
		Mchid:      &s.cfg.MchID,
	}

	resp, _, err := svc.QueryOrderByOutTradeNo(context.Background(), req)
	if err != nil {
		return "", fmt.Errorf("wechat query order: %w", err)
	}

	tradeState := "NOTPAY"
	if resp.TradeState != nil {
		tradeState = *resp.TradeState
	}

	s.logger.Info("wechat order queried",
		zap.String("payment_no", paymentNo),
		zap.String("trade_state", tradeState),
	)

	return tradeState, nil
}

// Refund executes a WeChat Pay partial/full refund.
// transactionID is the WeChat transaction_id from the original payment callback.
// totalAmountCents is the original order amount.
// Returns the WeChat refund id or an error.
func (s *WechatPayService) Refund(outTradeNo, transactionID, refundNo string, amountCents, totalAmountCents int64, reason string) (string, error) {
	if s.cfg.MchID == "" {
		return "", fmt.Errorf("wechat pay not configured")
	}
	if s.client == nil {
		return "", fmt.Errorf("wechat client not initialized")
	}
	if amountCents <= 0 {
		return "", fmt.Errorf("refund amount must be positive")
	}

	amount := int64(amountCents)
	total := int64(totalAmountCents)
	currency := "CNY"
	req := refunddomestic.CreateRequest{
		OutRefundNo: stringPtr(refundNo),
		Reason:      stringPtr(reason),
		Amount: &refunddomestic.AmountReq{
			Refund:   &amount,
			Total:    &total,
			Currency: &currency,
		},
	}
	if transactionID != "" {
		req.TransactionId = stringPtr(transactionID)
	} else {
		req.OutTradeNo = stringPtr(outTradeNo)
	}

	svc := refunddomestic.RefundsApiService{Client: s.client}
	resp, _, err := svc.Create(context.Background(), req)
	if err != nil {
		return "", fmt.Errorf("wechat refund: %w", err)
	}

	refundID := ""
	if resp.RefundId != nil {
		refundID = *resp.RefundId
	}
	status := ""
	if resp.Status != nil {
		status = string(*resp.Status)
	}
	if status != string(refunddomestic.STATUS_SUCCESS) && status != string(refunddomestic.STATUS_PROCESSING) {
		return "", fmt.Errorf("wechat refund not accepted, status: %s", status)
	}

	s.logger.Info("wechat refund executed",
		zap.String("out_trade_no", outTradeNo),
		zap.String("refund_no", refundNo),
		zap.Int64("amount_cents", amountCents),
		zap.String("status", status),
	)

	return refundID, nil
}
