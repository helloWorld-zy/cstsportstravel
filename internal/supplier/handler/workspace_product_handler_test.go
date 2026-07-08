package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/product/model"
	"github.com/travel-booking/server/internal/shared/middleware"
)

type mockWorkspaceProductRepo struct {
	listResult []model.Product
	listTotal  int64
	listErr    error
	getResult  *model.Product
	getErr     error
}

func (m *mockWorkspaceProductRepo) FindBySupplierID(ctx context.Context, tenantID, supplierID int64, status, keyword string, page, pageSize int) ([]model.Product, int64, error) {
	return m.listResult, m.listTotal, m.listErr
}

func (m *mockWorkspaceProductRepo) FindBySupplierIDAndID(ctx context.Context, tenantID, supplierID, id int64) (*model.Product, error) {
	return m.getResult, m.getErr
}

func newProductTestContext(tenantID, supplierID int64, method, path string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(method, path, nil)
	c.Set(middleware.ContextKeyTenantID, tenantID)
	c.Set(middleware.ContextKeySupplierID, supplierID)
	c.Set("trace_id", "test-trace")
	return c, w
}

func TestWorkspaceProductHandler_ListProducts(t *testing.T) {
	repo := &mockWorkspaceProductRepo{
		listResult: []model.Product{
			{ID: 1, ProductName: "Japan Tour", Status: model.ProductStatusApproved},
		},
		listTotal: 1,
	}
	handler := NewWorkspaceProductHandler(repo, zap.NewNop())

	c, w := newProductTestContext(1, 100, http.MethodGet, "/api/v1/supplier/products")
	handler.ListProducts(c)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Japan Tour")
}

func TestWorkspaceProductHandler_GetProduct_Owned(t *testing.T) {
	repo := &mockWorkspaceProductRepo{
		getResult: &model.Product{ID: 1, ProductName: "Japan Tour"},
	}
	handler := NewWorkspaceProductHandler(repo, zap.NewNop())

	c, w := newProductTestContext(1, 100, http.MethodGet, "/api/v1/supplier/products/1")
	c.Params = gin.Params{{Key: "id", Value: "1"}}
	handler.GetProduct(c)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Japan Tour")
}

func TestWorkspaceProductHandler_GetProduct_AccessDenied(t *testing.T) {
	repo := &mockWorkspaceProductRepo{
		getErr: errors.New("not found"),
	}
	handler := NewWorkspaceProductHandler(repo, zap.NewNop())

	c, w := newProductTestContext(1, 100, http.MethodGet, "/api/v1/supplier/products/2")
	c.Params = gin.Params{{Key: "id", Value: "2"}}
	handler.GetProduct(c)

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), "product not found or access denied")
}

func TestWorkspaceProductHandler_UpdateProduct_AccessDenied(t *testing.T) {
	repo := &mockWorkspaceProductRepo{
		getErr: errors.New("not found"),
	}
	handler := NewWorkspaceProductHandler(repo, zap.NewNop())

	c, w := newProductTestContext(1, 100, http.MethodPut, "/api/v1/supplier/products/2")
	c.Params = gin.Params{{Key: "id", Value: "2"}}
	c.Request.Header.Set("Content-Type", "application/json")
	handler.UpdateProduct(c)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestWorkspaceProductHandler_ToggleProductStatus_AccessDenied(t *testing.T) {
	repo := &mockWorkspaceProductRepo{
		getErr: errors.New("not found"),
	}
	handler := NewWorkspaceProductHandler(repo, zap.NewNop())

	c, w := newProductTestContext(1, 100, http.MethodPost, "/api/v1/supplier/products/2/toggle")
	c.Params = gin.Params{{Key: "id", Value: "2"}}
	handler.ToggleProductStatus(c)

	assert.Equal(t, http.StatusForbidden, w.Code)
}
