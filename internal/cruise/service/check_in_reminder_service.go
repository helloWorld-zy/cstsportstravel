package service

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/cruise/model"
)

// SailingInfo holds minimal sailing data needed for reminder scheduling.
type SailingInfo struct {
	ID            int64
	DepartureDate time.Time
	CruiseShipID  int64
}

// SailingQuerier provides sailing info for reminder scheduling.
type SailingQuerier interface {
	FindByID(tenantID, id int64) (*model.Sailing, error)
}

// OrderCheckInQuerier provides order-level check-in completion status.
type OrderCheckInQuerier interface {
	IsCheckInCompleted(ctx context.Context, tenantID, orderID int64) (bool, error)
}

// TicketDownloadChecker provides ticket download status for reminder skip logic.
type TicketDownloadChecker interface {
	HasDownloadedTicket(tenantID, orderID int64) (bool, error)
}

// ReminderRepository provides the operations required by CheckInReminderService.
type ReminderRepository interface {
	Create(reminder *model.CheckInReminder) error
	CreateBatch(reminders []model.CheckInReminder) error
	FindByID(tenantID, id int64) (*model.CheckInReminder, error)
	FindPendingByOrderAndType(tenantID, orderID int64, reminderType model.CheckInReminderType) (*model.CheckInReminder, error)
	ListByOrder(tenantID, orderID int64) ([]model.CheckInReminder, error)
	ListPendingScheduledBefore(tenantID int64, before time.Time, limit int) ([]model.CheckInReminder, error)
	MarkAsSent(tenantID, id int64) error
	MarkAsSkipped(tenantID, id int64, reason model.CheckInReminderSkipReason) error
	MarkAsFailed(tenantID, id int64) error
	ListBySailing(tenantID, sailingID int64, page, pageSize int) ([]model.CheckInReminder, int64, error)
}

// CheckInReminderService provides business logic for check-in reminder management.
// Three reminder nodes:
//  1. Instant: sent immediately after cabin assignment (via NATS cabin.assigned event)
//  2. Day30: sent 30 days before departure (via Asynq delayed task)
//  3. Day7: sent 7 days before departure (via Asynq delayed task)
//
// Skip logic: if the passenger has already downloaded their ticket or marked
// check-in as completed, subsequent reminders are automatically skipped.
type CheckInReminderService struct {
	reminderRepo ReminderRepository
	ticketRepo   TicketDownloadChecker
	sailingRepo  SailingQuerier
	orderRepo    OrderCheckInQuerier
	notifyFunc   func(tenantID, orderID int64, reminderType model.CheckInReminderType, data map[string]string) error
	locker       ReminderLocker
	logger       *zap.Logger
}

// NewCheckInReminderService creates a new CheckInReminderService.
func NewCheckInReminderService(
	reminderRepo ReminderRepository,
	ticketRepo TicketDownloadChecker,
	sailingRepo SailingQuerier,
	orderRepo OrderCheckInQuerier,
	notifyFunc func(tenantID, orderID int64, reminderType model.CheckInReminderType, data map[string]string) error,
	logger *zap.Logger,
) *CheckInReminderService {
	return &CheckInReminderService{
		reminderRepo: reminderRepo,
		ticketRepo:   ticketRepo,
		sailingRepo:  sailingRepo,
		orderRepo:    orderRepo,
		notifyFunc:   notifyFunc,
		logger:       logger,
	}
}

// ReminderLocker provides atomic claim locks so concurrent workers cannot process
// the same reminder twice (R132).
type ReminderLocker interface {
	AcquireReminderLock(ctx context.Context, reminderID int64, workerID string) (bool, error)
	ReleaseReminderLock(ctx context.Context, reminderID int64, workerID string) error
}

// SetLocker injects the distributed lock used to claim reminders atomically.
func (s *CheckInReminderService) SetLocker(locker ReminderLocker) {
	s.locker = locker
}

// redisReminderLocker implements ReminderLocker using Redis SET NX with a TTL.
type redisReminderLocker struct {
	rdb *redis.Client
	ttl time.Duration
}

// NewRedisReminderLocker creates a Redis-backed reminder locker.
func NewRedisReminderLocker(rdb *redis.Client, ttl time.Duration) ReminderLocker {
	return &redisReminderLocker{rdb: rdb, ttl: ttl}
}

func (l *redisReminderLocker) lockKey(reminderID int64) string {
	return fmt.Sprintf("checkin_reminder:lock:%d", reminderID)
}

func (l *redisReminderLocker) AcquireReminderLock(ctx context.Context, reminderID int64, workerID string) (bool, error) {
	return l.rdb.SetNX(ctx, l.lockKey(reminderID), workerID, l.ttl).Result()
}

// releaseReminderLockScript atomically deletes the lock key only if it is still
// owned by the calling worker, closing the compare-then-delete race (R132).
const releaseReminderLockScript = `
if redis.call("get", KEYS[1]) == ARGV[1] then
    return redis.call("del", KEYS[1])
else
    return 0
end
`

