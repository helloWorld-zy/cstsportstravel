package task

import (
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/distribution/repository"
	"github.com/travel-booking/server/internal/distribution/service"
)

const (
	// TaskTypeThawExpiredCommissions processes commission records whose freeze period has expired.
	TaskTypeThawExpiredCommissions = "distribution:thaw_expired_commissions"
	// TaskTypeGradeReview runs automatic distributor grade upgrade/downgrade review.
	TaskTypeGradeReview = "distribution:grade_review"
)

// RegisterAsynqHandlers registers all distribution scheduled task handlers.
func RegisterAsynqHandlers(mux *asynq.ServeMux, db *gorm.DB, freezeSvc *service.FreezeService, gradeSvc *service.GradeService, tenantLister TenantLister, logger *zap.Logger) {
	thawTask := NewThawExpiredCommissionsTask(freezeSvc, tenantLister, logger)
	mux.HandleFunc(TaskTypeThawExpiredCommissions, thawTask.HandleAsynq)

	gradeTask := NewGradeReviewTask(gradeSvc, tenantLister, logger)
	mux.HandleFunc(TaskTypeGradeReview, gradeTask.HandleAsynq)

	withdrawalRepo := repository.NewWithdrawalRepository(db)
	distributorRepo := repository.NewDistributorRepository(db)
	slaTask := NewSLAAlertTask(withdrawalRepo, distributorRepo, tenantLister, 0, logger)
	mux.HandleFunc(TaskTypeSLAAlert, slaTask.HandleAsynq)
}

// RegisterSchedules registers all distribution periodic tasks on the given scheduler.
func RegisterSchedules(scheduler *asynq.Scheduler) error {
	if _, err := scheduler.Register("@hourly", asynq.NewTask(TaskTypeThawExpiredCommissions, nil)); err != nil {
		return err
	}
	if _, err := scheduler.Register("0 2 * * *", asynq.NewTask(TaskTypeGradeReview, nil)); err != nil {
		return err
	}
	if _, err := scheduler.Register("0 9 * * *", asynq.NewTask(TaskTypeSLAAlert, nil)); err != nil {
		return err
	}
	return nil
}
