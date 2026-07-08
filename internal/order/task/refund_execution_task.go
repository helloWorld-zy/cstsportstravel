// Package task provides Asynq background task handlers for the Order domain.
package task

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"

	orderservice "github.com/travel-booking/server/internal/order/service"
)

// RefundExecutionTask handles persistent Asynq refund execution tasks.
type RefundExecutionTask struct {
	refundSvc *orderservice.RefundService
	logger    *zap.Logger
}

// NewRefundExecutionTask creates a new RefundExecutionTask.
func NewRefundExecutionTask(refundSvc *orderservice.RefundService, logger *zap.Logger) *RefundExecutionTask {
	return &RefundExecutionTask{refundSvc: refundSvc, logger: logger}
}

// HandleAsynq implements the Asynq task handler interface.
func (t *RefundExecutionTask) HandleAsynq(ctx context.Context, task *asynq.Task) error {
	var payload orderservice.RefundExecutionPayload
	if len(task.Payload()) > 0 {
		if err := json.Unmarshal(task.Payload(), &payload); err != nil {
			return fmt.Errorf("unmarshal refund execution payload: %w", err)
		}
	}
	return t.refundSvc.ProcessRefundTask(ctx, payload)
}
