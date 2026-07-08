package handler

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/travel-booking/server/internal/common/config"
	ordermodel "github.com/travel-booking/server/internal/order/model"
	"github.com/travel-booking/server/internal/payment/gateway"
)

// --- T110: UnionPay Callback Handler Tests ---

// newSignedTestGateway generates a real RSA key pair and a self-signed
// verification certificate, writes the certificate to a temp file, and
// returns a configured *gateway.UnionPayGateway plus a signer function that
// produces a valid RSA-SHA256 signature for a given parameter set (R019: the
// gateway now performs real signature verification, so tests must present a
// genuinely valid signature instead of relying on the old always-true stub).
func newSignedTestGateway(t *testing.T) (*gateway.UnionPayGateway, func(params map[string]string) string) {
	t.Helper()

	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "unionpay-test-verify"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
	}
	derBytes, err := x509.CreateCertificate(rand.Reader, template, template, &priv.PublicKey, priv)
	require.NoError(t, err)

	certPath := filepath.Join(t.TempDir(), "unionpay_verify_test.cer")
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: derBytes})
	require.NoError(t, os.WriteFile(certPath, pemBytes, 0o600))

	cfg := config.UnionPayConfig{
		MerID:          "770000000000001",
		SignCertPath:   "unused-in-tests.pfx",
		VerifyCertPath: certPath,
		FrontNotifyURL: "http://localhost:8080/api/v2/payments/notify/unionpay/front",
		BackNotifyURL:  "http://localhost:8080/api/v2/payments/notify/unionpay",
	}
	gw := gateway.NewUnionPayGateway(cfg, nil)

	sign := func(params map[string]string) string {
		content := gateway.BuildUnionPaySignContent(params)
		hashed := sha256.Sum256([]byte(content))
		sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, hashed[:])
		require.NoError(t, err)
		return base64.StdEncoding.EncodeToString(sig)
	}

	return gw, sign
}

// buildSignedBody adds a valid signature to params and returns the
// form-urlencoded request body.
func buildSignedBody(sign func(map[string]string) string, params map[string]string) string {
	params["signature"] = sign(params)
	form := url.Values{}
	for k, v := range params {
		form.Set(k, v)
	}
	return form.Encode()
}

func setupTestRouter(handler *UnionPayNotifyHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/v2/payments/notify/unionpay", handler.HandleBackNotification)
	r.POST("/api/v2/payments/notify/unionpay/front", handler.HandleFrontNotification)
	return r
}

func TestHandleBackNotification_Success(t *testing.T) {
	gw, sign := newSignedTestGateway(t)
	handler := NewUnionPayNotifyHandler(gw, &mockPaymentUpdater{}, nil)
	router := setupTestRouter(handler)

	body := buildSignedBody(sign, map[string]string{
		"orderId":  "PAY-20260701-0001",
		"txnAmt":   "50000",
		"respCode": "00",
		"txnTime":  "20260701120000",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v2/payments/notify/unionpay", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestHandleBackNotification_MissingOrderId(t *testing.T) {
	gw, sign := newSignedTestGateway(t)
	handler := NewUnionPayNotifyHandler(gw, &mockPaymentUpdater{}, nil)
	router := setupTestRouter(handler)

	body := buildSignedBody(sign, map[string]string{
		"txnAmt":   "50000",
		"respCode": "00",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v2/payments/notify/unionpay", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandleBackNotification_VerifyFailure(t *testing.T) {
	// Create a gateway with empty config (not configured) to test stub mode
	// In stub mode, missing respCode causes verification to fail
	gw := gateway.NewUnionPayGateway(config.UnionPayConfig{}, nil)
	handler := NewUnionPayNotifyHandler(gw, &mockPaymentUpdater{}, nil)
	router := setupTestRouter(handler)

	// Missing respCode will cause VerifyNotification to return false
	body := "orderId=PAY-20260701-0001&txnAmt=50000"
	req := httptest.NewRequest(http.MethodPost, "/api/v2/payments/notify/unionpay", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestHandleBackNotification_InvalidSignatureRejected(t *testing.T) {
	// R019: a well-formed but incorrectly-signed notification against a
	// configured gateway MUST be rejected (fail closed), unlike the old stub
	// which accepted anything with a non-empty respCode.
	gw, _ := newSignedTestGateway(t)
	handler := NewUnionPayNotifyHandler(gw, &mockPaymentUpdater{}, nil)
	router := setupTestRouter(handler)

	body := "orderId=PAY-20260701-0001&txnAmt=50000&respCode=00&signature=bm90LWEtcmVhbC1zaWduYXR1cmU="
	req := httptest.NewRequest(http.MethodPost, "/api/v2/payments/notify/unionpay", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestHandleBackNotification_Idempotency(t *testing.T) {
	gw, sign := newSignedTestGateway(t)
	updater := &mockPaymentUpdater{}
	handler := NewUnionPayNotifyHandler(gw, updater, nil)
	router := setupTestRouter(handler)

	body := buildSignedBody(sign, map[string]string{
		"orderId":  "PAY-20260701-0001",
		"txnAmt":   "50000",
		"respCode": "00",
	})

	// First call
	req1 := httptest.NewRequest(http.MethodPost, "/api/v2/payments/notify/unionpay", strings.NewReader(body))
	req1.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)
	assert.Equal(t, http.StatusOK, w1.Code)

	// Second call (idempotent - should not re-process)
	req2 := httptest.NewRequest(http.MethodPost, "/api/v2/payments/notify/unionpay", strings.NewReader(body))
	req2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusOK, w2.Code)

	// Updater should only be called once
	assert.Equal(t, 1, updater.updateCount)
}

func TestHandleBackNotification_FailedTransaction(t *testing.T) {
	gw, sign := newSignedTestGateway(t)
	handler := NewUnionPayNotifyHandler(gw, &mockPaymentUpdater{}, nil)
	router := setupTestRouter(handler)

	body := buildSignedBody(sign, map[string]string{
		"orderId":  "PAY-20260701-0002",
		"txnAmt":   "50000",
		"respCode": "05",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v2/payments/notify/unionpay", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Should still return 200 to UnionPay even for failed transactions
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestHandleFrontNotification_DisplayOnly(t *testing.T) {
	gw, _ := newSignedTestGateway(t)
	updater := &mockPaymentUpdater{}
	handler := NewUnionPayNotifyHandler(gw, updater, nil)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/api/v2/payments/notify/unionpay/front", handler.HandleFrontNotification)

	req := httptest.NewRequest(http.MethodGet, "/api/v2/payments/notify/unionpay/front?orderId=PAY-20260701-0001&respCode=00", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// FR-162: frontUrl is display-only, should NOT update payment status
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 0, updater.updateCount)
}

// --- Mock helpers ---

type mockPaymentUpdater struct {
	verifyFail  bool
	updateCount int
}

func (m *mockPaymentUpdater) HandleCallbackByPaymentNo(ctx context.Context, tenantID int64, paymentNo string, channelTradeNo string, success bool, notifiedAmountCents int64) (*ordermodel.MainOrder, error) {
	m.updateCount++
	return &ordermodel.MainOrder{ID: 1}, nil
}