func (l *redisReminderLocker) ReleaseReminderLock(ctx context.Context, reminderID int64, workerID string) error {
	key := l.lockKey(reminderID)
	_, err := l.rdb.Eval(ctx, releaseReminderLockScript, []string{key}, workerID).Result()
	return err
}

func workerIdentity() string {
	host, _ := os.Hostname()
	if host == "" {
		host = "unknown"
	}
	return fmt.Sprintf("%s-%d-%d", host, os.Getpid(), time.Now().UnixNano())
}


// ScheduleReminders creates all three reminder records for an order after cabin assignment.
// Returns the created reminder records (instant + day30 + day7).
func (s *CheckInReminderService) ScheduleReminders(tenantID, orderID int64, sailingID int64) ([]model.CheckInReminder, error) {
	// Get sailing info for departure date
	sailing, err := s.sailingRepo.FindByID(tenantID, sailingID)
	if err != nil {
		return nil, fmt.Errorf("sailing %d not found: %w", sailingID, err)
	}

	channelsJSON, _ := json.Marshal([]string{"sms", "in_app"})

	now := time.Now()
	day30 := sailing.DepartureDate.AddDate(0, 0, -30)
	day7 := sailing.DepartureDate.AddDate(0, 0, -7)

	day30Status := model.ReminderStatusPending
	day7Status := model.ReminderStatusPending
	var day30SkipReason *model.CheckInReminderSkipReason
	var day7SkipReason *model.CheckInReminderSkipReason

	// R131: If a reminder node is already in the past, mark it skipped instead of
	// compressing it to "now" and sending it back-to-back with other nodes.
	if day30.Before(now) {
		day30Status = model.ReminderStatusSkipped
		reason := model.SkipReasonExpiredNode
		day30SkipReason = &reason
	}
	if day7.Before(now) {
		day7Status = model.ReminderStatusSkipped
		reason := model.SkipReasonExpiredNode
		day7SkipReason = &reason
	}

	reminders := []model.CheckInReminder{
		{
			TenantID:     tenantID,
			OrderID:      orderID,
			ReminderType: model.ReminderTypeInstant,
			ScheduledAt:  now,
			Status:       model.ReminderStatusPending,
			Channels:     channelsJSON,
		},
		{
			TenantID:     tenantID,
			OrderID:      orderID,
			ReminderType: model.ReminderTypeDay30,
			ScheduledAt:  day30,
			Status:       day30Status,
			SkipReason:   day30SkipReason,
			Channels:     channelsJSON,
		},
		{
			TenantID:     tenantID,
			OrderID:      orderID,
			ReminderType: model.ReminderTypeDay7,
			ScheduledAt:  day7,
			Status:       day7Status,
			SkipReason:   day7SkipReason,
			Channels:     channelsJSON,
		},
	}

	if err := s.reminderRepo.CreateBatch(reminders); err != nil {
		s.logger.Error("failed to create reminder records", zap.Error(err))
		return nil, err
	}

	s.logger.Info("check-in reminders scheduled",
		zap.Int64("tenant_id", tenantID),
		zap.Int64("order_id", orderID),
		zap.Time("departure_date", sailing.DepartureDate),
	)

	return reminders, nil
}

