// Package task handles Asynq scheduled tasks for the Supplier domain.
package task

import (
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/supplier/repository"
	"github.com/travel-booking/server/internal/supplier/service"
)

// RegisterAsynqHandlers registers all supplier scheduled task handlers.
func RegisterAsynqHandlers(mux *asynq.ServeMux, db *gorm.DB, logger *zap.Logger, settlementSvc *service.SettlementService) {
	settlementRepo := repository.NewSettlementRepository(db)
	withdrawalRepo := repository.NewWithdrawalRepository(db)

	slaTask := NewSLAAlertTask(settlementRepo, withdrawalRepo, 0, logger)
	mux.HandleFunc(TaskTypeSLAAlert, slaTask.HandleAsynq)

	genTask := NewSettlementGenerationTask(settlementSvc, logger)
	mux.HandleFunc(TaskTypeSettlementGeneration, genTask.HandleAsynq)
}

// RegisterSchedules registers all supplier periodic tasks on the given scheduler.
func RegisterSchedules(scheduler *asynq.Scheduler) error {
	if _, err := scheduler.Register("0 9 * * *", asynq.NewTask(TaskTypeSLAAlert, nil)); err != nil {
		return err
	}
	if _, err := scheduler.Register("0 2 1 * *", asynq.NewTask(TaskTypeSettlementGeneration, nil)); err != nil {
		return err
	}
	return nil
}
