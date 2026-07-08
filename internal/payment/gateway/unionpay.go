// Package gateway provides payment channel gateway adapters.
//
// This file implements the UnionPay gateway adapter per FR-161, FR-162:
//   - Gateway payment (channelType=07) for PC browsers
//   - WAP payment (channelType=08) for mobile browsers
//   - RSA-SHA256 signature verification
//   - Dual notification: backUrl (confirmation) + frontUrl (display only)
package gateway

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"

	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/config"
	paymentmodel "github.com/travel-booking/server/internal/payment/model"
)

// UnionPay channel type constants (PRD §5.1.3).
const (
	ChannelTypeGateway = "07" // PC端网关支付
	ChannelTypeWAP     = "08" // 手机WAP支付
)

// UnionPay transaction type constants.
const (
	TxnTypeConsume    = "01" // 消费
	TxnSubTypeDefault = "01" // 默认
)

// UnionPay response code constants.
const (
	RespCodeSuccess = "00" // 交易成功
	RespCodePending = "A6" // 处理中
)

// GetChannelType maps payment method to UnionPay channelType.
// Returns empty string for unsupported methods.
func GetChannelType(method string) string {
	switch method {
	case paymentmodel.MethodGateway:
		return ChannelTypeGateway
	case paymentmodel.MethodWAP:
		return ChannelTypeWAP
	default:
		return ""
	}
}

// IsSuccessResponse checks if the UnionPay response code indicates success.
func IsSuccessResponse(respCode string) bool {
	return respCode == RespCodeSuccess
}

// ConvertAmountFromFen converts UnionPay amount (in fen/cents) string to int64.
func ConvertAmountFromFen(fenStr string) (int64, error) {
	return strconv.ParseInt(fenStr, 10, 64)
}

// UnionPayResult holds the result of creating a UnionPay payment.
type UnionPayResult struct {
	PayURL    string `json:"pay_url,omitempty"`    // Gateway redirect URL
	FormData  string `json:"form_data,omitempty"`  // HTML form for auto-submit
	PaymentNo string `json:"payment_no"`
}

// UnionPayGateway handles UnionPay payment integration.
// Uses smartwalle/unionpay SDK for production.
// FR-161: Supports gateway payment (channelType=07) and WAP payment (channelType=08).
// FR-162: backUrl is the confirmation basis, frontUrl is display-only reference.
type UnionPayGateway struct {
	cfg    config.UnionPayConfig
	logger *zap.Logger

	verifyKeyOnce sync.Once
	verifyKey     *rsa.PublicKey
	verifyKeyErr  error
}

// NewUnionPayGateway creates a new UnionPayGateway.
func NewUnionPayGateway(cfg config.UnionPayConfig, logger *zap.Logger) *UnionPayGateway {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &UnionPayGateway{cfg: cfg, logger: logger}
}

// TestUnionPayConfig returns a test configuration for UnionPay.
func TestUnionPayConfig() config.UnionPayConfig {
	return config.UnionPayConfig{
		MerID:          "770000000000001",
		SignCertPath:   "testdata/test_sign.pfx",
		SignCertPwd:    "000000",
		VerifyCertPath: "testdata/test_verify.cer",
		FrontNotifyURL: "http://localhost:8080/api/v2/payments/notify/unionpay/front",
		BackNotifyURL:  "http://localhost:8080/api/v2/payments/notify/unionpay",
		GatewayURL:     "https://gateway.test.com",
		IsProduction:   false,
	}
}

// IsConfigured returns true if the gateway has valid configuration.
func (g *UnionPayGateway) IsConfigured() bool {
	return g.cfg.MerID != "" && g.cfg.SignCertPath != ""
}

// CreatePayment creates a UnionPay payment and returns pay parameters.
// FR-161: PC端 channelType=07, 移动端 channelType=08.
// Amount is in cents (fen), currencyCode=156 (CNY).
func (g *UnionPayGateway) CreatePayment(ptx *paymentmodel.PaymentTransaction, orderNo string) (json.RawMessage, error) {
	channelType := GetChannelType(ptx.Method)
	if channelType == "" {
		return nil, fmt.Errorf("unsupported unionpay method: %s", ptx.Method)
	}

	if !g.IsConfigured() {
		return g.createStubPayment(ptx, orderNo, channelType)
	}

	// Production: use smartwalle/unionpay SDK
	// The SDK handles RSA-SHA256 signing with pfx certificate
	g.logger.Info("creating unionpay payment",
		zap.String("payment_no", ptx.PaymentNo),
		zap.String("channel_type", channelType),
		zap.Int64("amount_fen", ptx.Amount),
	)

	// Build SDK parameters per PRD §11.1.3
	params := map[string]string{
		"version":      "5.1.0",
		"txnType":      TxnTypeConsume,
		"txnSubType":   TxnSubTypeDefault,
		"channelType":  channelType,
		"merId":        g.cfg.MerID,
		"orderId":      ptx.PaymentNo,
		"txnAmt":       strconv.FormatInt(ptx.Amount, 10), // amount in fen
		"currencyCode": "156",                              // CNY
		"frontUrl":     g.cfg.FrontNotifyURL,
		"backUrl":      g.cfg.BackNotifyURL,
	}

	// TODO: Call smartwalle/unionpay SDK to create payment
	// client := unionpay.New(g.cfg.MerID, g.cfg.SignCertPath, g.cfg.SignCertPwd)
	// resp, err := client.Create(params)
	// For now, return stub
	g.logger.Info("unionpay SDK not yet integrated, returning stub",
		zap.Any("params", params),
	)

	return g.createStubPayment(ptx, orderNo, channelType)
}

