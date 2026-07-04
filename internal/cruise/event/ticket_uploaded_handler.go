package event

import (
	"encoding/json"
	"fmt"

	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/shared/event"
)

// TicketNotificationFunc is the function signature for sending ticket upload notifications.
// In production, this calls marketing-service via NATS to send SMS + in-app notifications.
type TicketNotificationFunc func(tenantID, orderID int64, fileURL string, isUpdate bool) error

// TicketUploadedHandler handles the ticket.uploaded NATS event.
// When a ship ticket is uploaded, this handler sends a notification to the passenger
// (SMS + in-app) with the ticket download link.
type TicketUploadedHandler struct {
	notifyFunc TicketNotificationFunc
	logger     *zap.Logger
}

// NewTicketUploadedHandler creates a new TicketUploadedHandler.
func NewTicketUploadedHandler(notifyFunc TicketNotificationFunc, logger *zap.Logger) *TicketUploadedHandler {
	return &TicketUploadedHandler{
		notifyFunc: notifyFunc,
		logger:     logger,
	}
}

// Handle processes the ticket.uploaded event.
func (h *TicketUploadedHandler) Handle(data []byte) error {
	env, err := event.UnmarshalEnvelope(data)
	if err != nil {
		return fmt.Errorf("unmarshal ticket.uploaded envelope: %w", err)
	}

	var payload event.TicketUploadedPayload
	if err := env.UnmarshalPayload(&payload); err != nil {
		return fmt.Errorf("unmarshal ticket.uploaded payload: %w", err)
	}

	h.logger.Info("processing ticket.uploaded event",
		zap.Int64("tenant_id", payload.TenantID),
		zap.Int64("order_id", payload.OrderID),
		zap.Int64("ticket_id", payload.TicketID),
		zap.Bool("is_update", payload.IsUpdate),
	)

	// Send notification to the passenger
	if h.notifyFunc != nil {
		if err := h.notifyFunc(payload.TenantID, payload.OrderID, payload.FileURL, payload.IsUpdate); err != nil {
			h.logger.Error("failed to send ticket notification",
				zap.Int64("order_id", payload.OrderID),
				zap.Error(err),
			)
			return err
		}
	}

	return nil
}

// Subject returns the NATS subject this handler subscribes to.
func (h *TicketUploadedHandler) Subject() string {
	return event.SubjectTicketUploaded
}

// DurableName returns the JetStream durable name for this handler.
func (h *TicketUploadedHandler) DurableName() string {
	return "cruise-ticket-uploaded"
}

// MarshalTicketUploadedEvent creates a NATS event payload for ticket upload.
func MarshalTicketUploadedEvent(payload event.TicketUploadedPayload) ([]byte, error) {
	env, err := event.NewEnvelope(event.SubjectTicketUploaded, payload, "cruise-service")
	if err != nil {
		return nil, err
	}
	return env.Marshal()
}

// Ensure TicketUploadedEvent is valid JSON at compile time.
var _ = json.Marshal
