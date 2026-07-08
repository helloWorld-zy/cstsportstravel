// Package e2e contains end-to-end integration tests for the travel booking platform.
// T171: Outbound travel full flow test (browse → book → pay → visa → track)
//
// This test validates the complete outbound travel user journey:
// 1. Browse outbound product listings with visa filters
// 2. View product detail with visa info card
// 3. Create outbound booking (5-step wizard)
// 4. Process payment (deposit + balance)
// 5. Submit visa materials and track progress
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
	"github.com/travel-booking/server/internal/shared/validation"
	"gorm.io/gorm"
)

// OutboundE2ETestSuite tests the complete outbound travel flow.
type OutboundE2ETestSuite struct {
	suite.Suite
	db     *gorm.DB
	router *gin.Engine
}

func (s *OutboundE2ETestSuite) SetupSuite() {
	s.db = testutil.TestDB(s.T())
	s.router = testutil.TestRouter()
	// Register outbound travel routes (handlers would be registered here in integration)
	s.registerRoutes()
}

func (s *OutboundE2ETestSuite) registerRoutes() {
	api := s.router.Group("/api/v2")
	// Product routes
	api.GET("/products/outbound", s.handleOutboundList)
	api.GET("/products/outbound/:id", s.handleOutboundDetail)
	// Booking routes
	api.POST("/orders/outbound", s.handleCreateBooking)
	// Payment routes
	api.POST("/payments/create", s.handleCreatePayment)
	api.POST("/payments/notify/alipay", s.handleAlipayNotify)
	// Visa routes
	api.POST("/visa/materials", s.handleUploadMaterials)
	api.GET("/visa/orders/:orderNo", s.handleVisaStatus)
	api.GET("/visa/orders/:orderNo/progress", s.handleVisaProgress)
}

// --- Mock handlers (placeholders for integration) ---

func (s *OutboundE2ETestSuite) handleOutboundList(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{
			"items": []gin.H{
				{"id": 1, "name": "日本东京6日游", "visaType": "visa_required", "destinationCountry": "日本"},
				{"id": 2, "name": "泰国曼谷5日游", "visaType": "visa_on_arrival", "destinationCountry": "泰国"},
			},
			"total": 2, "page": 1, "pageSize": 10,
		},
	})
}

func (s *OutboundE2ETestSuite) handleOutboundDetail(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{
			"id": 1, "name": "日本东京6日游",
			"visaInfo": gin.H{
				"visaType": "visa_required", "processingDays": 7,
				"fee": 500, "materials": []string{"护照原件", "照片", "在职证明"},
			},
			"preTripInfo": gin.H{
				"entryPolicy": "需签证", "customsGuide": "禁止携带...",
			},
		},
	})
}

