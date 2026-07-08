package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/cruise/model"
	ordermodel "github.com/travel-booking/server/internal/order/model"
)

// mockOrderQuerier returns a fixed list of orders for a product.
type mockOrderQuerier struct {
	orders []ordermodel.MainOrder
	err    error
}

func (m *mockOrderQuerier) FindByProductID(ctx context.Context, tenantID, productID int64) ([]ordermodel.MainOrder, error) {
	return m.orders, m.err
}

// mockRefundSubmitter records refund submissions.
type mockRefundSubmitter struct {
	requests []SubmitRefundRequest
	err      error
}

func (m *mockRefundSubmitter) SubmitRefund(tenantID int64, req SubmitRefundRequest) (*CruiseRefundRequest, error) {
	m.requests = append(m.requests, req)
	return &CruiseRefundRequest{}, m.err
}

func TestProcessCancellationImpact_RefundsAndNotifiesPaidOrders(t *testing.T) {
	orders := []ordermodel.MainOrder{
		{ID: 1, UserID: 11, OrderStatus: ordermodel.OrderStatusPaidFull, PayableAmount: 10000},
		{ID: 2, UserID: 22, OrderStatus: ordermodel.OrderStatusPendingTravel, PayableAmount: 20000},
		{ID: 3, UserID: 33, OrderStatus: ordermodel.OrderStatusPendingPay, PayableAmount: 30000},
	}

	orderQuerier := &mockOrderQuerier{orders: orders}
	refundSubmitter := &mockRefundSubmitter{}
	var notified []int64
	notifyFunc := func(tenantID, userID, orderID int64, sailing *model.Sailing) {
		notified = append(notified, orderID)
	}

	svc := &SailingService{
		orderRepo:  orderQuerier,
		refundSvc:  refundSubmitter,
		notifyFunc: notifyFunc,
		logger:     zap.NewNop(),
	}

	sailing := &model.Sailing{ID: 100, SailingNumber: "SN001"}
	err := svc.processCancellationImpact(1, 100, sailing)

	assert.NoError(t, err)
	assert.Len(t, refundSubmitter.requests, 2, "only paid/travel orders should be refunded")
	assert.Equal(t, int64(1), refundSubmitter.requests[0].OrderID)
	assert.Equal(t, int64(10000), refundSubmitter.requests[0].OriginalAmount)
	assert.Equal(t, int64(2), refundSubmitter.requests[1].OrderID)
	assert.Equal(t, "航次取消，系统自动发起退款", refundSubmitter.requests[0].Reason)

	assert.Len(t, notified, 2, "only refunded orders should be notified")
	assert.Contains(t, notified, int64(1))
	assert.Contains(t, notified, int64(2))
}

func TestProcessCancellationImpact_SkipsWhenDependenciesMissing(t *testing.T) {
	svc := &SailingService{logger: zap.NewNop()}
	sailing := &model.Sailing{ID: 100}
	err := svc.processCancellationImpact(1, 100, sailing)
	assert.NoError(t, err)
}
