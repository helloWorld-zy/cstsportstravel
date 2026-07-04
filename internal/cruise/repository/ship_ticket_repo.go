package repository

import (
	"time"

	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
)

// ShipTicketFilter holds optional filter criteria for ticket listing.
type ShipTicketFilter struct {
	SailingID *int64
	OrderID   *int64
	Page      int
	PageSize  int
}

// ShipTicketRepository provides data access for ShipTicket.
type ShipTicketRepository struct {
	db *gorm.DB
}

// NewShipTicketRepository creates a new ShipTicketRepository.
func NewShipTicketRepository(db *gorm.DB) *ShipTicketRepository {
	return &ShipTicketRepository{db: db}
}

// Create inserts a new ship ticket.
func (r *ShipTicketRepository) Create(ticket *model.ShipTicket) error {
	return r.db.Create(ticket).Error
}

// FindByID returns a ship ticket by ID with tenant isolation.
func (r *ShipTicketRepository) FindByID(tenantID, id int64) (*model.ShipTicket, error) {
	var ticket model.ShipTicket
	err := r.db.Where("tenant_id = ? AND id = ?", tenantID, id).First(&ticket).Error
	if err != nil {
		return nil, err
	}
	return &ticket, nil
}

// FindCurrentByOrderID returns the current version ticket for an order.
func (r *ShipTicketRepository) FindCurrentByOrderID(tenantID, orderID int64) (*model.ShipTicket, error) {
	var ticket model.ShipTicket
	err := r.db.Where("tenant_id = ? AND order_id = ? AND is_current = true", tenantID, orderID).
		First(&ticket).Error
	if err != nil {
		return nil, err
	}
	return &ticket, nil
}

// MarkOldVersionsNotCurrent sets is_current=false for all current tickets of an order.
func (r *ShipTicketRepository) MarkOldVersionsNotCurrent(tenantID, orderID int64) error {
	return r.db.Model(&model.ShipTicket{}).
		Where("tenant_id = ? AND order_id = ? AND is_current = true", tenantID, orderID).
		Update("is_current", false).Error
}

// GetNextVersion returns the next version number for an order's tickets.
func (r *ShipTicketRepository) GetNextVersion(tenantID, orderID int64) (int, error) {
	var maxVersion int
	err := r.db.Model(&model.ShipTicket{}).
		Where("tenant_id = ? AND order_id = ?", tenantID, orderID).
		Select("COALESCE(MAX(version), 0)").
		Scan(&maxVersion).Error
	return maxVersion + 1, err
}

// RecordDownload sets the download_time for the current ticket of an order.
func (r *ShipTicketRepository) RecordDownload(tenantID, orderID int64) error {
	now := time.Now()
	return r.db.Model(&model.ShipTicket{}).
		Where("tenant_id = ? AND order_id = ? AND is_current = true AND download_time IS NULL", tenantID, orderID).
		Update("download_time", now).Error
}

// HasDownloadedTicket returns true if the order's current ticket has been downloaded.
func (r *ShipTicketRepository) HasDownloadedTicket(tenantID, orderID int64) (bool, error) {
	var count int64
	err := r.db.Model(&model.ShipTicket{}).
		Where("tenant_id = ? AND order_id = ? AND is_current = true AND download_time IS NOT NULL", tenantID, orderID).
		Count(&count).Error
	return count > 0, err
}

// List returns a paginated list of current ship tickets.
func (r *ShipTicketRepository) List(tenantID int64, filter ShipTicketFilter) ([]model.ShipTicket, int64, error) {
	var tickets []model.ShipTicket
	var total int64

	query := r.db.Where("tenant_id = ? AND is_current = true", tenantID)

	if filter.OrderID != nil {
		query = query.Where("order_id = ?", *filter.OrderID)
	}

	if err := query.Model(&model.ShipTicket{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&tickets).Error; err != nil {
		return nil, 0, err
	}

	return tickets, total, nil
}

// ListPendingBySailing returns orders that have cabin assigned but no ticket uploaded yet.
// Joins with cabin_room to find orders with assigned rooms for a given sailing.
func (r *ShipTicketRepository) ListPendingBySailing(tenantID, sailingID int64) ([]int64, error) {
	var orderIDs []int64
	// Find orders with assigned cabin rooms but no current ticket
	err := r.db.Raw(`
		SELECT DISTINCT cr.order_id
		FROM cabin_room cr
		JOIN cabin_category cc ON cr.cabin_category_id = cc.id AND cc.tenant_id = cr.tenant_id
		JOIN sailing s ON s.cruise_ship_id = cc.cruise_ship_id AND s.tenant_id = cr.tenant_id
		WHERE cr.tenant_id = ? AND s.id = ? AND cr.order_id IS NOT NULL
		AND NOT EXISTS (
			SELECT 1 FROM ship_ticket st
			WHERE st.tenant_id = cr.tenant_id AND st.order_id = cr.order_id AND st.is_current = true
		)
	`, tenantID, sailingID).Scan(&orderIDs).Error
	return orderIDs, err
}
