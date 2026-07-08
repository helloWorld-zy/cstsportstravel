// Package task provides Asynq background task handlers for the Order domain.
package task

import (
	"github.com/hibiken/asynq"
	"go.uber.org/zap"

	orderservice "github.com/travel-booking/server/internal/order/service"
)

// RegisterAsynqHandlers registers all order task handlers on the given mux.
func RegisterAsynqHandlers(mux *asynq.ServeMux, refundSvc *orderservice.RefundService, logger *zap.Logger) {
	refundTask := NewRefundExecutionTask(refundSvc, logger)
	mux.HandleFunc(orderservice.RefundExecutionTaskType, refundTask.HandleAsynq)
}
