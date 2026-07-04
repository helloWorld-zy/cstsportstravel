package repository

import (
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
)

// PortOfCallRepository provides data access for PortOfCall.
type PortOfCallRepository struct {
	db *gorm.DB
}

// NewPortOfCallRepository creates a new PortOfCallRepository.
func NewPortOfCallRepository(db *gorm.DB) *PortOfCallRepository {
	return &PortOfCallRepository{db: db}
}

// Create inserts a new port of call.
func (r *PortOfCallRepository) Create(poc *model.PortOfCall) error {
	return r.db.Create(poc).Error
}

// FindByID returns a port of call by ID with tenant isolation.
func (r *PortOfCallRepository) FindByID(tenantID, id int64) (*model.PortOfCall, error) {
	var poc model.PortOfCall
	err := r.db.Where("tenant_id = ? AND id = ?", tenantID, id).First(&poc).Error
	if err != nil {
		return nil, err
	}
	return &poc, nil
}

// Update updates a port of call.
func (r *PortOfCallRepository) Update(poc *model.PortOfCall) error {
	return r.db.Save(poc).Error
}

// Delete deletes a port of call by ID.
func (r *PortOfCallRepository) Delete(tenantID, id int64) error {
	return r.db.Where("tenant_id = ? AND id = ?", tenantID, id).Delete(&model.PortOfCall{}).Error
}

// ListBySailing returns all ports of call for a sailing, ordered by port_order.
func (r *PortOfCallRepository) ListBySailing(tenantID, sailingID int64) ([]model.PortOfCall, error) {
	var ports []model.PortOfCall
	err := r.db.Where("tenant_id = ? AND sailing_id = ?", tenantID, sailingID).
		Order("port_order ASC").
		Find(&ports).Error
	return ports, err
}

// ReplaceAll deletes all ports for a sailing and inserts new ones in a transaction.
func (r *PortOfCallRepository) ReplaceAll(tenantID, sailingID int64, ports []model.PortOfCall) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Delete existing ports
		if err := tx.Where("tenant_id = ? AND sailing_id = ?", tenantID, sailingID).
			Delete(&model.PortOfCall{}).Error; err != nil {
			return err
		}
		// Insert new ports
		if len(ports) > 0 {
			if err := tx.Create(&ports).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
