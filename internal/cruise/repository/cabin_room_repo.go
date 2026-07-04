package repository

import (
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
)

// CabinRoomFilter holds optional filter criteria for cabin room listing.
type CabinRoomFilter struct {
	CruiseShipID    *int64
	CabinCategoryID *int64
	DeckLevel       *int
	Page            int
	PageSize        int
}

// CabinRoomRepository provides data access for CabinRoom.
type CabinRoomRepository struct {
	db *gorm.DB
}

// NewCabinRoomRepository creates a new CabinRoomRepository.
func NewCabinRoomRepository(db *gorm.DB) *CabinRoomRepository {
	return &CabinRoomRepository{db: db}
}

// Create inserts a new cabin room.
func (r *CabinRoomRepository) Create(room *model.CabinRoom) error {
	return r.db.Create(room).Error
}

// FindByID returns a cabin room by ID with tenant isolation.
func (r *CabinRoomRepository) FindByID(tenantID, id int64) (*model.CabinRoom, error) {
	var room model.CabinRoom
	err := r.db.Where("tenant_id = ? AND id = ?", tenantID, id).First(&room).Error
	if err != nil {
		return nil, err
	}
	return &room, nil
}

// Update updates a cabin room.
func (r *CabinRoomRepository) Update(room *model.CabinRoom) error {
	return r.db.Save(room).Error
}

// Delete deletes a cabin room.
func (r *CabinRoomRepository) Delete(tenantID, id int64) error {
	return r.db.Where("tenant_id = ? AND id = ?", tenantID, id).Delete(&model.CabinRoom{}).Error
}

// BatchCreate inserts multiple cabin rooms in a single transaction.
func (r *CabinRoomRepository) BatchCreate(rooms []model.CabinRoom) error {
	if len(rooms) == 0 {
		return nil
	}
	return r.db.CreateInBatches(rooms, 100).Error
}

// DeleteByShip deletes all cabin rooms for a specific ship.
func (r *CabinRoomRepository) DeleteByShip(tenantID, shipID int64) error {
	return r.db.Where("tenant_id = ? AND cruise_ship_id = ?", tenantID, shipID).
		Delete(&model.CabinRoom{}).Error
}

// List returns a paginated list of cabin rooms with optional filters.
func (r *CabinRoomRepository) List(tenantID int64, filter CabinRoomFilter) ([]model.CabinRoom, int64, error) {
	var rooms []model.CabinRoom
	var total int64

	query := r.db.Where("tenant_id = ?", tenantID)

	if filter.CruiseShipID != nil {
		query = query.Where("cruise_ship_id = ?", *filter.CruiseShipID)
	}
	if filter.CabinCategoryID != nil {
		query = query.Where("cabin_category_id = ?", *filter.CabinCategoryID)
	}
	if filter.DeckLevel != nil {
		query = query.Where("deck_level = ?", *filter.DeckLevel)
	}

	if err := query.Model(&model.CabinRoom{}).Count(&total).Error; err != nil {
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
	if err := query.Order("deck_level ASC, room_number ASC").Offset(offset).Limit(pageSize).Find(&rooms).Error; err != nil {
		return nil, 0, err
	}

	return rooms, total, nil
}
