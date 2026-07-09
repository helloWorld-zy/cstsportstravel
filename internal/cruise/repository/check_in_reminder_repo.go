package repository

import (
	"time"

	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
)

// CheckInReminderRepository provides data access for CheckInReminder.
type CheckInReminderRepository struct {
	db *gorm.DB
}

// NewCheckInReminderRepository creates a new CheckInReminderRepository.
func NewCheckInReminderRepository(db *gorm.DB) *CheckInReminderRepository {
	return &CheckInReminderRepository{db: db}
}

// Create inserts a new check-in reminder record.
func (r *CheckInReminderRepository) Create(reminder *model.CheckInReminder) error {
	return r.db.Create(reminder).Error
}

// CreateBatch inserts multiple check-in reminder records in a single transaction.
func (r *CheckInReminderRepository) CreateBatch(reminders []model.CheckInReminder) error {
	if len(reminders) == 0 {
		return nil
	}
	return r.db.Create(&reminders).Error
}

// FindByID returns a check-in reminder by ID with tenant isolation.
func (r *CheckInReminderRepository) FindByID(tenantID, id int64) (*model.CheckInReminder, error) {
	var reminder model.CheckInReminder
	err := r.db.Where("tenant_id = ? AND id = ?", tenantID, id).First(&reminder).Error
	if err != nil {
		return nil, err
	}
	return &reminder, nil
}

// FindPendingByOrderAndType checks if a pending reminder already exists for an order and type.
func (r *CheckInReminderRepository) FindPendingByOrderAndType(tenantID, orderID int64, reminderType model.CheckInReminderType) (*model.CheckInReminder, error) {
	var reminder model.CheckInReminder
	err := r.db.Where("tenant_id = ? AND order_id = ? AND reminder_type = ? AND status = ?",
		tenantID, orderID, reminderType, model.ReminderStatusPending).
		First(&reminder).Error
	if err != nil {
		return nil, err
	}
	return &reminder, nil
}

// ListByOrder returns all reminders for an order.
func (r *CheckInReminderRepository) ListByOrder(tenantID, orderID int64) ([]model.CheckInReminder, error) {
	var reminders []model.CheckInReminder
	err := r.db.Where("tenant_id = ? AND order_id = ?", tenantID, orderID).
		Order("scheduled_at ASC").
		Find(&reminders).Error
	return reminders, err
}

// ListPendingScheduledBefore returns pending reminders scheduled before the given time.
// Used by the Asynq task to find reminders that need to be sent.
func (r *CheckInReminderRepository) ListPendingScheduledBefore(tenantID int64, before time.Time, limit int) ([]model.CheckInReminder, error) {
	var reminders []model.CheckInReminder
	query := r.db.Where("status = ? AND scheduled_at <= ?", model.ReminderStatusPending, before)
	if tenantID != 0 {
		query = query.Where("tenant_id = ?", tenantID)
	}
	err := query.Order("scheduled_at ASC").Limit(limit).Find(&reminders).Error
	return reminders, err
}

// MarkAsSent updates a reminder to sent status.
func (r *CheckInReminderRepository) MarkAsSent(tenantID, id int64) error {
	now := time.Now()
	return r.db.Model(&model.CheckInReminder{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Updates(map[string]interface{}{
			"status":  model.ReminderStatusSent,
			"sent_at": now,
		}).Error
}

// MarkAsSkipped updates a reminder to skipped status with a reason.
func (r *CheckInReminderRepository) MarkAsSkipped(tenantID, id int64, reason model.CheckInReminderSkipReason) error {
	return r.db.Model(&model.CheckInReminder{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Updates(map[string]interface{}{
			"status":      model.ReminderStatusSkipped,
			"skip_reason": reason,
		}).Error
}

// MarkAsFailed updates a reminder to failed status.
func (r *CheckInReminderRepository) MarkAsFailed(tenantID, id int64) error {
	return r.db.Model(&model.CheckInReminder{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Update("status", model.ReminderStatusFailed).Error
}

// ListBySailing returns reminders for all orders in a sailing (for admin dashboard).
func (r *CheckInReminderRepository) ListBySailing(tenantID, sailingID int64, page, pageSize int) ([]model.CheckInReminder, int64, error) {
	var reminders []model.CheckInReminder
	var total int64

	query := r.db.Table("check_in_reminder cr").
		Joins("JOIN main_order o ON o.id = cr.order_id AND o.tenant_id = cr.tenant_id").
		Where("cr.tenant_id = ? AND o.cruise_sailing_id = ?", tenantID, sailingID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	if err := query.Order("cr.created_at DESC").Offset(offset).Limit(pageSize).
		Select("cr.*").Find(&reminders).Error; err != nil {
		return nil, 0, err
	}

	return reminders, total, nil
}