// SendReminder processes a single reminder: checks skip logic, sends notification, marks as sent.
// This is called by both the instant handler and the Asynq task.
func (s *CheckInReminderService) SendReminder(tenantID, reminderID int64) error {
	reminder, err := s.reminderRepo.FindByID(tenantID, reminderID)
	if err != nil {
		return err
	}

	if reminder.Status != model.ReminderStatusPending {
		return nil // already processed
	}

	// R132: atomically claim this reminder so concurrent workers do not duplicate
	// notifications. A Redis SET NX lock is used; if already claimed, we bail out.
	if s.locker != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		workerID := workerIdentity()
		acquired, err := s.locker.AcquireReminderLock(ctx, reminderID, workerID)
		if err != nil {
			s.logger.Error("failed to acquire reminder lock", zap.Int64("reminder_id", reminderID), zap.Error(err))
			return err
		}
		if !acquired {
			s.logger.Info("reminder already claimed by another worker", zap.Int64("reminder_id", reminderID))
			return nil
		}
		defer func() {
			if err := s.locker.ReleaseReminderLock(ctx, reminderID, workerID); err != nil {
				s.logger.Warn("failed to release reminder lock", zap.Int64("reminder_id", reminderID), zap.Error(err))
			}
		}()
	}

	// Skip logic: check if ticket has been downloaded
	hasDownloaded, err := s.ticketRepo.HasDownloadedTicket(tenantID, reminder.OrderID)
	if err != nil {
		s.logger.Error("failed to check ticket download status", zap.Error(err))
		return err
	}

	if hasDownloaded {
		reason := model.SkipReasonTicketDownloaded
		if err := s.reminderRepo.MarkAsSkipped(tenantID, reminderID, reason); err != nil {
			return err
		}
		s.logger.Info("reminder skipped: ticket already downloaded",
			zap.Int64("reminder_id", reminderID),
			zap.Int64("order_id", reminder.OrderID),
		)
		return nil
	}

	// Skip logic: check if check-in has been marked as completed
	if s.orderRepo != nil {
		checkInCompleted, err := s.orderRepo.IsCheckInCompleted(context.Background(), tenantID, reminder.OrderID)
		if err != nil {
			s.logger.Error("failed to check check-in completion status", zap.Error(err))
			return err
		}
		if checkInCompleted {
			reason := model.SkipReasonCheckinCompleted
			if err := s.reminderRepo.MarkAsSkipped(tenantID, reminderID, reason); err != nil {
				return err
			}
			s.logger.Info("reminder skipped: check-in already completed",
				zap.Int64("reminder_id", reminderID),
				zap.Int64("order_id", reminder.OrderID),
			)
			return nil
		}
	}

	// Build notification data
	data := map[string]string{
		"reminder_type": string(reminder.ReminderType),
	}

	// Send notification
	if s.notifyFunc != nil {
		if err := s.notifyFunc(tenantID, reminder.OrderID, reminder.ReminderType, data); err != nil {
			s.logger.Error("failed to send reminder notification", zap.Error(err))
			if markErr := s.reminderRepo.MarkAsFailed(tenantID, reminderID); markErr != nil {
				s.logger.Error("failed to mark reminder as failed", zap.Error(markErr))
			}
			return err
		}
	}

	// Mark as sent
	if err := s.reminderRepo.MarkAsSent(tenantID, reminderID); err != nil {
		return err
	}

	s.logger.Info("check-in reminder sent",
		zap.Int64("reminder_id", reminderID),
		zap.Int64("order_id", reminder.OrderID),
		zap.String("type", string(reminder.ReminderType)),
	)

	return nil
}

// ProcessPendingReminders processes all pending reminders scheduled before the given time.
// Called by the Asynq task handler.
func (s *CheckInReminderService) ProcessPendingReminders(tenantID int64, before time.Time, limit int) (int, int, error) {
	reminders, err := s.reminderRepo.ListPendingScheduledBefore(tenantID, before, limit)
	if err != nil {
		return 0, 0, err
	}

	sent := 0
	failed := 0
	for _, r := range reminders {
		tid := r.TenantID
		if tenantID != 0 {
			tid = tenantID
		}
		if err := s.SendReminder(tid, r.ID); err != nil {
			failed++
			s.logger.Error("failed to process reminder",
				zap.Int64("reminder_id", r.ID),
				zap.Error(err),
			)
			continue
		}
		sent++
	}

	return sent, failed, nil
}

// TriggerInstantReminder sends an instant reminder for a specific order.
// Used when operators manually trigger reminders.
func (s *CheckInReminderService) TriggerInstantReminder(tenantID int64, orderIDs []int64) (int, error) {
	sent := 0
	for _, orderID := range orderIDs {
		// Check if there's already a pending instant reminder
		existing, err := s.reminderRepo.FindPendingByOrderAndType(tenantID, orderID, model.ReminderTypeInstant)
		if err == nil && existing != nil {
			// Send the existing pending reminder
			if err := s.SendReminder(tenantID, existing.ID); err != nil {
				s.logger.Error("failed to trigger instant reminder", zap.Error(err), zap.Int64("order_id", orderID))
				continue
			}
			sent++
			continue
		}

		// No pending instant reminder, send directly
		channelsJSON, _ := json.Marshal([]string{"sms", "in_app"})
		reminder := &model.CheckInReminder{
			TenantID:     tenantID,
			OrderID:      orderID,
			ReminderType: model.ReminderTypeInstant,
			ScheduledAt:  time.Now(),
			Status:       model.ReminderStatusPending,
			Channels:     channelsJSON,
		}

		if err := s.reminderRepo.Create(reminder); err != nil {
			s.logger.Error("failed to create instant reminder", zap.Error(err))
			continue
		}

		if err := s.SendReminder(tenantID, reminder.ID); err != nil {
			s.logger.Error("failed to send instant reminder", zap.Error(err))
			continue
		}
		sent++
	}

	return sent, nil
}

// ListByOrder returns all reminders for an order.
func (s *CheckInReminderService) ListByOrder(tenantID, orderID int64) ([]model.CheckInReminder, error) {
	return s.reminderRepo.ListByOrder(tenantID, orderID)
}

// ListBySailing returns reminders for all orders in a sailing.
func (s *CheckInReminderService) ListBySailing(tenantID, sailingID int64, page, pageSize int) ([]model.CheckInReminder, int64, error) {
	return s.reminderRepo.ListBySailing(tenantID, sailingID, page, pageSize)
}
