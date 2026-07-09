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

// PublishSailingCancelled publishes a notification event for a single affected
// user/order when a sailing is cancelled (R087/R089).
func (p *NATSPublisher) PublishSailingCancelled(tenantID, userID, orderID, sailingID int64, sailingNo, routeName string, departureDate time.Time) error {
	payload := event.SailingCancelledPayload{
		TenantID:    tenantID,
		UserID:      userID,
		OrderID:     orderID,
		SailingID:   sailingID,
		SailingNo:   sailingNo,
		RouteName:   routeName,
		DepartureAt: departureDate.UTC().Format(time.RFC3339),
		Reason:      "航次取消",
		CancelledAt: time.Now().UTC().Format(time.RFC3339),
	}

	env, err := event.NewEnvelope(event.SubjectSailingCancelled, payload, "cruise-service")
	if err != nil {
		return err
	}

	data, err := env.Marshal()
	if err != nil {
		return err
	}

	return p.client.Publish(event.SubjectSailingCancelled, data)
}
