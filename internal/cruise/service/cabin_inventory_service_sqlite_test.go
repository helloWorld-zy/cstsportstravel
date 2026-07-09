package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
	"github.com/travel-booking/server/internal/cruise/repository"
)

func setupCabinInventoryTestDB(t *testing.T) (*gorm.DB, *miniredis.Miniredis, *redis.Client) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	schema := `
CREATE TABLE cruise_ship (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    cruise_line_id INTEGER NOT NULL,
    name_cn TEXT NOT NULL,
    name_en TEXT NOT NULL,
    gross_tonnage INTEGER NOT NULL,
    passenger_capacity INTEGER NOT NULL,
    crew_count INTEGER NOT NULL,
    cabin_count INTEGER NOT NULL,
    maiden_year INTEGER NOT NULL,
    deck_count INTEGER NOT NULL,
    length_meters REAL,
    speed_knots REAL,
    port_of_registry TEXT,
    status TEXT NOT NULL DEFAULT 'active',
    need_online_checkin INTEGER NOT NULL DEFAULT 0,
    need_manual_ticket INTEGER NOT NULL DEFAULT 0,
    hero_media TEXT,
    company_background TEXT,
    highlights TEXT,
    promo_headline TEXT,
    promo_subheadline TEXT,
    deck_plan_url TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE cabin_category (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    cruise_ship_id INTEGER NOT NULL,
    code TEXT NOT NULL,
    sub_type_code TEXT,
    sub_type_name_cn TEXT,
    sub_type_name_en TEXT,
    name_cn TEXT NOT NULL,
    name_en TEXT NOT NULL,
    min_area_sqm REAL NOT NULL,
    max_area_sqm REAL NOT NULL,
    has_balcony INTEGER NOT NULL DEFAULT 0,
    balcony_area_sqm REAL,
    has_obstruction INTEGER,
    obstruction_type TEXT,
    max_occupancy INTEGER NOT NULL,
    bed_config TEXT NOT NULL,
    facilities TEXT NOT NULL,
    view_type TEXT NOT NULL,
    is_accessible INTEGER,
    price_modifier REAL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE sailing (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    cruise_ship_id INTEGER NOT NULL,
    sailing_number TEXT NOT NULL,
    route_name TEXT NOT NULL,
    departure_date DATETIME NOT NULL,
    return_date DATETIME NOT NULL,
    duration_days INTEGER NOT NULL,
    departure_port TEXT NOT NULL,
    arrival_port TEXT NOT NULL,
    route_map_url TEXT,
    min_price_cents INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'planned',
    sales_status TEXT NOT NULL DEFAULT 'open',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE cabin_inventory (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    sailing_id INTEGER NOT NULL,
    cabin_category_id INTEGER NOT NULL,
    total_count INTEGER NOT NULL,
    sold_count INTEGER NOT NULL DEFAULT 0,
    reserved_count INTEGER NOT NULL DEFAULT 0,
    maintenance_count INTEGER NOT NULL DEFAULT 0,
    available_count INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TRIGGER IF NOT EXISTS trg_cabin_inventory_available_insert
AFTER INSERT ON cabin_inventory
FOR EACH ROW
BEGIN
    UPDATE cabin_inventory
    SET available_count = NEW.total_count - NEW.sold_count - NEW.reserved_count - NEW.maintenance_count
    WHERE id = NEW.id;
END;
CREATE TRIGGER IF NOT EXISTS trg_cabin_inventory_available_update
AFTER UPDATE ON cabin_inventory
FOR EACH ROW
BEGIN
    UPDATE cabin_inventory
    SET available_count = NEW.total_count - NEW.sold_count - NEW.reserved_count - NEW.maintenance_count
    WHERE id = NEW.id;
END;
`
	require.NoError(t, db.Exec(schema).Error)

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	return db, mr, rdb
}

func seedShipSailingCategory(t *testing.T, db *gorm.DB) (tenantID, shipID, sailingID, categoryID int64) {
	tenantID = 1
	ship := &model.CruiseShip{
		TenantID:          tenantID,
		CruiseLineID:      1,
		NameCN:            "Test Ship",
		NameEN:            "Test Ship",
		GrossTonnage:      100000,
		PassengerCapacity: 3000,
		CrewCount:         1000,
		CabinCount:        1500,
		MaidenYear:        2020,
		DeckCount:         14,
		Status:            model.CruiseShipStatusActive,
	}
	require.NoError(t, db.Create(ship).Error)
	shipID = ship.ID

	cat := &model.CabinCategory{
		TenantID:     tenantID,
		CruiseShipID: shipID,
		Code:         "BAL",
		NameCN:       "阳台房",
		NameEN:       "Balcony",
		MinAreaSQM:   18.0,
		MaxAreaSQM:   22.0,
		HasBalcony:   true,
		MaxOccupancy: 4,
		BedConfig:    []byte(`{"type":"twin","count":2}`),
		Facilities:   []byte(`[]`),
		ViewType:     model.ViewTypeBalcony,
	}
	require.NoError(t, db.Create(cat).Error)
	categoryID = cat.ID

	sailing := &model.Sailing{
		TenantID:      tenantID,
		CruiseShipID:  shipID,
		SailingNumber: fmt.Sprintf("SN-%d", time.Now().UnixNano()),
		RouteName:     "Test Route",
		DepartureDate: time.Now().Add(30 * 24 * time.Hour),
		ReturnDate:    time.Now().Add(37 * 24 * time.Hour),
		DurationDays:  7,
		DeparturePort: "Shanghai",
		ArrivalPort:   "Shanghai",
		Status:        model.SailingStatusOnSale,
		SalesStatus:   model.SalesStatusOpen,
	}
	require.NoError(t, db.Create(sailing).Error)
	sailingID = sailing.ID

	return
}

