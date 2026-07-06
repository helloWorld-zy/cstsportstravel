// Package nats defines all NATS event subjects used across microservices.
// This file serves as the single source of truth for event naming conventions.
//
// Subject naming convention: <domain>.<entity>.<action>
// Examples: cruise.cabin.assigned, order.status.changed, payment.completed
package nats

// ── Cruise Domain Subjects ──────────────────────────────────────────────────

const (
	// SubjectCabinAssigned is published when a cabin is assigned to a booking.
	// Payload: {cabin_id, sailing_id, order_id, guest_name, cabin_number}
	SubjectCabinAssigned = "cruise.cabin.assigned"

	// SubjectCabinReleased is published when a cabin reservation is released.
	// Payload: {cabin_id, sailing_id, order_id, reason}
	SubjectCabinReleased = "cruise.cabin.released"

	// SubjectSailingStatusChanged is published when a sailing transitions status.
	// Payload: {sailing_id, from_status, to_status}
	SubjectSailingStatusChanged = "cruise.sailing.status_changed"

	// SubjectTicketUploaded is published when a ship ticket is uploaded.
	// Payload: {ticket_id, order_id, guest_name, file_url}
	SubjectTicketUploaded = "cruise.ticket.uploaded"

	// SubjectTicketDownloaded is published when a passenger downloads their ticket.
	// Payload: {ticket_id, order_id, user_id, downloaded_at}
	SubjectTicketDownloaded = "cruise.ticket.downloaded"

	// SubjectCheckinReminder is published to trigger check-in reminders.
	// Payload: {reminder_id, order_id, user_id, reminder_type: instant|30d|7d}
	SubjectCheckinReminder = "cruise.checkin.reminder"

	// SubjectCheckinCompleted is published when a passenger completes check-in.
	// Payload: {order_id, user_id, sailing_id, completed_at}
	SubjectCheckinCompleted = "cruise.checkin.completed"

	// SubjectInventoryReserved is published when cabin inventory is reserved.
	// Payload: {inventory_id, sailing_id, cabin_category_id, quantity, expires_at}
	SubjectInventoryReserved = "cruise.inventory.reserved"

	// SubjectInventoryReleased is published when reserved inventory expires or is released.
	// Payload: {inventory_id, sailing_id, cabin_category_id, quantity, reason}
	SubjectInventoryReleased = "cruise.inventory.released"

	// SubjectRefundRequested is published when a cruise refund is requested.
	// Payload: {refund_id, order_id, user_id, amount_cents, reason}
	SubjectRefundRequested = "cruise.refund.requested"
)

// ── Order Domain Subjects ───────────────────────────────────────────────────

const (
	// SubjectOrderCreated is published when a new order is created.
	SubjectOrderCreated = "order.created"

	// SubjectOrderStatusChanged is published when an order status transitions.
	SubjectOrderStatusChanged = "order.status_changed"

	// SubjectOrderPaid is published when an order is fully paid.
	SubjectOrderPaid = "order.paid"

	// SubjectOrderCancelled is published when an order is cancelled.
	SubjectOrderCancelled = "order.cancelled"

	// SubjectOrderRefunded is published when an order refund is processed.
	SubjectOrderRefunded = "order.refunded"
)

// ── Payment Domain Subjects ─────────────────────────────────────────────────

const (
	// SubjectPaymentCompleted is published when a payment is successfully processed.
	SubjectPaymentCompleted = "payment.completed"

	// SubjectPaymentFailed is published when a payment fails.
	SubjectPaymentFailed = "payment.failed"

	// SubjectRefundCompleted is published when a refund is processed.
	SubjectRefundCompleted = "payment.refund.completed"

	// SubjectDepositPaid is published when a cruise deposit is paid.
	SubjectDepositPaid = "payment.deposit.paid"

	// SubjectFinalPaymentPaid is published when a cruise final payment is made.
	SubjectFinalPaymentPaid = "payment.final.paid"
)

// ── Marketing Domain Subjects ───────────────────────────────────────────────

const (
	// SubjectSalesUpdated is published when sales metrics change (order created/paid/refunded).
	SubjectSalesUpdated = "marketing.sales.updated"

	// SubjectCouponClaimed is published when a user claims a coupon.
	SubjectCouponClaimed = "marketing.coupon.claimed"

	// SubjectCouponUsed is published when a coupon is used in an order.
	SubjectCouponUsed = "marketing.coupon.used"

	// SubjectCampaignPublished is published when a campaign page goes live.
	SubjectCampaignPublished = "marketing.campaign.published"

	// SubjectBannerUpdated is published when banner configuration changes.
	SubjectBannerUpdated = "marketing.banner.updated"
)

// ── Tenant Domain Subjects ──────────────────────────────────────────────────

const (
	// SubjectTenantCreated is published when a new tenant is provisioned.
	SubjectTenantCreated = "tenant.created"

	// SubjectTenantStatusChanged is published when a tenant's status changes.
	SubjectTenantStatusChanged = "tenant.status_changed"

	// SubjectTenantBrandUpdated is published when brand config changes.
	SubjectTenantBrandUpdated = "tenant.brand.updated"

	// SubjectTenantQuotaWarning is published when quota usage exceeds 80%.
	SubjectTenantQuotaWarning = "tenant.quota.warning"
)

// ── User Domain Subjects ────────────────────────────────────────────────────

const (
	// SubjectUserRegistered is published when a new user registers.
	SubjectUserRegistered = "user.registered"

	// SubjectUserVerified is published when a user completes identity verification.
	SubjectUserVerified = "user.verified"
)

// ── JetStream Stream Definitions ────────────────────────────────────────────

// StreamConfig defines the JetStream streams and their subject mappings.
// Call EnsureStreams() during service startup to create missing streams.
type StreamConfig struct {
	Name     string
	Subjects []string
}

// GetAllStreams returns all JetStream stream definitions.
func GetAllStreams() []StreamConfig {
	return []StreamConfig{
		{
			Name:     "CRUISE_EVENTS",
			Subjects: []string{"cruise.>"},
		},
		{
			Name:     "ORDER_EVENTS",
			Subjects: []string{"order.>"},
		},
		{
			Name:     "PAYMENT_EVENTS",
			Subjects: []string{"payment.>"},
		},
		{
			Name:     "MARKETING_EVENTS",
			Subjects: []string{"marketing.>"},
		},
		{
			Name:     "TENANT_EVENTS",
			Subjects: []string{"tenant.>"},
		},
		{
			Name:     "USER_EVENTS",
			Subjects: []string{"user.>"},
		},
	}
}
