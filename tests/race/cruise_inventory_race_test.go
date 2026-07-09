package race

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/cruise/model"
	cruiserepo "github.com/travel-booking/server/internal/cruise/repository"
	cruiseservice "github.com/travel-booking/server/internal/cruise/service"
)

// testCruiseInventoryRace verifies that concurrent cabin reservations never
// over-allocate inventory (R090). It runs ≥20 goroutines across 5 rounds,
// each reserving 1 cabin from a sailing/category with exactly 20 cabins.
func testCruiseInventoryRace(t *testing.T) {
	ctx := context.Background()

	// Seed a cruise line, ship, category, and sailing for this race subtest.
	lineID := seedCruiseLine(t)
	shipID := seedCruiseShip(t, lineID)
	catID := seedCabinCategory(t, shipID)
	sailingID := seedSailing(t, shipID)

	invRepo := cruiserepo.NewCabinInventoryRepository(testDB, testRedis, zap.NewNop())
	sailRepo := cruiserepo.NewSailingRepository(testDB)
	catRepo := cruiserepo.NewCabinCategoryRepository(testDB)
	svc := cruiseservice.NewCabinInventoryService(invRepo, sailRepo, catRepo, nil, testRedis, zap.NewNop())

	const totalCabins = 20
	_, err := svc.Create(tenantID, cruiseservice.CreateInventoryRequest{
		SailingID:       sailingID,
		CabinCategoryID: catID,
		TotalCount:      totalCabins,
	})
	require.NoError(t, err)

	const rounds = 5
	const concurrency = 20

	for r := 1; r <= rounds; r++ {
		t.Run(fmt.Sprintf("round_%d", r), func(t *testing.T) {
			// Reset inventory and Redis counter to a clean state for the round.
			require.NoError(t, testDB.Model(&model.CabinInventory{}).
				Where("tenant_id = ? AND sailing_id = ? AND cabin_category_id = ?", tenantID, sailingID, catID).
				Updates(map[string]interface{}{
					"sold_count":        0,
					"reserved_count":    0,
					"maintenance_count": 0,
				}).Error)
			key := fmt.Sprintf(model.RedisKeyCabinReserved, tenantID, sailingID, catID)
			require.NoError(t, testRedis.Del(ctx, key).Err())

			var successes int64
			var wg sync.WaitGroup
			for i := 0; i < concurrency; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					if _, err := svc.Reserve(ctx, tenantID, cruiseservice.ReserveRequest{
						SailingID:       sailingID,
						CabinCategoryID: catID,
						Count:           1,
					}); err == nil {
						atomic.AddInt64(&successes, 1)
					}
				}()
			}
			wg.Wait()

			require.Equal(t, int64(totalCabins), successes,
				"round %d: expected %d successful reservations, got %d", r, totalCabins, successes)

			var inv model.CabinInventory
			require.NoError(t, testDB.Where("tenant_id = ? AND sailing_id = ? AND cabin_category_id = ?",
				tenantID, sailingID, catID).First(&inv).Error)
			require.Equal(t, totalCabins, inv.ReservedCount,
				"round %d: expected reserved_count=%d, got %d", r, totalCabins, inv.ReservedCount)
			require.Equal(t, 0, inv.AvailableCount,
				"round %d: expected available_count=0, got %d", r, inv.AvailableCount)
			require.LessOrEqual(t, inv.SoldCount+inv.ReservedCount+inv.MaintenanceCount, inv.TotalCount,
				"round %d: inventory invariant violated", r)

			redisVal, err := testRedis.Get(ctx, key).Int64()
			require.NoError(t, err)
			require.Equal(t, int64(totalCabins), redisVal,
				"round %d: expected redis reserved count=%d, got %d", r, totalCabins, redisVal)
		})
	}
}

func seedCruiseLine(t *testing.T) int64 {
	line := &model.CruiseLine{
		TenantID: tenantID,
		NameCN:   "Race Line",
		NameEN:   "Race Line",
		Status:   model.CruiseLineStatusEnabled,
	}
	require.NoError(t, testDB.Create(line).Error)
	return line.ID
}

func seedCruiseShip(t *testing.T, lineID int64) int64 {
	ship := &model.CruiseShip{
		TenantID:          tenantID,
		CruiseLineID:      lineID,
		NameCN:            "Race Ship",
		NameEN:            "Race Ship",
		GrossTonnage:      100000,
		PassengerCapacity: 3000,
		CrewCount:         1000,
		CabinCount:        1500,
		MaidenYear:        2020,
		DeckCount:         14,
		Status:            model.CruiseShipStatusActive,
	}
	require.NoError(t, testDB.Create(ship).Error)
	return ship.ID
}

func seedCabinCategory(t *testing.T, shipID int64) int64 {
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
	require.NoError(t, testDB.Create(cat).Error)
	return cat.ID
}

func seedSailing(t *testing.T, shipID int64) int64 {
	sailing := &model.Sailing{
		TenantID:      tenantID,
		CruiseShipID:  shipID,
		SailingNumber: fmt.Sprintf("R%d", time.Now().UnixNano()%1e12),
		RouteName:     "Race Sailing",
		DepartureDate: time.Now().Add(30 * 24 * time.Hour),
		ReturnDate:    time.Now().Add(37 * 24 * time.Hour),
		DurationDays:  7,
		DeparturePort: "Shanghai",
		ArrivalPort:   "Shanghai",
		Status:        model.SailingStatusOnSale,
		SalesStatus:   model.SalesStatusOpen,
	}
	require.NoError(t, testDB.Create(sailing).Error)
	return sailing.ID
}
