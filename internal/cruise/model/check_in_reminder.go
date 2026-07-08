package model

import (
	"encoding/json"
	"time"
)

// CheckInReminderType defines the three reminder time nodes.
type CheckInReminderType string

const (
	// ReminderTypeInstant is sent immediately after cabin assignment.
	ReminderTypeInstant CheckInReminderType = "instant"
	// ReminderTypeDay30 is sent 30 days before departure.
	ReminderTypeDay30 CheckInReminderType = "day30"
	// ReminderTypeDay7 is sent 7 days before departure.
	ReminderTypeDay7 CheckInReminderType = "day7"
)

// CheckInReminderStatus defines the reminder delivery status.
type CheckInReminderStatus string

const (
	ReminderStatusPending CheckInReminderStatus = "pending"
	ReminderStatusSent    CheckInReminderStatus = "sent"
	ReminderStatusSkipped CheckInReminderStatus = "skipped"
	ReminderStatusFailed  CheckInReminderStatus = "failed"
)

// CheckInReminderSkipReason defines why a reminder was skipped.
type CheckInReminderSkipReason string

const (
	SkipReasonTicketDownloaded  CheckInReminderSkipReason = "ticket_downloaded"
	SkipReasonCheckinCompleted  CheckInReminderSkipReason = "checkin_completed"
	SkipReasonExpiredNode       CheckInReminderSkipReason = "expired_node" // R131
)

// CheckInReminder represents a check-in reminder notification record.
// Three nodes: instant (after cabin assignment), day30 (30 days before departure),
// day7 (7 days before departure). Reminders are skipped if the passenger has
// already downloaded their ticket or marked check-in as completed.
type CheckInReminder struct {
	ID           int64                  `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID     int64                  `gorm:"column:tenant_id;not null;index:idx_checkin_reminder_tenant_order" json:"tenant_id"`
	OrderID      int64                  `gorm:"column:order_id;not null;index:idx_checkin_reminder_tenant_order" json:"order_id"`
	ReminderType CheckInReminderType    `gorm:"column:reminder_type;size:20;not null" json:"reminder_type"`
	ScheduledAt  time.Time              `gorm:"column:scheduled_at;not null;index:idx_checkin_reminder_scheduled" json:"scheduled_at"`
	SentAt       *time.Time             `gorm:"column:sent_at" json:"sent_at,omitempty"`
	Status       CheckInReminderStatus  `gorm:"column:status;size:20;not null;default:pending;index:idx_checkin_reminder_scheduled" json:"status"`
	SkipReason   *CheckInReminderSkipReason `gorm:"column:skip_reason;size:50" json:"skip_reason,omitempty"`
	Channels     json.RawMessage        `gorm:"column:channels;type:jsonb;not null" json:"channels"`
	CreatedAt    time.Time              `gorm:"column:created_at;not null;default:now()" json:"created_at"`
}

// TableName overrides the table name.
func (CheckInReminder) TableName() string {
	return "check_in_reminder"
}
