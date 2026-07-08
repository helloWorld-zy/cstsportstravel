package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/cruise/model"
)

// mockOrderCheckInQuerier is a test double for OrderCheckInQuerier.
type mockOrderCheckInQuerier struct {
	completed bool
	err       error
}

func (m *mockOrderCheckInQuerier) IsCheckInCompleted(ctx context.Context, tenantID, orderID int64) (bool, error) {
	return m.completed, m.err
}

// mockReminderRepo is a minimal test double for CheckInReminderRepository.
type mockReminderRepo struct {
	reminder *model.CheckInReminder
	skipped  bool
	sent     bool
	err      error
}

func (m *mockReminderRepo) Create(reminder *model.CheckInReminder) error        { return m.err }
func (m *mockReminderRepo) CreateBatch(reminders []model.CheckInReminder) error { return m.err }
func (m *mockReminderRepo) FindByID(tenantID, id int64) (*model.CheckInReminder, error) {
	if m.reminder == nil {
		return nil, assert.AnError
	}
	return m.reminder, nil
}
func (m *mockReminderRepo) FindPendingByOrderAndType(tenantID, orderID int64, reminderType model.CheckInReminderType) (*model.CheckInReminder, error) {
	return nil, assert.AnError
}
func (m *mockReminderRepo) ListByOrder(tenantID, orderID int64) ([]model.CheckInReminder, error) {
	return nil, nil
}
func (m *mockReminderRepo) ListPendingScheduledBefore(tenantID int64, before time.Time, limit int) ([]model.CheckInReminder, error) {
	return nil, nil
}
func (m *mockReminderRepo) MarkAsSent(tenantID, id int64) error {
	m.sent = true
	return m.err
}
func (m *mockReminderRepo) MarkAsSkipped(tenantID, id int64, reason model.CheckInReminderSkipReason) error {
	m.skipped = true
	return m.err
}
func (m *mockReminderRepo) MarkAsFailed(tenantID, id int64) error { return m.err }
func (m *mockReminderRepo) ListBySailing(tenantID, sailingID int64, page, pageSize int) ([]model.CheckInReminder, int64, error) {
	return nil, 0, nil
}

// mockTicketRepoAlwaysNotDownloaded simulates no ticket download.
type mockTicketRepoAlwaysNotDownloaded struct{}

func (m *mockTicketRepoAlwaysNotDownloaded) Create(ticket *model.ShipTicket) error { return nil }
func (m *mockTicketRepoAlwaysNotDownloaded) FindByID(tenantID, id int64) (*model.ShipTicket, error) {
	return nil, nil
}
func (m *mockTicketRepoAlwaysNotDownloaded) FindCurrentByOrderID(tenantID, orderID int64) (*model.ShipTicket, error) {
	return nil, nil
}
func (m *mockTicketRepoAlwaysNotDownloaded) MarkOldVersionsNotCurrent(tenantID, orderID int64) error {
	return nil
}
func (m *mockTicketRepoAlwaysNotDownloaded) GetNextVersion(tenantID, orderID int64) (int, error) {
	return 1, nil
}
func (m *mockTicketRepoAlwaysNotDownloaded) RecordDownload(tenantID, orderID int64) error { return nil }
func (m *mockTicketRepoAlwaysNotDownloaded) HasDownloadedTicket(tenantID, orderID int64) (bool, error) {
	return false, nil
}
func (m *mockTicketRepoAlwaysNotDownloaded) List(tenantID int64, filter interface{}) ([]model.ShipTicket, int64, error) {
	return nil, 0, nil
}
func (m *mockTicketRepoAlwaysNotDownloaded) ListPendingBySailing(tenantID, sailingID int64) ([]int64, error) {
	return nil, nil
}

func TestSendReminder_SkipsWhenCheckInCompleted(t *testing.T) {
	reminder := &model.CheckInReminder{
		ID:           1,
		TenantID:     1,
		OrderID:      100,
		ReminderType: model.ReminderTypeDay7,
		Status:       model.ReminderStatusPending,
	}
	reminderRepo := &mockReminderRepo{reminder: reminder}
	ticketRepo := &mockTicketRepoAlwaysNotDownloaded{}
	orderRepo := &mockOrderCheckInQuerier{completed: true}

	svc := NewCheckInReminderService(reminderRepo, ticketRepo, nil, orderRepo, nil, zap.NewNop())
	err := svc.SendReminder(1, 1)

	require.NoError(t, err)
	assert.True(t, reminderRepo.skipped, "reminder should be marked as skipped")
	assert.False(t, reminderRepo.sent, "reminder should not be sent")
}

func TestSendReminder_SendsWhenCheckInNotCompleted(t *testing.T) {
	reminder := &model.CheckInReminder{
		ID:           2,
		TenantID:     1,
		OrderID:      101,
		ReminderType: model.ReminderTypeDay7,
		Status:       model.ReminderStatusPending,
	}
	reminderRepo := &mockReminderRepo{reminder: reminder}
	ticketRepo := &mockTicketRepoAlwaysNotDownloaded{}
	orderRepo := &mockOrderCheckInQuerier{completed: false}

	svc := NewCheckInReminderService(reminderRepo, ticketRepo, nil, orderRepo, func(tenantID, orderID int64, reminderType model.CheckInReminderType, data map[string]string) error {
		return nil
	}, zap.NewNop())
	err := svc.SendReminder(1, 2)

	require.NoError(t, err)
	assert.False(t, reminderRepo.skipped, "reminder should not be skipped")
	assert.True(t, reminderRepo.sent, "reminder should be sent")
}
