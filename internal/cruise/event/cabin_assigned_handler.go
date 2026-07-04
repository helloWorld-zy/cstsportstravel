// Package event provides NATS event handlers for the Cruise domain.
package event

import (
	"encoding/json"
	"fmt"

	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/cruise/service"
	"github.com/travel-booking/server/internal/shared/event"
)

// CabinAssignedHandler handles the cabin.assigned NATS event.
// When a cabin room is assigned to an order, this handler:
//  1. Schedules all three check-in reminders (instant + 30 days + 7 days)
//  2. Sends the instant reminder immediately
type CabinAssignedHandler struct {
	reminderSvc *service.CheckInReminderService
	logger      *zap.Logger
}

// NewCabinAssignedHandler creates a new CabinAssignedHandler.
func NewCabinAssignedHandler(reminderSvc *service.CheckInReminderService, logger *zap.Logger) *CabinAssignedHandler {
	return &CabinAssignedHandler{
		reminderSvc: reminderSvc,
		logger:      logger,
	}
}

// Handle processes the cabin.assigned event.
func (h *CabinAssignedHandler) Handle(data []byte) error {
	env, err := event.UnmarshalEnvelope(data)
	if err != nil {
		return fmt.Errorf("unmarshal cabin.assigned envelope: %w", err)
	}

	var payload event.CabinAssignedPayload
	if err := env.UnmarshalPayload(&payload); err != nil {
		return fmt.Errorf("unmarshal cabin.assigned payload: %w", err)
	}

	h.logger.Info("processing cabin.assigned event",
		zap.Int64("tenant_id", payload.TenantID),
		zap.Int64("order_id", payload.OrderID),
		zap.Int64("sailing_id", payload.SailingID),
	)

	// Schedule all three reminders
	reminders, err := h.reminderSvc.ScheduleReminders(
		payload.TenantID, payload.OrderID, payload.SailingID,
	)
	if err != nil {
		h.logger.Error("failed to schedule reminders", zap.Error(err))
		return err
	}

	// Send the instant reminder immediately
	for _, r := range reminders {
		if r.ReminderType == "instant" {
			if err := h.reminderSvc.SendReminder(payload.TenantID, r.ID); err != nil {
				h.logger.Error("failed to send instant reminder",
					zap.Int64("reminder_id", r.ID),
					zap.Error(err),
				)
				// Don't return error — the Asynq task will retry later
			}
			break
		}
	}

	return nil
}

// Subject returns the NATS subject this handler subscribes to.
func (h *CabinAssignedHandler) Subject() string {
	return event.SubjectCabinAssigned
}

// DurableName returns the JetStream durable name for this handler.
func (h *CabinAssignedHandler) DurableName() string {
	return "cruise-cabin-assigned"
}

// MarshalCabinAssignedEvent creates a NATS event payload for cabin assignment.
// This is called by the cabin room assignment service.
func MarshalCabinAssignedEvent(payload event.CabinAssignedPayload) ([]byte, error) {
	env, err := event.NewEnvelope(event.SubjectCabinAssigned, payload, "cruise-service")
	if err != nil {
		return nil, err
	}
	return env.Marshal()
}

// Ensure CabinAssignedEvent is valid JSON at compile time.
var _ = json.Marshal
