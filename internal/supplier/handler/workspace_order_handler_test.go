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

	"github.com/travel-booking/server/internal/order/model"
	"github.com/travel-booking/server/internal/shared/middleware"
)

type mockWorkspaceOrderRepo struct {
	listResult []model.MainOrder
	listTotal  int64
	listErr    error
	getResult  *model.MainOrder
	getErr     error
}

func (m *mockWorkspaceOrderRepo) FindBySupplierID(ctx context.Context, tenantID, supplierID int64, status, startDate, endDate string, page, pageSize int) ([]model.MainOrder, int64, error) {
	return m.listResult, m.listTotal, m.listErr
}

func (m *mockWorkspaceOrderRepo) FindBySupplierIDAndID(ctx context.Context, tenantID, supplierID, id int64) (*model.MainOrder, error) {
	return m.getResult, m.getErr
}

func newOrderTestContext(tenantID, supplierID int64, method, path string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(method, path, nil)
	c.Set(middleware.ContextKeyTenantID, tenantID)
	c.Set(middleware.ContextKeySupplierID, supplierID)
	c.Set("trace_id", "test-trace")
	return c, w
}

func TestWorkspaceOrderHandler_ListOrders(t *testing.T) {
	repo := &mockWorkspaceOrderRepo{
		listResult: []model.MainOrder{
			{ID: 1, OrderNo: "ORD-001", OrderStatus: model.OrderStatusPaidFull},
		},
		listTotal: 1,
	}
	handler := NewWorkspaceOrderHandler(repo, zap.NewNop())

	c, w := newOrderTestContext(1, 100, http.MethodGet, "/api/v1/supplier/orders")
	handler.ListOrders(c)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "ORD-001")
}

func TestWorkspaceOrderHandler_GetOrderDetail_Owned(t *testing.T) {
	repo := &mockWorkspaceOrderRepo{
		getResult: &model.MainOrder{ID: 1, OrderNo: "ORD-001"},
	}
	handler := NewWorkspaceOrderHandler(repo, zap.NewNop())

	c, w := newOrderTestContext(1, 100, http.MethodGet, "/api/v1/supplier/orders/1")
	c.Params = gin.Params{{Key: "id", Value: "1"}}
	handler.GetOrderDetail(c)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "ORD-001")
}

func TestWorkspaceOrderHandler_GetOrderDetail_AccessDenied(t *testing.T) {
	repo := &mockWorkspaceOrderRepo{
		getErr: errors.New("not found"),
	}
	handler := NewWorkspaceOrderHandler(repo, zap.NewNop())

	c, w := newOrderTestContext(1, 100, http.MethodGet, "/api/v1/supplier/orders/2")
	c.Params = gin.Params{{Key: "id", Value: "2"}}
	handler.GetOrderDetail(c)

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), "order not found or access denied")
}