func TestCabinInventoryService_CreateAndGet_SQLite(t *testing.T) {
	db, _, rdb := setupCabinInventoryTestDB(t)
	defer rdb.Close()

	tenantID, _, sailingID, categoryID := seedShipSailingCategory(t, db)

	sailRepo := repository.NewSailingRepository(db)
	catRepo := repository.NewCabinCategoryRepository(db)
	invRepo := repository.NewCabinInventoryRepository(db, rdb, zap.NewNop())
	svc := NewCabinInventoryService(invRepo, sailRepo, catRepo, nil, rdb, zap.NewNop())

	created, err := svc.Create(tenantID, CreateInventoryRequest{
		SailingID:       sailingID,
		CabinCategoryID: categoryID,
		TotalCount:      10,
	})
	require.NoError(t, err)
	assert.Equal(t, 10, created.TotalCount)
	assert.Equal(t, 0, created.SoldCount)
	assert.Equal(t, 0, created.ReservedCount)

	got, err := svc.Get(tenantID, sailingID, categoryID)
	require.NoError(t, err)
	assert.Equal(t, created.ID, got.ID)
	assert.Equal(t, 10, got.AvailableCount)
}

func TestCabinInventoryService_ReserveAndRelease_SQLite(t *testing.T) {
	db, _, rdb := setupCabinInventoryTestDB(t)
	defer rdb.Close()

	tenantID, _, sailingID, categoryID := seedShipSailingCategory(t, db)

	sailRepo := repository.NewSailingRepository(db)
	catRepo := repository.NewCabinCategoryRepository(db)
	invRepo := repository.NewCabinInventoryRepository(db, rdb, zap.NewNop())
	svc := NewCabinInventoryService(invRepo, sailRepo, catRepo, nil, rdb, zap.NewNop())

	_, err := svc.Create(tenantID, CreateInventoryRequest{
		SailingID:       sailingID,
		CabinCategoryID: categoryID,
		TotalCount:      5,
	})
	require.NoError(t, err)

	ctx := context.Background()
	_, err = svc.Reserve(ctx, tenantID, ReserveRequest{
		SailingID:       sailingID,
		CabinCategoryID: categoryID,
		Count:           3,
	})
	require.NoError(t, err)

	inv, err := svc.Get(tenantID, sailingID, categoryID)
	require.NoError(t, err)
	assert.Equal(t, 3, inv.ReservedCount)
	assert.Equal(t, 2, inv.AvailableCount)

	require.NoError(t, svc.Release(ctx, tenantID, sailingID, categoryID, 2))

	inv, err = svc.Get(tenantID, sailingID, categoryID)
	require.NoError(t, err)
	assert.Equal(t, 1, inv.ReservedCount)
	assert.Equal(t, 4, inv.AvailableCount)
}

func TestCabinInventoryService_ReserveInsufficient_SQLite(t *testing.T) {
	db, _, rdb := setupCabinInventoryTestDB(t)
	defer rdb.Close()

	tenantID, _, sailingID, categoryID := seedShipSailingCategory(t, db)

	sailRepo := repository.NewSailingRepository(db)
	catRepo := repository.NewCabinCategoryRepository(db)
	invRepo := repository.NewCabinInventoryRepository(db, rdb, zap.NewNop())
	svc := NewCabinInventoryService(invRepo, sailRepo, catRepo, nil, rdb, zap.NewNop())

	_, err := svc.Create(tenantID, CreateInventoryRequest{
		SailingID:       sailingID,
		CabinCategoryID: categoryID,
		TotalCount:      2,
	})
	require.NoError(t, err)

	_, err = svc.Reserve(context.Background(), tenantID, ReserveRequest{
		SailingID:       sailingID,
		CabinCategoryID: categoryID,
		Count:           5,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "insufficient inventory")
}

func TestCabinInventoryService_ConfirmSale_SQLite(t *testing.T) {
	db, _, rdb := setupCabinInventoryTestDB(t)
	defer rdb.Close()

	tenantID, _, sailingID, categoryID := seedShipSailingCategory(t, db)

	sailRepo := repository.NewSailingRepository(db)
	catRepo := repository.NewCabinCategoryRepository(db)
	invRepo := repository.NewCabinInventoryRepository(db, rdb, zap.NewNop())
	svc := NewCabinInventoryService(invRepo, sailRepo, catRepo, nil, rdb, zap.NewNop())

	_, err := svc.Create(tenantID, CreateInventoryRequest{
		SailingID:       sailingID,
		CabinCategoryID: categoryID,
		TotalCount:      5,
	})
	require.NoError(t, err)

	ctx := context.Background()
	_, err = svc.Reserve(ctx, tenantID, ReserveRequest{
		SailingID:       sailingID,
		CabinCategoryID: categoryID,
		Count:           3,
	})
	require.NoError(t, err)

	require.NoError(t, svc.ConfirmSale(tenantID, sailingID, categoryID, 3))

	inv, err := svc.Get(tenantID, sailingID, categoryID)
	require.NoError(t, err)
	assert.Equal(t, 0, inv.ReservedCount)
	assert.Equal(t, 3, inv.SoldCount)
	assert.Equal(t, 2, inv.AvailableCount)
}
