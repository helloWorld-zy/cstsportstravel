package model

import "time"

// CheckInDocument represents a check-in process instruction document uploaded per cruise ship.
// Documents are versioned: uploading a new version marks it as is_current=true and
// sets the previous current version to is_current=false. Historical versions are retained
// for 90 days.
type CheckInDocument struct {
	ID           int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID     int64     `gorm:"column:tenant_id;not null;index:idx_checkin_doc_tenant_ship" json:"tenant_id"`
	CruiseShipID int64     `gorm:"column:cruise_ship_id;not null;index:idx_checkin_doc_tenant_ship" json:"cruise_ship_id"`
	FileURL      string    `gorm:"column:file_url;size:500;not null" json:"file_url"`
	FileSizeBytes int64    `gorm:"column:file_size_bytes;not null" json:"file_size_bytes"`
	Version      int       `gorm:"column:version;not null" json:"version"`
	IsCurrent    bool      `gorm:"column:is_current;not null;default:true;index:idx_checkin_doc_tenant_ship" json:"is_current"`
	UploadedBy   int64     `gorm:"column:uploaded_by;not null" json:"uploaded_by"`
	CreatedAt    time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
}

// TableName overrides the table name.
func (CheckInDocument) TableName() string {
	return "check_in_document"
}
