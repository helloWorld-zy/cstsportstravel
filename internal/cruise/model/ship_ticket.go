package model

import "time"

// ShipTicket represents a passenger's boarding ticket PDF associated with an order.
// Supports versioning: re-uploading overwrites the current version and increments the version number.
// DownloadTime is set when the passenger downloads the ticket, used by skip logic for reminders.
type ShipTicket struct {
	ID            int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID      int64      `gorm:"column:tenant_id;not null;index:idx_ship_ticket_tenant_order" json:"tenant_id"`
	OrderID       int64      `gorm:"column:order_id;not null;index:idx_ship_ticket_tenant_order" json:"order_id"`
	CabinRoomID   *int64     `gorm:"column:cabin_room_id" json:"cabin_room_id,omitempty"`
	FileURL       string     `gorm:"column:file_url;size:500;not null" json:"file_url"`
	FileSizeBytes int64      `gorm:"column:file_size_bytes;not null" json:"file_size_bytes"`
	Version       int        `gorm:"column:version;not null" json:"version"`
	IsCurrent     bool       `gorm:"column:is_current;not null;default:true;index:idx_ship_ticket_tenant_order" json:"is_current"`
	DownloadTime  *time.Time `gorm:"column:download_time" json:"download_time,omitempty"`
	UploadedBy    int64      `gorm:"column:uploaded_by;not null" json:"uploaded_by"`
	CreatedAt     time.Time  `gorm:"column:created_at;not null;default:now()" json:"created_at"`
}

// TableName overrides the table name.
func (ShipTicket) TableName() string {
	return "ship_ticket"
}

// IsDownloaded returns true if the ticket has been downloaded by the passenger.
func (t *ShipTicket) IsDownloaded() bool {
	return t.DownloadTime != nil
}
