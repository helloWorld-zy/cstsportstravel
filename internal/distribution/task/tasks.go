package task

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/distribution/service"
)

// ThawExpiredCommissionsTask thaws commission records whose freeze period has expired.
type ThawExpiredCommissionsTask struct {
	freezeSvc *service.FreezeService
	logger    *zap.Logger
}

// NewThawExpiredCommissionsTask creates a new ThawExpiredCommissionsTask.
func NewThawExpiredCommissionsTask(freezeSvc *service.FreezeService, logger *zap.Logger) *ThawExpiredCommissionsTask {
	return &ThawExpiredCommissionsTask{freezeSvc: freezeSvc, logger: logger}
}

// HandleAsynq processes the thaw task.
func (t *ThawExpiredCommissionsTask) HandleAsynq(ctx context.Context, task *asynq.Task) error {
	const batchSize = 100
	// TODO: schedule per-tenant or include tenant_id in task payload.
	thawed, err := t.freezeSvc.ThawExpiredCommissions(0, batchSize)
	if err != nil {
		return fmt.Errorf("thaw expired commissions: %w", err)
	}
	t.logger.Info("thawed expired commissions", zap.Int("count", thawed))
	return nil
}

// GradeReviewTask runs automatic distributor grade upgrade/downgrade review.
type GradeReviewTask struct {
	gradeSvc *service.GradeService
	logger   *zap.Logger
}

// NewGradeReviewTask creates a new GradeReviewTask.
func NewGradeReviewTask(gradeSvc *service.GradeService, logger *zap.Logger) *GradeReviewTask {
	return &GradeReviewTask{gradeSvc: gradeSvc, logger: logger}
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
	upgraded, downgraded, err := t.gradeSvc.AutoReviewGrades(payload.TenantID)
	if err != nil {
		return fmt.Errorf("auto review grades: %w", err)
	}
	t.logger.Info("grade review completed", zap.Int("upgraded", upgraded), zap.Int("downgraded", downgraded))
	return nil
}