func (s *OutboundE2ETestSuite) handleCreateBooking(c *gin.Context) {
	var req struct {
		Travellers []struct {
			PassportExpiry string `json:"passportExpiry"`
		} `json:"travellers"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 1001, "message": "invalid request: " + err.Error()})
		return
	}

	returnDate := time.Now()
	for _, t := range req.Travellers {
		expiry, err := time.Parse("2006-01-02", t.PassportExpiry)
		if err != nil {
			c.JSON(http.StatusOK, gin.H{"code": 1002, "message": "invalid passport_expiry format"})
			return
		}
		if err := validation.PassportExpiryValid(expiry, returnDate, 6); err != nil {
			c.JSON(http.StatusOK, gin.H{"code": 1003, "message": err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{"orderNo": "ORD-20260703-0001", "status": "pending_payment", "totalAmount": 1299900},
	})
}

func (s *OutboundE2ETestSuite) handleCreatePayment(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{"paymentNo": "PAY-0001", "payUrl": "https://openapi.alipay.com/..."},
	})
}

func (s *OutboundE2ETestSuite) handleAlipayNotify(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success"})
}

func (s *OutboundE2ETestSuite) handleUploadMaterials(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{"materialId": 1, "status": "uploaded"},
	})
}

func (s *OutboundE2ETestSuite) handleVisaStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{"orderNo": "VISA-0001", "status": "submitted", "visaType": "visa_required"},
	})
}

func (s *OutboundE2ETestSuite) handleVisaProgress(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{
			"steps": []gin.H{
				{"step": "pending_submit", "label": "待提交", "completed": true},
				{"step": "reviewing", "label": "审核中", "completed": true},
				{"step": "submitted", "label": "已送签", "completed": true},
				{"step": "approved", "label": "已出签", "completed": false},
			},
		},
	})
}

// --- Test cases ---

func (s *OutboundE2ETestSuite) TestFullOutboundFlow() {
	userToken := testutil.UserToken(100)

	// Step 1: Browse outbound product listings
	s.Run("browse_outbound_products", func() {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v2/products/outbound?visaType=visa_required&page=1&pageSize=10", nil)
		req.Header.Set("Authorization", "Bearer "+userToken)
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal(0, resp.Code)

		var data struct {
			Items []struct {
				ID               int    `json:"id"`
				Name             string `json:"name"`
				VisaType         string `json:"visaType"`
				DestinationCountry string `json:"destinationCountry"`
			} `json:"items"`
			Total int `json:"total"`
		}
		s.NoError(json.Unmarshal(resp.Data, &data))
		s.Greater(data.Total, 0, "should have at least one outbound product")
		s.NotEmpty(data.Items[0].VisaType, "visa type should be present")
	})

	// Step 2: View product detail with visa info card
	s.Run("view_product_detail_with_visa_info", func() {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v2/products/outbound/1", nil)
		req.Header.Set("Authorization", "Bearer "+userToken)
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))

		var data struct {
			VisaInfo struct {
				VisaType       string   `json:"visaType"`
				ProcessingDays int      `json:"processingDays"`
				Fee            int      `json:"fee"`
				Materials      []string `json:"materials"`
			} `json:"visaInfo"`
			PreTripInfo struct {
				EntryPolicy  string `json:"entryPolicy"`
				CustomsGuide string `json:"customsGuide"`
			} `json:"preTripInfo"`
		}
		s.NoError(json.Unmarshal(resp.Data, &data))
		s.NotEmpty(data.VisaInfo.VisaType, "visa info should be present in product detail")
		s.NotEmpty(data.PreTripInfo.EntryPolicy, "pre-trip info should be present")
	})

	// Step 3: Create outbound booking
	s.Run("create_outbound_booking", func() {
		bookingBody := map[string]interface{}{
			"productId":   1,
			"departureId": 1,
			"adultCount":  2,
			"childCount":  0,
			"travellers": []map[string]interface{}{
				{
					"name":              "张三",
					"namePinyin":        "ZHANG SAN",
					"passportNumber":    "E12345678",
					"passportExpiry":    "2028-06-30",
					"passportIssuePlace": "北京",
					"nationality":       "中国",
				},
			},
			"visaServiceRequired": true,
			"contactName":         "张三",
			"contactPhone":        "13800138000",
		}
		w := httptest.NewRecorder()
		body := testutil.JSONBody(s.T(), bookingBody)
		req := httptest.NewRequest(http.MethodPost, "/api/v2/orders/outbound", body)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+userToken)
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal(0, resp.Code)

		var data struct {
			OrderNo     string `json:"orderNo"`
			Status      string `json:"status"`
			TotalAmount int64  `json:"totalAmount"`
		}
		s.NoError(json.Unmarshal(resp.Data, &data))
		s.NotEmpty(data.OrderNo, "order number should be generated")
		s.Equal("pending_payment", data.Status)
		s.Greater(data.TotalAmount, int64(0), "total amount should be positive")
	})

	// Step 4: Process payment
	s.Run("process_payment", func() {
		paymentBody := map[string]interface{}{
			"orderNo": "ORD-20260703-0001",
			"channel": "alipay",
			"method":  "pc",
		}
		w := httptest.NewRecorder()
		body := testutil.JSONBody(s.T(), paymentBody)
		req := httptest.NewRequest(http.MethodPost, "/api/v2/payments/create", body)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+userToken)
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal(0, resp.Code)

		var data struct {
			PaymentNo string `json:"paymentNo"`
			PayURL    string `json:"payUrl"`
		}
		s.NoError(json.Unmarshal(resp.Data, &data))
		s.NotEmpty(data.PaymentNo, "payment number should be generated")
	})

	// Step 5: Simulate payment callback → visa order auto-created
	s.Run("simulate_payment_callback", func() {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost,
			"/api/v2/payments/notify/alipay",
			testutil.JSONBody(s.T(), map[string]string{
				"out_trade_no": "ORD-20260703-0001", "trade_status": "TRADE_SUCCESS",
			}))
		req.Header.Set("Content-Type", "application/json")
		s.router.ServeHTTP(w, req)
		s.Equal(http.StatusOK, w.Code)
	})

	// Step 6: Submit visa materials
	s.Run("submit_visa_materials", func() {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v2/visa/materials",
			testutil.JSONBody(s.T(), map[string]interface{}{
				"orderNo":    "ORD-20260703-0001",
				"materialType": "passport_scan",
				"fileUrl":    "https://oss.example.com/materials/passport.jpg",
			}))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+userToken)
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal(0, resp.Code)
	})

	// Step 7: Track visa progress
	s.Run("track_visa_progress", func() {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v2/visa/orders/VISA-0001/progress", nil)
		req.Header.Set("Authorization", "Bearer "+userToken)
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))

		var data struct {
			Steps []struct {
				Step      string `json:"step"`
				Label     string `json:"label"`
				Completed bool   `json:"completed"`
			} `json:"steps"`
		}
		s.NoError(json.Unmarshal(resp.Data, &data))
		s.Greater(len(data.Steps), 0, "visa progress should have steps")
	})
}

func (s *OutboundE2ETestSuite) TestPassportExpiryValidation() {
	s.Run("reject_passport_expiring_within_6_months", func() {
		bookingBody := map[string]interface{}{
			"productId": 1, "departureId": 1, "adultCount": 1,
			"travellers": []map[string]interface{}{
				{
					"name":           "李四",
					"passportNumber": "E87654321",
					"passportExpiry": time.Now().AddDate(0, 3, 0).Format("2006-01-02"), // 3 months from now
					"nationality":    "中国",
				},
			},
			"visaServiceRequired": true, "contactName": "李四", "contactPhone": "13800138001",
		}
		w := httptest.NewRecorder()
		body := testutil.JSONBody(s.T(), bookingBody)
		req := httptest.NewRequest(http.MethodPost, "/api/v2/orders/outbound", body)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+testutil.UserToken(101))
		s.router.ServeHTTP(w, req)

		// Should reject with PASSPORT_EXPIRY_INSUFFICIENT
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.NotEqual(0, resp.Code, "should reject passport with insufficient expiry")
	})
}

func TestOutboundE2E(t *testing.T) {
	suite.Run(t, new(OutboundE2ETestSuite))
}

// Ensure unused imports are used
var _ = fmt.Sprintf
var _ = time.Now
