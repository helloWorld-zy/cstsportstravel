package event

import (
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/cruise/service"
	sharednats "github.com/travel-booking/server/internal/shared/nats"
)

// RegisterCabinAssignedHandler registers the cabin.assigned NATS subscriber.
func RegisterCabinAssignedHandler(client *sharednats.Client, reminderSvc *service.CheckInReminderService, logger *zap.Logger) error {
	if err := client.EnsureStream("CRUISE_EVENTS", []string{"cruise.>"}); err != nil {
		return err
	}

	handler := NewCabinAssignedHandler(reminderSvc, logger)
	_, err := client.Subscribe(handler.Subject(), handler.DurableName(), handler.Handle)
	return err
}
