package event

import (
	"time"

	"github.com/travel-booking/server/internal/shared/event"
	sharednats "github.com/travel-booking/server/internal/shared/nats"
)

// NATSPublisher publishes cruise domain events to NATS.
type NATSPublisher struct {
	client *sharednats.Client
}

// NewNATSPublisher creates a NATS event publisher.
func NewNATSPublisher(client *sharednats.Client) *NATSPublisher {
	return &NATSPublisher{client: client}
}

// PublishCabinAssigned publishes the cabin assigned event.
func (p *NATSPublisher) PublishCabinAssigned(tenantID, orderID, cabinRoomID, sailingID int64, roomNumber string) error {
	payload := event.CabinAssignedPayload{
		TenantID:    tenantID,
		OrderID:     orderID,
		CabinRoomID: cabinRoomID,
		SailingID:   sailingID,
		RoomNumber:  roomNumber,
		AssignedAt:  time.Now().UTC().Format(time.RFC3339),
	}

	data, err := MarshalCabinAssignedEvent(payload)
	if err != nil {
		return err
	}

	return p.client.Publish(event.SubjectCabinAssigned, data)
}
