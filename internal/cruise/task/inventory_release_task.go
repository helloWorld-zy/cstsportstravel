// Package task provides background task handlers for the Cruise domain.
package task

import (
	"context"
	"time"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/cruise/service"
)

// InventoryReleaseTask handles the automatic release of expired cabin inventory reservations.
// Reservations are held for 30 minutes; if not confirmed (payment completed), they are released.
//
// This task should be registered as a periodic Asynq task (every 60 seconds).
// When Asynq is not available, it can be run as a standalone goroutine via RunInventoryReleaseLoop.
type InventoryReleaseTask struct {
	svc    *service.CabinInventoryService
	logger *zap.Logger
}

// NewInventoryReleaseTask creates a new InventoryReleaseTask.
func NewInventoryReleaseTask(svc *service.CabinInventoryService, logger *zap.Logger) *InventoryReleaseTask {
	return &InventoryReleaseTask{svc: svc, logger: logger}
}

// Handle processes expired inventory reservations.
// This is the Asynq task handler signature.
func (t *InventoryReleaseTask) Handle(ctx context.Context) error {
	t.logger.Debug("processing expired inventory reservations")
	return t.svc.ProcessExpiredReservations(ctx)
}

// HandleAsynq adapts Handle to the asynq handler signature.
func (t *InventoryReleaseTask) HandleAsynq(ctx context.Context, _ *asynq.Task) error {
	return t.Handle(ctx)
}

// RunInventoryReleaseLoop runs the inventory release task in a loop.
// Use this when Asynq is not available; it polls every 60 seconds.
// Cancel the context to stop the loop.
func (t *InventoryReleaseTask) RunInventoryReleaseLoop(ctx context.Context) {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	t.logger.Info("inventory release loop started", zap.Duration("interval", 60*time.Second))

	for {
		select {
		case <-ctx.Done():
			t.logger.Info("inventory release loop stopped")
			return
		case <-ticker.C:
			if err := t.Handle(ctx); err != nil {
				t.logger.Error("inventory release task failed", zap.Error(err))
			}
		}
	}
}

// AsynqTaskType returns the Asynq task type identifier for this task.
// When Asynq is integrated, register this as:
//
//	mux.HandleFunc(task.AsynqTaskType, inventoryReleaseTask.Handle)
func AsynqTaskType() string {
	return service.AsynqTaskReleaseInventory
}
