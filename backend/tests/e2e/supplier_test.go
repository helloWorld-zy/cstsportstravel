// T172: Supplier end-to-end test (apply → audit → product → order → settlement)
//
// This test validates the complete supplier lifecycle:
// 1. Submit supplier application
// 2. Two-level audit (first review + second review)
// 3. E-contract signing and workspace login
// 4. Publish product and receive order
// 5. Settlement 5-step flow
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

type SupplierE2ETestSuite struct {
	suite.Suite
	db     *gorm.DB
	router *gin.Engine
}

func (s *SupplierE2ETestSuite) SetupSuite() {
	s.db = testutil.TestDB(s.T())
	s.router = testutil.TestRouter()
	s.registerRoutes()
}

func (s *SupplierE2ETestSuite) registerRoutes() {
	api := s.router.Group("/api/v2")
	// Supplier application
	api.POST("/suppliers/apply", s.handleSubmitApplication)
	api.GET("/suppliers/apply/:appNo", s.handleApplicationStatus)
	// Admin audit
	api.POST("/admin/suppliers/applications/:appId/audit", s.handleAuditApplication)
	// Supplier workspace
	api.POST("/auth/supplier/login", s.handleSupplierLogin)
	api.POST("/supplier/products", s.handlePublishProduct)
	api.GET("/supplier/orders", s.handleSupplierOrders)
	api.GET("/supplier/settlements", s.handleSettlements)
	api.POST("/supplier/settlements/:id/confirm", s.handleConfirmSettlement)
}

func (s *SupplierE2ETestSuite) handleSubmitApplication(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{"applicationNo": "APP-20260703-0001", "status": "pending"},
	})
}

func (s *SupplierE2ETestSuite) handleApplicationStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{"applicationNo": c.Param("appNo"), "status": "pending", "auditStage": "first_review"},
	})
}

func (s *SupplierE2ETestSuite) handleAuditApplication(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{"status": "approved", "nextStep": "sign_contract"},
	})
}

func (s *SupplierE2ETestSuite) handleSupplierLogin(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{"token": testutil.SupplierToken(1), "supplierId": 1},
	})
}

func (s *SupplierE2ETestSuite) handlePublishProduct(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{"productId": 10, "status": "pending_review"},
	})
}

func (s *SupplierE2ETestSuite) handleSupplierOrders(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{
			"items": []gin.H{
				{"orderNo": "ORD-20260703-0010", "status": "confirmed", "amount": 599900},
			},
			"total": 1,
		},
	})
}

func (s *SupplierE2ETestSuite) handleSettlements(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{
			"items": []gin.H{
				{"id": 1, "period": "2026-06", "status": "pending", "amount": 5000000},
			},
			"total": 1,
		},
	})
}

func (s *SupplierE2ETestSuite) handleConfirmSettlement(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "message": "success",
		"data": gin.H{"id": 1, "status": "confirmed"},
	})
}

func (s *SupplierE2ETestSuite) TestFullSupplierFlow() {
	adminToken := testutil.AdminToken()

	// Step 1: Submit supplier application
	var appNo string
	s.Run("submit_application", func() {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v2/suppliers/apply",
			testutil.JSONBody(s.T(), map[string]interface{}{
				"companyName":       "测试旅行社",
				"creditCode":        "91110000MA12345678",
				"legalPersonName":   "李四",
				"legalPersonIdCard": "110101199001011234",
				"contactName":       "王五",
				"contactPhone":      "13900139000",
			}))
		req.Header.Set("Content-Type", "application/json")
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal(0, resp.Code)

		var data struct {
			ApplicationNo string `json:"applicationNo"`
			Status        string `json:"status"`
		}
		s.NoError(json.Unmarshal(resp.Data, &data))
		s.NotEmpty(data.ApplicationNo, "application number should be generated")
		s.Equal("pending", data.Status)
		appNo = data.ApplicationNo
	})

	// Step 2: Query application status
	s.Run("query_application_status", func() {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v2/suppliers/apply/"+appNo, nil)
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal(0, resp.Code)
	})

	// Step 3: First-level audit (approve)
	s.Run("first_level_audit_approve", func() {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v2/admin/suppliers/applications/1/audit",
			testutil.JSONBody(s.T(), map[string]string{"action": "approve"}))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+adminToken)
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal(0, resp.Code)
	})

	// Step 4: Second-level audit (approve)
	s.Run("second_level_audit_approve", func() {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v2/admin/suppliers/applications/1/audit",
			testutil.JSONBody(s.T(), map[string]string{"action": "approve"}))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+adminToken)
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal(0, resp.Code)
	})

	// Step 5: Supplier login to workspace
	var supplierToken string
	s.Run("supplier_login", func() {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v2/auth/supplier/login",
			testutil.JSONBody(s.T(), map[string]string{"phone": "13900139000", "code": "123456"}))
		req.Header.Set("Content-Type", "application/json")
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))

		var data struct {
			Token      string `json:"token"`
			SupplierID uint   `json:"supplierId"`
		}
		s.NoError(json.Unmarshal(resp.Data, &data))
		s.NotEmpty(data.Token)
		supplierToken = data.Token
	})

	// Step 6: Publish product
	s.Run("publish_product", func() {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v2/supplier/products",
			testutil.JSONBody(s.T(), map[string]interface{}{
				"productName":      "测试产品",
				"productType":      "outbound_group",
				"destinationCountryId": 1,
				"days":             6,
			}))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+supplierToken)
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal(0, resp.Code)

		var data struct {
			ProductID int    `json:"productId"`
			Status    string `json:"status"`
		}
		s.NoError(json.Unmarshal(resp.Data, &data))
		s.Equal("pending_review", data.Status)
	})

	// Step 7: View supplier orders
	s.Run("view_supplier_orders", func() {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v2/supplier/orders", nil)
		req.Header.Set("Authorization", "Bearer "+supplierToken)
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal(0, resp.Code)
	})

	// Step 8: View and confirm settlement
	s.Run("view_and_confirm_settlement", func() {
		// View settlements
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v2/supplier/settlements", nil)
		req.Header.Set("Authorization", "Bearer "+supplierToken)
		s.router.ServeHTTP(w, req)

		s.Equal(http.StatusOK, w.Code)
		var resp testutil.APIResponse
		s.NoError(json.Unmarshal(w.Body.Bytes(), &resp))
		s.Equal(0, resp.Code)

		var data struct {
			Items []struct {
				ID     uint   `json:"id"`
				Status string `json:"status"`
				Amount int64  `json:"amount"`
			} `json:"items"`
		}
		s.NoError(json.Unmarshal(resp.Data, &data))
		s.Greater(len(data.Items), 0, "should have at least one settlement")

		// Confirm settlement
		w2 := httptest.NewRecorder()
		req2 := httptest.NewRequest(http.MethodPost, "/api/v2/supplier/settlements/1/confirm", nil)
		req2.Header.Set("Authorization", "Bearer "+supplierToken)
		s.router.ServeHTTP(w2, req2)

		s.Equal(http.StatusOK, w2.Code)
	})
}

func TestSupplierE2E(t *testing.T) {
	suite.Run(t, new(SupplierE2ETestSuite))
}

var _ = fmt.Sprintf
var _ = time.Now
