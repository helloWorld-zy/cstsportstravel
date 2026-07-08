// Package task handles Asynq scheduled tasks for the Supplier domain.
package task

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/supplier/repository"
)

// TaskTypeSLAAlert is the Asynq task type for supplier SLA deadline alerts.
const TaskTypeSLAAlert = "supplier:sla_alert"

// SLAAlertPayload is the optional payload for the supplier SLA alert task.
// When TenantID is 0, all tenants are scanned.
type SLAAlertPayload struct {
	TenantID int64 `json:"tenant_id"`
}

// SLAAlertTask scans supplier settlement and withdrawal records that are
// approaching their review deadlines and emits notification alerts.
type SLAAlertTask struct {
	settlementRepo *repository.SettlementRepository
	withdrawalRepo *repository.WithdrawalRepository
	lookAhead      time.Duration
	logger         *zap.Logger
}

// NewSLAAlertTask creates a new supplier SLAAlertTask.
func NewSLAAlertTask(
	settlementRepo *repository.SettlementRepository,
	withdrawalRepo *repository.WithdrawalRepository,
	lookAhead time.Duration,
	logger *zap.Logger,
) *SLAAlertTask {
	if lookAhead <= 0 {
		lookAhead = 24 * time.Hour
	}
	return &SLAAlertTask{
		settlementRepo: settlementRepo,
		withdrawalRepo: withdrawalRepo,
		lookAhead:      lookAhead,
		logger:         logger,
	}
}

// HandleAsynq implements the Asynq task handler interface.
func (t *SLAAlertTask) HandleAsynq(ctx context.Context, task *asynq.Task) error {
	var payload SLAAlertPayload
	if len(task.Payload()) > 0 {
		if err := json.Unmarshal(task.Payload(), &payload); err != nil {
			return fmt.Errorf("unmarshal supplier sla alert payload: %w", err)
		}
	}

	before := time.Now().Add(t.lookAhead)

	settlements, err := t.settlementRepo.ListPendingReviewBefore(payload.TenantID, before)
	if err != nil {
		return fmt.Errorf("list pending supplier settlements: %w", err)
	}
	for _, s := range settlements {
		t.logger.Warn("supplier settlement review deadline approaching",
			zap.Int64("tenant_id", s.TenantID),
			zap.Int64("settlement_id", s.ID),
			zap.String("settlement_no", s.SettlementNo),
			zap.Time("review_deadline", *s.ReviewDeadline),
		)
	}

	withdrawals, err := t.withdrawalRepo.ListPendingReviewBefore(payload.TenantID, before)
	if err != nil {
		return fmt.Errorf("list pending supplier withdrawals: %w", err)
	}
	for _, w := range withdrawals {
		t.logger.Warn("supplier withdrawal review deadline approaching",
			zap.Int64("tenant_id", w.TenantID),
			zap.Int64("withdrawal_id", w.ID),
			zap.String("withdrawal_no", w.WithdrawalNo),
			zap.Time("review_deadline", *w.ReviewDeadline),
		)
	}

	t.logger.Info("supplier SLA alert scan completed",
		zap.Int("settlement_count", len(settlements)),
			zap.Int("withdrawal_count", len(withdrawals)),
	)
	return nil
}
