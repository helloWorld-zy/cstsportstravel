package service

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/travel-booking/server/internal/cruise/model"
	"github.com/travel-booking/server/internal/cruise/repository"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupCabinRoomTestDB(t *testing.T) (*gorm.DB, func()) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.Exec(`CREATE TABLE cabin_room (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		tenant_id INTEGER NOT NULL,
		cruise_ship_id INTEGER NOT NULL,
		cabin_category_id INTEGER NOT NULL,
		room_number TEXT NOT NULL,
		deck_level INTEGER NOT NULL,
		position_fore_aft TEXT,
		position_port_starboard TEXT,
		special_attributes TEXT,
		order_id INTEGER,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`).Error)
	return db, func() {}
}

func TestCabinRoomService_AssignToOrder(t *testing.T) {
	db, cleanup := setupCabinRoomTestDB(t)
	defer cleanup()

	repo := repository.NewCabinRoomRepository(db)
	shipRepo := repository.NewCruiseShipRepository(db)
	catRepo := repository.NewCabinCategoryRepository(db)
	svc := NewCabinRoomService(repo, shipRepo, catRepo, zap.NewNop())

	room := &model.CabinRoom{
		TenantID:        1,
		CruiseShipID:    10,
		CabinCategoryID: 20,
		RoomNumber:      "1001",
		DeckLevel:       5,
	}
	require.NoError(t, repo.Create(room))

	assigned, err := svc.AssignToOrder(1, room.ID, 999)
	require.NoError(t, err)
	require.NotNil(t, assigned.OrderID)
	require.Equal(t, int64(999), *assigned.OrderID)

	_, err = svc.AssignToOrder(1, room.ID, 888)
	require.Error(t, err)

	_, err = svc.AssignToOrder(1, 99999, 777)
	require.Error(t, err)
}
