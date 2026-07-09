package task

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/distribution/service"
)

// TenantLister lists tenant IDs for scheduled jobs that must run per tenant.
type TenantLister interface {
	ListIDs(status string) ([]int64, error)
}

// ThawExpiredCommissionsTask thaws commission records whose freeze period has expired.
type ThawExpiredCommissionsTask struct {
	freezeSvc   *service.FreezeService
	tenantLister TenantLister
	logger      *zap.Logger
}

// NewThawExpiredCommissionsTask creates a new ThawExpiredCommissionsTask.
func NewThawExpiredCommissionsTask(freezeSvc *service.FreezeService, tenantLister TenantLister, logger *zap.Logger) *ThawExpiredCommissionsTask {
	return &ThawExpiredCommissionsTask{freezeSvc: freezeSvc, tenantLister: tenantLister, logger: logger}
}

// HandleAsynq processes the thaw task.
func (t *ThawExpiredCommissionsTask) HandleAsynq(ctx context.Context, task *asynq.Task) error {
	const batchSize = 100

	tenantIDs, err := t.tenantLister.ListIDs("")
	if err != nil {
		return fmt.Errorf("list tenants for thaw: %w", err)
	}

	totalThawed := 0
	for _, tenantID := range tenantIDs {
		thawed, err := t.freezeSvc.ThawExpiredCommissions(tenantID, batchSize)
		if err != nil {
			t.logger.Error("failed to thaw expired commissions for tenant",
				zap.Int64("tenant_id", tenantID),
				zap.Error(err),
			)
			continue
		}
		totalThawed += thawed
	}

	t.logger.Info("thawed expired commissions", zap.Int("count", totalThawed))
	return nil
}

// GradeReviewTask runs automatic distributor grade upgrade/downgrade review.
type GradeReviewTask struct {
	gradeSvc     *service.GradeService
	tenantLister TenantLister
	logger       *zap.Logger
}

// NewGradeReviewTask creates a new GradeReviewTask.
func NewGradeReviewTask(gradeSvc *service.GradeService, tenantLister TenantLister, logger *zap.Logger) *GradeReviewTask {
	return &GradeReviewTask{gradeSvc: gradeSvc, tenantLister: tenantLister, logger: logger}
}

// GradeReviewPayload is the payload for the grade review task.
type GradeReviewPayload struct {
	TenantID int64 `json:"tenant_id"`
}

// HandleAsynq processes the grade review task.
func (t *GradeReviewTask) HandleAsynq(ctx context.Context, task *asynq.Task) error {
	var payload GradeReviewPayload
	if len(task.Payload()) > 0 {
		if err := json.Unmarshal(task.Payload(), &payload); err != nil {
			return fmt.Errorf("unmarshal grade review payload: %w", err)
		}
	}

	if payload.TenantID != 0 {
		upgraded, downgraded, err := t.gradeSvc.AutoReviewGrades(payload.TenantID)
		if err != nil {
			return fmt.Errorf("auto review grades: %w", err)
		}
		t.logger.Info("grade review completed", zap.Int("upgraded", upgraded), zap.Int("downgraded", downgraded))
		return nil
	}

	tenantIDs, err := t.tenantLister.ListIDs("")
	if err != nil {
		return fmt.Errorf("list tenants for grade review: %w", err)
	}

	totalUpgraded := 0
	totalDowngraded := 0
	for _, tenantID := range tenantIDs {
		upgraded, downgraded, err := t.gradeSvc.AutoReviewGrades(tenantID)
		if err != nil {
			t.logger.Error("failed to review grades for tenant",
				zap.Int64("tenant_id", tenantID),
				zap.Error(err),
			)
			continue
		}
		totalUpgraded += upgraded
		totalDowngraded += downgraded
	}

	t.logger.Info("grade review completed", zap.Int("upgraded", totalUpgraded), zap.Int("downgraded", totalDowngraded))
	return nil
}
