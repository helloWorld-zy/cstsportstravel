package task

import (
	"fmt"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/cruise/service"
)

// RegisterAsynqHandlers registers all cruise task handlers on the given mux.
func RegisterAsynqHandlers(mux *asynq.ServeMux, invSvc *service.CabinInventoryService, reminderSvc *service.CheckInReminderService, logger *zap.Logger) {
	invTask := NewInventoryReleaseTask(invSvc, logger)
	mux.HandleFunc(AsynqTaskType(), invTask.HandleAsynq)

	reminderTask := NewCheckinReminderTask(reminderSvc, 0, logger)
	mux.HandleFunc(AsynqTaskCheckinReminder, reminderTask.HandleAsynq)
}

// RegisterSchedules registers all cruise periodic tasks on the given scheduler.
func RegisterSchedules(scheduler *asynq.Scheduler) error {
	if _, err := scheduler.Register("@every 1m", asynq.NewTask(AsynqTaskType(), nil)); err != nil {
		return fmt.Errorf("register inventory release schedule: %w", err)
	}
	if _, err := scheduler.Register("@every 4h", asynq.NewTask(AsynqTaskCheckinReminder, nil)); err != nil {
		return fmt.Errorf("register checkin reminder schedule: %w", err)
	}
	return nil
}
