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
	ordermodel "github.com/travel-booking/server/internal/order/model"
)

func setupSailingServiceTestDB(t *testing.T) (*gorm.DB, *miniredis.Miniredis, *redis.Client) {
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

CREATE TABLE port_of_call (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    sailing_id INTEGER NOT NULL,
    port_order INTEGER NOT NULL,
    port_name TEXT NOT NULL,
    port_code TEXT,
    country TEXT NOT NULL,
    arrival_time DATETIME NOT NULL,
    departure_time DATETIME NOT NULL,
    stay_hours REAL,
    stop_type TEXT NOT NULL,
    timezone TEXT
);

CREATE TABLE cabin_price (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    sailing_id INTEGER NOT NULL,
    cabin_category_id INTEGER NOT NULL,
    guest_ordinal INTEGER NOT NULL,
    price_cents INTEGER NOT NULL,
    tax_cents INTEGER NOT NULL DEFAULT 0,
    service_fee_cents INTEGER NOT NULL DEFAULT 0,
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

func seedActiveSailing(t *testing.T, db *gorm.DB) (tenantID, shipID, sailingID int64) {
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

	sailing := &model.Sailing{
		TenantID:      tenantID,
		CruiseShipID:  shipID,
		SailingNumber: fmt.Sprintf("SN-SQL-%d", time.Now().UnixNano()),
		RouteName:     "SQLite Route",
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

type sqliteOrderQuerier struct {
	orders []ordermodel.MainOrder
	err    error
}

func (m *sqliteOrderQuerier) FindByProductID(ctx context.Context, tenantID, productID int64) ([]ordermodel.MainOrder, error) {
	return m.orders, m.err
}

type sqliteRefundSubmitter struct {
	requests []SubmitRefundRequest
}

func (m *sqliteRefundSubmitter) SubmitRefund(tenantID int64, req SubmitRefundRequest) (*CruiseRefundRequest, error) {
	m.requests = append(m.requests, req)
	return &CruiseRefundRequest{ID: int64(len(m.requests))}, nil
}

func TestSailingService_CreateAndTransition_SQLite(t *testing.T) {
	db, _, rdb := setupSailingServiceTestDB(t)
	defer rdb.Close()

	tenantID, shipID, sailingID := seedActiveSailing(t, db)

	sailingRepo := repository.NewSailingRepository(db)
	portRepo := repository.NewPortOfCallRepository(db)
	priceRepo := repository.NewCabinPriceRepository(db)
	invRepo := repository.NewCabinInventoryRepository(db, rdb, zap.NewNop())
	shipRepo := repository.NewCruiseShipRepository(db)

	svc := NewSailingService(sailingRepo, portRepo, priceRepo, invRepo, shipRepo, nil, nil, nil, zap.NewNop())

	created, err := svc.Create(tenantID, CreateSailingRequest{
		CruiseShipID:  shipID,
		SailingNumber: fmt.Sprintf("SN-NEW-%d", time.Now().UnixNano()),
		RouteName:     "New Route",
		DepartureDate: time.Now().Add(60 * 24 * time.Hour).Format("2006-01-02"),
		ReturnDate:    time.Now().Add(67 * 24 * time.Hour).Format("2006-01-02"),
		DeparturePort: "Shanghai",
		ArrivalPort:   "Shanghai",
	})
	require.NoError(t, err)
	assert.Equal(t, model.SailingStatusPlanned, created.Status)

	require.NoError(t, svc.TransitionStatus(tenantID, created.ID, model.SailingStatusOnSale))
	got, err := svc.Get(tenantID, created.ID)
	require.NoError(t, err)
	assert.Equal(t, model.SailingStatusOnSale, got.Status)

	require.NoError(t, svc.TransitionStatus(tenantID, sailingID, model.SailingStatusCancelled))
	cancelled, err := svc.Get(tenantID, sailingID)
	require.NoError(t, err)
	assert.Equal(t, model.SailingStatusCancelled, cancelled.Status)
}

func TestSailingService_CancellationImpact_SQLite(t *testing.T) {
	db, _, rdb := setupSailingServiceTestDB(t)
	defer rdb.Close()

	tenantID, _, sailingID := seedActiveSailing(t, db)

	sailingRepo := repository.NewSailingRepository(db)
	portRepo := repository.NewPortOfCallRepository(db)
	priceRepo := repository.NewCabinPriceRepository(db)
	invRepo := repository.NewCabinInventoryRepository(db, rdb, zap.NewNop())
	shipRepo := repository.NewCruiseShipRepository(db)

	orders := []ordermodel.MainOrder{
		{ID: 1, UserID: 11, OrderStatus: ordermodel.OrderStatusPaidFull, PayableAmount: 10000},
		{ID: 2, UserID: 22, OrderStatus: ordermodel.OrderStatusPendingTravel, PayableAmount: 20000},
		{ID: 3, UserID: 33, OrderStatus: ordermodel.OrderStatusPendingPay, PayableAmount: 30000},
	}
	orderQuerier := &sqliteOrderQuerier{orders: orders}
	refundSubmitter := &sqliteRefundSubmitter{}

	var notified []int64
	notifyFunc := func(tenantID, userID, orderID int64, sailing *model.Sailing) {
		notified = append(notified, orderID)
	}

	svc := NewSailingService(sailingRepo, portRepo, priceRepo, invRepo, shipRepo, orderQuerier, refundSubmitter, notifyFunc, zap.NewNop())

	require.NoError(t, svc.TransitionStatus(tenantID, sailingID, model.SailingStatusCancelled))

	assert.Len(t, refundSubmitter.requests, 2, "only paid/travel orders should be refunded")
	assert.Equal(t, int64(1), refundSubmitter.requests[0].OrderID)
	assert.Equal(t, int64(2), refundSubmitter.requests[1].OrderID)
	assert.Len(t, notified, 2, "only refunded orders should be notified")
	assert.Contains(t, notified, int64(1))
	assert.Contains(t, notified, int64(2))
}
