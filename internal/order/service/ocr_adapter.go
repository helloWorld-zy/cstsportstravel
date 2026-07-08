// Package service provides business logic for the Order domain.
package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/travel-booking/server/internal/order/model"
)

// OCRAdapter defines the interface for passport OCR recognition.
// Implementations should support passport photo scanning and field extraction.
type OCRAdapter interface {
	// RecognizePassport performs OCR on a passport image and returns extracted fields.
	RecognizePassport(ctx context.Context, imageReader io.Reader) (*model.OCRResult, error)
}

// BaiduOCRConfig holds configuration for Baidu OCR API.
type BaiduOCRConfig struct {
	APIKey    string
	SecretKey string
	Endpoint  string
}

// BaiduOCRAdapter implements OCRAdapter using Baidu's passport OCR API.
type BaiduOCRAdapter struct {
	config    BaiduOCRConfig
	accessToken string
	tokenExpiry time.Time
}

// NewBaiduOCRAdapter creates a new BaiduOCRAdapter.
func NewBaiduOCRAdapter(config BaiduOCRConfig) *BaiduOCRAdapter {
	if config.Endpoint == "" {
		config.Endpoint = "https://aip.baidubce.com"
	}
	return &BaiduOCRAdapter{
		config: config,
	}
}

// RecognizePassport performs OCR on a passport image using Baidu's API.
func (a *BaiduOCRAdapter) RecognizePassport(ctx context.Context, imageReader io.Reader) (*model.OCRResult, error) {
	// Read image data
	imageData, err := io.ReadAll(imageReader)
	if err != nil {
		return &model.OCRResult{
			Success:      false,
			ErrorMessage: fmt.Errorf("read image: %w", err).Error(),
		}, nil
	}

	// Ensure we have a valid access token
	if err := a.ensureToken(ctx); err != nil {
		return &model.OCRResult{
			Success:      false,
			ErrorMessage: fmt.Errorf("get access token: %w", err).Error(),
		}, nil
	}

	// Call Baidu passport OCR API
	result, err := a.callPassportOCR(ctx, imageData)
	if err != nil {
		return &model.OCRResult{
			Success:      false,
			ErrorMessage: err.Error(),
		}, nil
	}

	return result, nil
}

// ensureToken refreshes the access token if expired.
// R084: this previously always returned an error regardless of configuration.
// It now performs the real Baidu OAuth 2.0 client-credentials token request.
func (a *BaiduOCRAdapter) ensureToken(ctx context.Context) error {
	if a.accessToken != "" && time.Now().Before(a.tokenExpiry) {
		return nil
	}

	if a.config.APIKey == "" || a.config.SecretKey == "" {
		return fmt.Errorf("baidu OCR access token not configured - set BAIDU_OCR_API_KEY and BAIDU_OCR_SECRET_KEY")
	}

	tokenURL := fmt.Sprintf("%s/oauth/2.0/token?grant_type=client_credentials&client_id=%s&client_secret=%s",
		a.config.Endpoint, url.QueryEscape(a.config.APIKey), url.QueryEscape(a.config.SecretKey))

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, nil)
	if err != nil {
		return fmt.Errorf("build token request: %w", err)
	}

	httpClient := &http.Client{Timeout: 10 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request access token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read token response: %w", err)
	}

	var tokenResp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
		Error       string `json:"error"`
		ErrorDesc   string `json:"error_description"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return fmt.Errorf("parse token response: %w", err)
	}
	if tokenResp.AccessToken == "" {
		return fmt.Errorf("baidu OAuth error: %s - %s", tokenResp.Error, tokenResp.ErrorDesc)
	}

	a.accessToken = tokenResp.AccessToken
	// Refresh 5 minutes before actual expiry to avoid edge-of-window failures.
	a.tokenExpiry = time.Now().Add(time.Duration(tokenResp.ExpiresIn)*time.Second - 5*time.Minute)
	return nil
}

// callPassportOCR calls the Baidu passport OCR API.
// R084: this previously always returned a hardcoded failure. It now performs
// the real HTTP request and parses the documented response fields.
func (a *BaiduOCRAdapter) callPassportOCR(ctx context.Context, imageData []byte) (*model.OCRResult, error) {
	ocrURL := fmt.Sprintf("%s/rest/2.0/ocr/v1/passport?access_token=%s", a.config.Endpoint, url.QueryEscape(a.accessToken))

	form := url.Values{}
	form.Set("image", base64.StdEncoding.EncodeToString(imageData))

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ocrURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("build OCR request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	httpClient := &http.Client{Timeout: 15 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call passport OCR: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read OCR response: %w", err)
	}

	var ocrResp struct {
		ErrorCode int    `json:"error_code"`
		ErrorMsg  string `json:"error_msg"`
		WordsResult struct {
			Name           struct{ Word string `json:"word"` } `json:"Name"`
			Number         struct{ Word string `json:"word"` } `json:"Number"`
			Sex            struct{ Word string `json:"word"` } `json:"Sex"`
			BirthDate      struct{ Word string `json:"word"` } `json:"BirthDate"`
			ExpiryDate     struct{ Word string `json:"word"` } `json:"ExpiryDate"`
			IssuingCountry struct{ Word string `json:"word"` } `json:"IssuingCountry"`
			Country        struct{ Word string `json:"word"` } `json:"Country"`
		} `json:"words_result"`
	}
	if err := json.Unmarshal(body, &ocrResp); err != nil {
		return nil, fmt.Errorf("parse OCR response: %w", err)
	}
	if ocrResp.ErrorCode != 0 {
		return &model.OCRResult{
			Success:      false,
			ErrorMessage: fmt.Sprintf("baidu OCR error %d: %s", ocrResp.ErrorCode, ocrResp.ErrorMsg),
		}, nil
	}

	return &model.OCRResult{
		Success:        true,
		Name:           ocrResp.WordsResult.Name.Word,
		PassportNumber: ocrResp.WordsResult.Number.Word,
		ExpiryDate:     normalizeOCRDate(ocrResp.WordsResult.ExpiryDate.Word),
		BirthDate:      normalizeOCRDate(ocrResp.WordsResult.BirthDate.Word),
		Nationality:    ocrResp.WordsResult.Country.Word,
		IssuePlace:     ocrResp.WordsResult.IssuingCountry.Word,
		Gender:         ocrResp.WordsResult.Sex.Word,
	}, nil
}

// normalizeOCRDate best-effort converts common passport MRZ date formats
// (e.g. "2028.06.30" or "20280630") to YYYY-MM-DD; returns the input unchanged
// if it doesn't match a known pattern.
func normalizeOCRDate(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	raw = strings.ReplaceAll(raw, ".", "-")
	raw = strings.ReplaceAll(raw, "/", "-")
	if len(raw) == 8 && !strings.Contains(raw, "-") {
		return raw[0:4] + "-" + raw[4:6] + "-" + raw[6:8]
	}
	return raw
}

// MockOCRAdapter is a mock implementation for testing.
type MockOCRAdapter struct {
	Result *model.OCRResult
	Error  error
}

// NewMockOCRAdapter creates a new MockOCRAdapter with predefined results.
func NewMockOCRAdapter(result *model.OCRResult, err error) *MockOCRAdapter {
	return &MockOCRAdapter{Result: result, Error: err}
}

// RecognizePassport returns the mock result.
func (m *MockOCRAdapter) RecognizePassport(ctx context.Context, imageReader io.Reader) (*model.OCRResult, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	return m.Result, nil
}
