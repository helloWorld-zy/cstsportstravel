package task

import (
	"context"
	"time"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/cruise/service"
)

const (
	// AsynqTaskCheckinReminder is the Asynq task type for processing check-in reminders.
	AsynqTaskCheckinReminder = "cruise:checkin-reminder"
)

// CheckinReminderTask handles the processing of pending check-in reminders.
// This task should be registered as a periodic Asynq task (every 4 hours).
// It processes all pending reminders whose scheduled_at time has passed.
//
// The three reminder nodes:
//   - Instant: sent immediately after cabin assignment (handled by CabinAssignedHandler)
//   - Day30: sent 30 days before departure (processed by this task)
//   - Day7: sent 7 days before departure (processed by this task)
//
// Skip logic is applied per-reminder: if the passenger has already downloaded
// their ticket, the reminder is skipped.
type CheckinReminderTask struct {
	reminderSvc *service.CheckInReminderService
	tenantID    int64
	logger      *zap.Logger
}

// NewCheckinReminderTask creates a new CheckinReminderTask.
func NewCheckinReminderTask(reminderSvc *service.CheckInReminderService, tenantID int64, logger *zap.Logger) *CheckinReminderTask {
	return &CheckinReminderTask{
		reminderSvc: reminderSvc,
		tenantID:    tenantID,
		logger:      logger,
	}
}

// Handle processes pending check-in reminders.
// This is the Asynq task handler signature.
func (t *CheckinReminderTask) Handle(ctx context.Context) error {
	t.logger.Debug("processing pending check-in reminders")

	now := time.Now()
	sent, failed, err := t.reminderSvc.ProcessPendingReminders(t.tenantID, now, 100)
	if err != nil {
		t.logger.Error("failed to process check-in reminders", zap.Error(err))
		return err
	}

	if sent > 0 || failed > 0 {
		t.logger.Info("check-in reminders processed",
			zap.Int("sent", sent),
			zap.Int("failed", failed),
		)
	}

	return nil
}

// HandleAsynq adapts Handle to the asynq handler signature.
func (t *CheckinReminderTask) HandleAsynq(ctx context.Context, _ *asynq.Task) error {
	return t.Handle(ctx)
}

// RunCheckinReminderLoop runs the check-in reminder task in a loop.
// Use this when Asynq is not available; it polls every 4 hours.
// Cancel the context to stop the loop.
func (t *CheckinReminderTask) RunCheckinReminderLoop(ctx context.Context) {
	ticker := time.NewTicker(4 * time.Hour)
	defer ticker.Stop()

	t.logger.Info("check-in reminder loop started", zap.Duration("interval", 4*time.Hour))

	for {
		select {
		case <-ctx.Done():
			t.logger.Info("check-in reminder loop stopped")
			return
		case <-ticker.C:
			if err := t.Handle(ctx); err != nil {
				t.logger.Error("check-in reminder task failed", zap.Error(err))
			}
		}
	}
}