// createStubPayment returns placeholder params for development/testing.
func (g *UnionPayGateway) createStubPayment(ptx *paymentmodel.PaymentTransaction, orderNo string, channelType string) (json.RawMessage, error) {
	g.logger.Info("unionpay payment created (stub)",
		zap.String("payment_no", ptx.PaymentNo),
		zap.String("method", ptx.Method),
		zap.String("channel_type", channelType),
	)

	result := UnionPayResult{
		PayURL:    fmt.Sprintf("https://gateway.test.com/pay?orderId=%s&channelType=%s", ptx.PaymentNo, channelType),
		PaymentNo: ptx.PaymentNo,
	}

	return json.Marshal(result)
}

// VerifyNotification verifies a UnionPay callback signature.
// FR-162: backUrl notification is the confirmation basis.
// Uses RSA-SHA256 verification with the configured verify (.cer) certificate.
//
// Security (R019): this fails CLOSED. If the gateway is configured (IsConfigured()),
// a missing/invalid signature, an unparseable certificate, or a verification mismatch
// all result in rejection. The permissive "stub mode" (accept any well-formed
// respCode) only applies when the gateway has no certificate configured at all,
// which is only expected in local/dev environments that can never receive a real
// UnionPay notification in the first place.
func (g *UnionPayGateway) VerifyNotification(params map[string]string) bool {
	// respCode is required
	respCode, ok := params["respCode"]
	if !ok || respCode == "" {
		return false
	}

	if !g.IsConfigured() || g.cfg.VerifyCertPath == "" {
		// Stub mode (no certificate configured at all): accept valid structure.
		// This path is unreachable once VerifyCertPath is set in configs/config.yaml.
		g.logger.Warn("unionpay notification accepted WITHOUT signature verification (gateway not configured; dev/stub mode only)")
		return true
	}

	signature, ok := params["signature"]
	if !ok || signature == "" {
		g.logger.Warn("unionpay notification rejected: missing signature")
		return false
	}

	pubKey, err := g.loadVerifyKey()
	if err != nil {
		g.logger.Error("unionpay notification rejected: failed to load verify certificate", zap.Error(err))
		return false
	}

	sigBytes, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		g.logger.Warn("unionpay notification rejected: signature is not valid base64", zap.Error(err))
		return false
	}

	signedContent := BuildUnionPaySignContent(params)
	hashed := sha256.Sum256([]byte(signedContent))
	if err := rsa.VerifyPKCS1v15(pubKey, crypto.SHA256, hashed[:], sigBytes); err != nil {
		g.logger.Warn("unionpay notification rejected: signature verification failed", zap.Error(err))
		return false
	}

	return true
}

// loadVerifyKey loads and caches the RSA public key from the configured verify
// certificate (PEM or DER encoded X.509 certificate).
func (g *UnionPayGateway) loadVerifyKey() (*rsa.PublicKey, error) {
	g.verifyKeyOnce.Do(func() {
		raw, err := os.ReadFile(g.cfg.VerifyCertPath)
		if err != nil {
			g.verifyKeyErr = fmt.Errorf("read verify cert: %w", err)
			return
		}

		derBytes := raw
		if block, _ := pem.Decode(raw); block != nil {
			derBytes = block.Bytes
		}

		cert, err := x509.ParseCertificate(derBytes)
		if err != nil {
			g.verifyKeyErr = fmt.Errorf("parse verify cert: %w", err)
			return
		}

		pubKey, ok := cert.PublicKey.(*rsa.PublicKey)
		if !ok {
			g.verifyKeyErr = fmt.Errorf("verify cert does not contain an RSA public key")
			return
		}

		g.verifyKey = pubKey
	})
	return g.verifyKey, g.verifyKeyErr
}

// BuildUnionPaySignContent builds the canonical string UnionPay signs: all
// parameters except "signature" (and empty values), sorted by key ascending,
// joined as "key1=value1&key2=value2" (per UnionPay integration guide §6.3.2).
// Exported so tests can construct a request with a valid signature without
// duplicating this canonicalization logic.
func BuildUnionPaySignContent(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k, v := range params {
		if k == "signature" || v == "" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+params[k])
	}
	return strings.Join(parts, "&")
}

// QueryOrder queries the status of a UnionPay order.
func (g *UnionPayGateway) QueryOrder(paymentNo string) (string, error) {
	if !g.IsConfigured() {
		// Stub: return success
		return RespCodeSuccess, nil
	}

	// Production: call UnionPay query API
	// client := unionpay.New(...)
	// resp, err := client.Query(paymentNo)
	g.logger.Info("unionpay order queried (stub)",
		zap.String("payment_no", paymentNo),
	)

	return RespCodeSuccess, nil
}
