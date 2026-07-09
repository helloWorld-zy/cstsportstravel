// Package task handles Asynq scheduled tasks for the Distribution domain.
package task

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/distribution/repository"
)

// TaskTypeSLAAlert is the Asynq task type for distribution SLA deadline alerts.
const TaskTypeSLAAlert = "distribution:sla_alert"

// SLAAlertPayload is the optional payload for the distribution SLA alert task.
// When TenantID is 0, all tenants are scanned.
type SLAAlertPayload struct {
	TenantID int64 `json:"tenant_id"`
}

// SLAAlertTask scans distribution withdrawal records and distributor audit/agreement
// deadlines that are approaching and emits notification alerts.
type SLAAlertTask struct {
	withdrawalRepo  *repository.WithdrawalRepository
	distributorRepo *repository.DistributorRepository
	tenantLister    TenantLister
	lookAhead       time.Duration
	logger          *zap.Logger
}

// NewSLAAlertTask creates a new distribution SLAAlertTask.
func NewSLAAlertTask(
	withdrawalRepo *repository.WithdrawalRepository,
	distributorRepo *repository.DistributorRepository,
	tenantLister TenantLister,
	lookAhead time.Duration,
	logger *zap.Logger,
) *SLAAlertTask {
	if lookAhead <= 0 {
		lookAhead = 24 * time.Hour
	}
	return &SLAAlertTask{
		withdrawalRepo:  withdrawalRepo,
		distributorRepo: distributorRepo,
		tenantLister:    tenantLister,
		lookAhead:       lookAhead,
		logger:          logger,
	}
}

// HandleAsynq implements the Asynq task handler interface.
func (t *SLAAlertTask) HandleAsynq(ctx context.Context, task *asynq.Task) error {
	var payload SLAAlertPayload
	if len(task.Payload()) > 0 {
		if err := json.Unmarshal(task.Payload(), &payload); err != nil {
			return fmt.Errorf("unmarshal distribution sla alert payload: %w", err)
		}
	}

	tenantIDs := []int64{payload.TenantID}
	if payload.TenantID == 0 {
		ids, err := t.tenantLister.ListIDs("")
		if err != nil {
			return fmt.Errorf("list tenants for distribution sla alert: %w", err)
		}
		tenantIDs = ids
	}

	before := time.Now().Add(t.lookAhead)
	totalWithdrawals := 0
	totalDistributors := 0

	for _, tenantID := range tenantIDs {
		withdrawals, err := t.withdrawalRepo.ListPendingReviewBefore(tenantID, before)
		if err != nil {
			return fmt.Errorf("list pending distribution withdrawals for tenant %d: %w", tenantID, err)
		}
		for _, w := range withdrawals {
			t.logger.Warn("distribution withdrawal review deadline approaching",
				zap.Int64("tenant_id", w.TenantID),
				zap.Int64("withdrawal_id", w.ID),
				zap.String("withdrawal_no", w.WithdrawalNo),
				zap.Time("review_deadline", *w.ReviewDeadline),
			)
		}
		totalWithdrawals += len(withdrawals)

		distributors, err := t.distributorRepo.ListPendingAuditBefore(tenantID, before)
		if err != nil {
			return fmt.Errorf("list pending distributor audits for tenant %d: %w", tenantID, err)
		}
		for _, d := range distributors {
			t.logger.Warn("distributor audit deadline approaching",
				zap.Int64("tenant_id", d.TenantID),
				zap.Int64("distributor_id", d.ID),
				zap.String("distributor_no", d.DistributorNo),
				zap.Time("audit_deadline", *d.AuditDeadline),
			)
		}
		totalDistributors += len(distributors)
	}

	t.logger.Info("distribution SLA alert scan completed",
		zap.Int("withdrawal_count", totalWithdrawals),
		zap.Int("distributor_count", totalDistributors),
	)
	return nil
}
