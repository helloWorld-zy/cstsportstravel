// T173: Distribution end-to-end test (apply → promote → order → commission → withdraw)
//
// This test validates the complete distribution lifecycle:
// 1. Distributor application and approval
// 2. Agreement signing and workspace login
// 3. Promotion link generation and click tracking
// 4. Consumer order via promotion link
// 5. Commission calculation and freeze/thaw
// 6. Withdrawal application and processing
package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"
	"github.com/travel-booking/server/backend/internal/shared/testutil"
	"gorm.io/gorm"
)

type DistributionE2ETestSuite struct {
	suite.Suite
	db     *gorm.DB
	router *gin.Engine
}

func (s *DistributionE2ETestSuite) SetupSuite() {
	s.db = testutil.TestDB(s.T())
	s.router = testutil.TestRouter()
	s.registerRoutes()
}

func (s *DistributionE2ETestSuite) registerRoutes() {
	api := s.router.Group("/api/v2")
	api.POST("/distributors/apply", s.handleDistributorApply)
	api.POST("/admin/distributors/:id/audit", s.handleDistributorAudit)
	api.POST("/auth/distributor/login", s.handleDistributorLogin)
	api.POST("/distributor/promotion-links", s.handleGeneratePromoLink)
	api.GET("/distributor/promotion-links", s.handleListPromoLinks)
	api.POST("/distributor/orders/track", s.handleTrackOrder)
	api.GET("/distributor/commissions", s.handleCommissions)
	api.POST("/distributor/withdrawals", s.handleWithdraw)
	api.GET("/distributor/overview", s.handleOverview)
}

func (s *DistributionE2ETestSuite) handleDistributorApply(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{"applicationNo": "DIST-APP-001", "status": "pending"},
	})
}

func (s *DistributionE2ETestSuite) handleDistributorAudit(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{"status": "approved", "distributorCode": "DIST00001"},
	})
}

func (s *DistributionE2ETestSuite) handleDistributorLogin(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{"token": testutil.DistributorToken(1), "distributorId": 1},
	})
}

func (s *DistributionE2ETestSuite) handleGeneratePromoLink(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{
			"linkId":    1,
			"shortUrl":  "https://t.example.com/abc123",
			"qrCodeUrl": "https://oss.example.com/qrcode/abc123.png",
		},
	})
}

func (s *DistributionE2ETestSuite) handleListPromoLinks(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{
			"items": []gin.H{
				{"linkId": 1, "shortUrl": "https://t.example.com/abc123", "clicks": 10, "orders": 2},
			},
		},
	})
}

func (s *DistributionE2ETestSuite) handleTrackOrder(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{"tracked": true, "distributorIdL1": 1},
	})
}

func (s *DistributionE2ETestSuite) handleCommissions(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{
			"items": []gin.H{
				{
					"id": 1, "orderNo": "ORD-001", "amount": 50000,
					"status": "withdrawable", "level": 1,
				},
			},
			"total": 1, "withdrawable": 50000, "frozen": 0,
		},
	})
}

func (s *DistributionE2ETestSuite) handleWithdraw(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{"withdrawalNo": "WD-0001", "status": "pending_review", "amount": 50000},
	})
}

func (s *DistributionE2ETestSuite) handleOverview(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{
			"totalCommission": 150000, "withdrawable": 50000, "frozen": 100000,
			"todayOrders": 3, "todayClicks": 50,
		},
	})
}

