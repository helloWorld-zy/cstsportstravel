package task

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/supplier/service"
)

// TaskTypeSettlementGeneration generates supplier settlement statements for a settlement period.
const TaskTypeSettlementGeneration = "supplier:settlement_generation"

// SettlementGenerationPayload is the optional payload for the settlement generation task.
// When TenantID is 0, all tenants are processed.
type SettlementGenerationPayload struct {
	TenantID int64 `json:"tenant_id"`
}

// SettlementGenerationTask generates settlement statements for active suppliers.
type SettlementGenerationTask struct {
	settlementSvc *service.SettlementService
	logger        *zap.Logger
}

// NewSettlementGenerationTask creates a new SettlementGenerationTask.
func NewSettlementGenerationTask(settlementSvc *service.SettlementService, logger *zap.Logger) *SettlementGenerationTask {
	return &SettlementGenerationTask{
		settlementSvc: settlementSvc,
		logger:        logger,
	}
}

// HandleAsynq implements the Asynq task handler interface.
func (t *SettlementGenerationTask) HandleAsynq(ctx context.Context, task *asynq.Task) error {
	var payload SettlementGenerationPayload
	if len(task.Payload()) > 0 {
		if err := json.Unmarshal(task.Payload(), &payload); err != nil {
			return fmt.Errorf("unmarshal settlement generation payload: %w", err)
		}
	}

	// Generate for the previous calendar month by default.
	now := time.Now()
	periodEnd := now.AddDate(0, 0, -now.Day()) // last day of previous month at 00:00? not exact
	periodStart := periodEnd.AddDate(0, 0, -periodEnd.Day()+1)
	// Correct calculation: first/last day of previous month.
	firstDayCurrent := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	periodEnd = firstDayCurrent.Add(-time.Second)
	periodStart = time.Date(periodEnd.Year(), periodEnd.Month(), 1, 0, 0, 0, 0, periodEnd.Location())

	generated, err := t.settlementSvc.GenerateSettlementsForPeriod(payload.TenantID, periodStart, periodEnd)
	if err != nil {
		return fmt.Errorf("generate settlements: %w", err)
	}
	t.logger.Info("scheduled settlement generation completed",
		zap.Int64("tenant_id", payload.TenantID),
		zap.Int("generated", generated),
		zap.Time("period_start", periodStart),
		zap.Time("period_end", periodEnd),
	)
	return nil
}