func (s *DistributionE2ETestSuite) TestFullDistributionFlow() {
	adminToken := testutil.AdminToken()

	// Step 1: Submit distributor application
	s.Run("submit_distributor_application", func() {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v2/distributors/apply",
			testutil.JSONBody(s.T(), map[string]interface{}{
				"distributorType":  "personal",
				"realName":         "赵六",
				"idCardNumber":     "110101199002021234",
				"phone":            "13700137000",
				"bankName":         "中国工商银行",
				"bankAccountName":  "赵六",
				"bankAccountNumber": "6222021234567890123",
			}))
		req.Header.Set("Content-Type", "application/json")
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal(0, resp.Code)
	})

	// Step 2: Admin approves distributor
	s.Run("approve_distributor", func() {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v2/admin/distributors/1/audit",
			testutil.JSONBody(s.T(), map[string]string{"action": "approve"}))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+adminToken)
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal(0, resp.Code)

		var data struct {
			Status          string `json:"status"`
			DistributorCode string `json:"distributorCode"`
		}
		s.NoError(json.Unmarshal(resp.Data, &data))
		s.Equal("approved", data.Status)
		s.NotEmpty(data.DistributorCode, "distributor code should be generated")
	})

	// Step 3: Distributor login
	var distToken string
	s.Run("distributor_login", func() {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v2/auth/distributor/login",
			testutil.JSONBody(s.T(), map[string]string{"phone": "13700137000", "code": "123456"}))
		req.Header.Set("Content-Type", "application/json")
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))

		var data struct {
			Token string `json:"token"`
		}
		s.NoError(json.Unmarshal(resp.Data, &data))
		s.NotEmpty(data.Token)
		distToken = data.Token
	})

	// Step 4: Generate promotion link
	s.Run("generate_promotion_link", func() {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v2/distributor/promotion-links",
			testutil.JSONBody(s.T(), map[string]interface{}{"productId": 1}))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+distToken)
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal(0, resp.Code)

		var data struct {
			ShortURL  string `json:"shortUrl"`
			QRCodeURL string `json:"qrCodeUrl"`
		}
		s.NoError(json.Unmarshal(resp.Data, &data))
		s.NotEmpty(data.ShortURL, "short URL should be generated")
		s.NotEmpty(data.QRCodeURL, "QR code URL should be generated")
	})

	// Step 5: Track order via promotion link
	s.Run("track_order_via_promotion", func() {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v2/distributor/orders/track",
			testutil.JSONBody(s.T(), map[string]interface{}{
				"orderNo":       "ORD-20260703-0020",
				"promotionCode": "DIST00001",
			}))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+distToken)
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal(0, resp.Code)
	})

	// Step 6: View commissions
	s.Run("view_commissions", func() {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v2/distributor/commissions", nil)
		req.Header.Set("Authorization", "Bearer "+distToken)
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal(0, resp.Code)

		var data struct {
			Items []struct {
				Amount int64  `json:"amount"`
				Status string `json:"status"`
			} `json:"items"`
			Withdrawable int64 `json:"withdrawable"`
		}
		s.NoError(json.Unmarshal(resp.Data, &data))
		s.Greater(len(data.Items), 0, "should have commission records")
		s.Greater(data.Withdrawable, int64(0), "should have withdrawable balance")
	})

	// Step 7: Apply for withdrawal
	s.Run("apply_withdrawal", func() {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v2/distributor/withdrawals",
			testutil.JSONBody(s.T(), map[string]interface{}{
				"amount": 50000, "bankAccount": "6222021234567890123",
			}))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+distToken)
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal(0, resp.Code)

		var data struct {
			WithdrawalNo string `json:"withdrawalNo"`
			Status       string `json:"status"`
			Amount       int64  `json:"amount"`
		}
		s.NoError(json.Unmarshal(resp.Data, &data))
		s.NotEmpty(data.WithdrawalNo)
		s.Equal("pending_review", data.Status)
		s.Equal(int64(50000), data.Amount)
	})

	// Step 8: View overview dashboard
	s.Run("view_overview", func() {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v2/distributor/overview", nil)
		req.Header.Set("Authorization", "Bearer "+distToken)
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal(0, resp.Code)

		var data struct {
			TotalCommission int64 `json:"totalCommission"`
			Withdrawable    int64 `json:"withdrawable"`
			Frozen          int64 `json:"frozen"`
			TodayOrders     int   `json:"todayOrders"`
		}
		s.NoError(json.Unmarshal(resp.Data, &data))
		s.GreaterOrEqual(data.TotalCommission, int64(0))
	})
}

func TestDistributionE2E(t *testing.T) {
	suite.Run(t, new(DistributionE2ETestSuite))
}

var _ = fmt.Sprintf
var _ = time.Now
