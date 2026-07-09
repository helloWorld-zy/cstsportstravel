package race

import (
	"context"
	"fmt"
	"log"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	marketinghandler "github.com/travel-booking/server/internal/marketing/handler"
	marketingdomain "github.com/travel-booking/server/internal/marketing/domain"
	marketingrepo "github.com/travel-booking/server/internal/marketing/repository"
	productmodel "github.com/travel-booking/server/internal/product/model"
	productservice "github.com/travel-booking/server/internal/product/service"
	sharedmw "github.com/travel-booking/server/internal/shared/middleware"
	suppliermodel "github.com/travel-booking/server/internal/supplier/model"
	supplierrepo "github.com/travel-booking/server/internal/supplier/repository"
	supplierservice "github.com/travel-booking/server/internal/supplier/service"
	userrepo "github.com/travel-booking/server/internal/user/repository"
	usermodel "github.com/travel-booking/server/internal/user/model"
)

const (
	raceDBName   = "travel_booking_race"
	superUser    = "postgres"
	superPass    = "postgres"
	superHost    = "127.0.0.1"
	superPort    = "5434"
	appUser      = "travel_booking_app"
	appPass      = "ChangeMeInProduction!"
	tenantID     = int64(1)
	userID       = int64(1)
	deviceID     = "race-device-1"
	rounds       = 5
	concurrency  = 20
)

var (
	testDB    *gorm.DB
	testRedis *redis.Client
	testCtx   = context.Background()
)

func TestMain(m *testing.M) {
	superDSN := fmt.Sprintf("postgres://%s:%s@%s:%s/postgres?sslmode=disable", superUser, superPass, superHost, superPort)

	// Connect as superuser to the maintenance database.
	superConn, err := pgx.Connect(testCtx, superDSN)
	if err != nil {
		log.Fatalf("connect as superuser: %v", err)
	}
	defer superConn.Close(testCtx)

	// Drop and recreate the scratch database.
	if _, err := superConn.Exec(testCtx, fmt.Sprintf("DROP DATABASE IF EXISTS %s", raceDBName)); err != nil {
		log.Fatalf("drop race db: %v", err)
	}
	if _, err := superConn.Exec(testCtx, fmt.Sprintf("CREATE DATABASE %s", raceDBName)); err != nil {
		log.Fatalf("create race db: %v", err)
	}

	// Run migrations with the real golang-migrate CLI.
	migrateDSN := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", superUser, superPass, superHost, superPort, raceDBName)
	if err := runMigrations(migrateDSN); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	// Connect to the scratch DB to run the role script and set tenant default.
	raceDSN := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", superUser, superPass, superHost, superPort, raceDBName)
	raceConn, err := pgx.Connect(testCtx, raceDSN)
	if err != nil {
		log.Fatalf("connect to race db: %v", err)
	}
	defer raceConn.Close(testCtx)

	_, thisFile, _, _ := runtime.Caller(0)
	roleSQLPath := filepath.Join(filepath.Dir(thisFile), "..", "..", "deploy", "scripts", "create_app_role.sql")
	roleSQLPath, err = filepath.Abs(roleSQLPath)
	if err != nil {
		log.Fatalf("resolve create_app_role.sql: %v", err)
	}
	roleSQL, err := os.ReadFile(roleSQLPath)
	if err != nil {
		log.Fatalf("read create_app_role.sql: %v", err)
	}
	if _, err := raceConn.Exec(testCtx, string(roleSQL)); err != nil {
		log.Fatalf("create app role: %v", err)
	}

	// Set a connection-level default for the RLS tenant variable so the app role
	// can read/write tenant-scoped rows in these tests without relying on the
	// request middleware (which is not on the call path of the units under test).
	if _, err := raceConn.Exec(testCtx, fmt.Sprintf("ALTER DATABASE %s SET app.current_tenant = '1'", raceDBName)); err != nil {
		log.Fatalf("set default tenant: %v", err)
	}

	// Open the GORM connection as the NOBYPASSRLS application role.
	appDSN := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", appUser, appPass, superHost, superPort, raceDBName)
	testDB, err = gorm.Open(postgres.Open(appDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("open gorm as app role: %v", err)
	}

	// Open Redis.
	testRedis = redis.NewClient(&redis.Options{Addr: "127.0.0.1:6379"})
	if err := testRedis.Ping(testCtx).Err(); err != nil {
		log.Fatalf("ping redis: %v", err)
	}

	// Seed the base rows shared by the subtests.
	seedBase()

	code := m.Run()

	// Cleanup.
	sqlDB, _ := testDB.DB()
	_ = sqlDB.Close()
	testRedis.Close()
	if _, err := superConn.Exec(testCtx, fmt.Sprintf("DROP DATABASE IF EXISTS %s", raceDBName)); err != nil {
		log.Printf("cleanup: drop race db: %v", err)
	}

	os.Exit(code)
}

func runMigrations(dsn string) error {
	migrateBin, err := exec.LookPath("migrate")
	if err != nil {
		home, herr := os.UserHomeDir()
		if herr != nil {
			return fmt.Errorf("find home dir: %w", herr)
		}
		migrateBin = filepath.Join(home, "go", "bin", "migrate")
	}
	// The test may be run from the tests/race directory; resolve migrations
	// relative to this source file's location (project root / migrations).
	_, thisFile, _, _ := runtime.Caller(0)
	migrationDir := filepath.Join(filepath.Dir(thisFile), "..", "..", "migrations")
	migrationDir, err = filepath.Abs(migrationDir)
	if err != nil {
		return fmt.Errorf("resolve migrations dir: %w", err)
	}
	cmd := exec.Command(migrateBin, "-path", filepath.ToSlash(migrationDir), "-database", dsn, "up")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func seedBase() {
	// Tenant is not required for foreign keys, but keeps the dataset realistic.
	type Tenant struct {
		ID           int64     `gorm:"primaryKey"`
		Name         string    `gorm:"column:name;not null"`
		Code         string    `gorm:"column:code;not null;unique"`
		ContactName  string    `gorm:"column:contact_name;not null"`
		ContactPhone string    `gorm:"column:contact_phone;not null"`
		PlanType     string    `gorm:"column:plan_type;not null"`
		EffectiveFrom time.Time `gorm:"column:effective_from;not null"`
		Status       string    `gorm:"column:status;not null"`
	}
	if err := testDB.Exec(`INSERT INTO tenant (id, name, code, contact_name, contact_phone, plan_type, effective_from, status)
		VALUES (1, 'Race Tenant', 'race-tenant', 'Admin', '13800000000', 'enterprise', CURRENT_DATE, 'active')
		ON CONFLICT (id) DO NOTHING`).Error; err != nil {
		log.Fatalf("seed tenant: %v", err)
	}

	// User account.
	if err := testDB.Exec(`INSERT INTO user_account (id, phone, phone_hash, nickname, status)
		VALUES (1, '13800138000', 'user-phone-hash', 'Race User', 'active')
		ON CONFLICT (id) DO NOTHING`).Error; err != nil {
		log.Fatalf("seed user: %v", err)
	}

	// Product category (GORM model lacks TenantID, so use raw SQL).
	if err := testDB.Exec(`INSERT INTO category (code, name, tenant_id, status) VALUES ('RACE-TOUR', 'Race Tour', ?, 'active')`, tenantID).Error; err != nil {
		log.Fatalf("seed category: %v", err)
	}
	var cat productmodel.Category
	if err := testDB.Where("code = ?", "RACE-TOUR").First(&cat).Error; err != nil {
		log.Fatalf("lookup seeded category: %v", err)
	}

	// Product.
	prod := &productmodel.Product{
		TenantID:          tenantID,
		ProductNo:         "RACE-PROD-001",
		ProductName:       "Race Product",
		CategoryID:        cat.ID,
		ProductType:       productmodel.ProductTypeGroupTour,
		OriginCity:        "Beijing",
		DestinationCities: []byte(`["Shanghai"]`),
		Days:              2,
		Nights:            1,
		Status:            productmodel.ProductStatusApproved,
	}
	if err := testDB.Create(prod).Error; err != nil {
		log.Fatalf("seed product: %v", err)
	}

	// Supplier.
	sup := &suppliermodel.Supplier{
		TenantID:               tenantID,
		SupplierNo:             "RACE-SUP-001",
		CompanyName:            "Race Supplier",
		UnifiedSocialCreditCode: "91110000RACE0001X1",
		RegisteredAddress:      "Race Address",
		BusinessLicenseURL:     "https://example.com/license.pdf",
		LegalPersonName:        "Race Legal",
		LegalPersonIDCard:      "encrypted-idcard",
		BusinessScope:          "Travel",
		ContactName:            "Race Contact",
		ContactPhone:           "13800138001",
		ApplicationNo:          "RACE-APP-001",
		Status:                 suppliermodel.SupplierStatusActive,
	}
	if err := testDB.Create(sup).Error; err != nil {
		log.Fatalf("seed supplier: %v", err)
	}

	// Supplier balance.
	bal := &suppliermodel.SupplierBalance{
		TenantID:        tenantID,
		SupplierID:      sup.ID,
		AvailableAmount: 1000,
	}
	if err := testDB.Create(bal).Error; err != nil {
		log.Fatalf("seed balance: %v", err)
	}

	_ = prod
	_ = sup
}

// couponRepo helper used by the coupon subtest.
var (
	baseProductID  int64
	baseSupplierID int64
)

func init() {
	// Lazy load base IDs after seedBase runs; seedBase uses testDB which is set in TestMain.
}

func getBaseIDs() (int64, int64) {
	if baseProductID != 0 && baseSupplierID != 0 {
		return baseProductID, baseSupplierID
	}
	var prod productmodel.Product
	if err := testDB.Where("product_no = ?", "RACE-PROD-001").First(&prod).Error; err != nil {
		log.Fatalf("lookup base product: %v", err)
	}
	var sup suppliermodel.Supplier
	if err := testDB.Where("supplier_no = ?", "RACE-SUP-001").First(&sup).Error; err != nil {
		log.Fatalf("lookup base supplier: %v", err)
	}
	baseProductID = prod.ID
	baseSupplierID = sup.ID
	return baseProductID, baseSupplierID
}

func TestConcurrency(t *testing.T) {
	t.Run("CouponPerUserLimit", testCouponPerUserLimit)
	t.Run("TravellerTwentyLimit", testTravellerTwentyLimit)
	t.Run("InventoryLockStock", testInventoryLockStock)
	t.Run("SupplierWithdrawalIntegrity", testSupplierWithdrawalIntegrity)
	t.Run("CruiseInventoryReservation", testCruiseInventoryRace)
}

// A. Coupon per-user / per-device limit: exactly one success per round.
func testCouponPerUserLimit(t *testing.T) {
	couponRepo := marketingrepo.NewCouponRepository(testDB)
	claimRepo := marketingrepo.NewCouponClaimRepository(testDB)
	handler := marketinghandler.NewCouponDistributionHandler(couponRepo, claimRepo, testDB, testRedis, zap.NewNop())

	for r := 1; r <= rounds; r++ {
		t.Run(fmt.Sprintf("round_%d", r), func(t *testing.T) {
			// Clean any leftover coupon data from previous rounds.
			_ = testDB.Where("tenant_id = ?", tenantID).Delete(&marketingdomain.CouponClaim{}).Error
			_ = testDB.Where("tenant_id = ?", tenantID).Delete(&marketingdomain.Coupon{}).Error
			_ = testRedis.Del(testCtx,
				fmt.Sprintf("tenant:%d:coupon:*:user:%d:claims", tenantID, userID),
				fmt.Sprintf("tenant:%d:coupon:*:device:%s:claims", tenantID, deviceID),
			).Err()
			// Also flush any matching pattern.
			_ = deleteKeysByPattern(fmt.Sprintf("tenant:%d:coupon:*:user:%d:claims", tenantID, userID))
			_ = deleteKeysByPattern(fmt.Sprintf("tenant:%d:coupon:*:device:%s:claims", tenantID, deviceID))

			limit := 1
			validDays := 7
			coupon := &marketingdomain.Coupon{
				TenantID:        tenantID,
				CouponName:      fmt.Sprintf("Race Coupon R%d", r),
				CouponType:      marketingdomain.CouponTypeCash,
				DiscountAmount:  100,
				TotalStock:      100,
				ClaimedCount:    0,
				PerUserLimit:    1,
				PerDeviceLimit:  &limit,
				ValidityType:    marketingdomain.ValidityTypeRelative,
				ValidDays:       &validDays,
				ApplicableScope: marketingdomain.ApplicableScopeAll,
				Status:          marketingdomain.CouponStatusActive,
				CreatedBy:       userID,
			}
			if err := couponRepo.Create(coupon); err != nil {
				t.Fatalf("seed coupon: %v", err)
			}

			var successes int64
			var wg sync.WaitGroup
			for i := 0; i < concurrency; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()

					w := httptest.NewRecorder()
					c, _ := gin.CreateTestContext(w)
					c.Request = httptest.NewRequest("POST", fmt.Sprintf("/api/v2/coupons/%d/claim", coupon.ID), nil)
					c.Request.Header.Set("X-Device-ID", deviceID)
					c.Params = gin.Params{{Key: "id", Value: strconv.FormatInt(coupon.ID, 10)}}
					c.Set(sharedmw.ContextKeyTenantID, tenantID)
					c.Set(sharedmw.ContextKeyUserID, userID)

					handler.ClaimCoupon(c)
					if w.Code == 200 {
						atomic.AddInt64(&successes, 1)
					}
				}()
			}
			wg.Wait()

			if successes != 1 {
				t.Fatalf("round %d: expected 1 success, got %d", r, successes)
			}

			fresh, err := couponRepo.FindByID(tenantID, coupon.ID)
			if err != nil {
				t.Fatalf("reload coupon: %v", err)
			}
			if fresh.ClaimedCount != 1 {
				t.Fatalf("round %d: expected claimed_count=1, got %d", r, fresh.ClaimedCount)
			}
		})
	}
}

// B. Frequent traveller 20-person limit.
func testTravellerTwentyLimit(t *testing.T) {
	repo := userrepo.NewTravellerRepository(testDB)

	for r := 1; r <= rounds; r++ {
		t.Run(fmt.Sprintf("round_%d", r), func(t *testing.T) {
			if err := testDB.Where("user_id = ?", userID).Delete(&usermodel.FrequentTraveller{}).Error; err != nil {
				t.Fatalf("clear travellers: %v", err)
			}

			var successes int64
			var limitErrors int64
			var wg sync.WaitGroup
			for i := 0; i < concurrency; i++ {
				wg.Add(1)
				go func(idx int) {
					defer wg.Done()
					tr := &usermodel.FrequentTraveller{
						UserID:   userID,
						RealName: "Race Traveller",
						IDCardNo: fmt.Sprintf("ID-%d", idx),
					}
					err := repo.CreateWithLimit(tr, 20)
					if err == nil {
						atomic.AddInt64(&successes, 1)
					} else if err == userrepo.ErrTravellerLimitReached {
						atomic.AddInt64(&limitErrors, 1)
					} else {
						t.Errorf("unexpected error: %v", err)
					}
				}(i)
			}
			wg.Wait()

			count, err := repo.CountByUserID(userID)
			if err != nil {
				t.Fatalf("count travellers: %v", err)
			}
			if count != 20 {
				t.Fatalf("round %d: expected 20 travellers, got %d", r, count)
			}
			if successes+limitErrors != int64(concurrency) {
				t.Fatalf("round %d: successes+limitErrors=%d, expected %d", r, successes+limitErrors, concurrency)
			}
			if limitErrors != int64(concurrency)-successes {
				t.Fatalf("round %d: limitErrors=%d, expected %d", r, limitErrors, int64(concurrency)-successes)
			}
		})
	}
}

// C. Product inventory reservation.
func testInventoryLockStock(t *testing.T) {
	prodID, _ := getBaseIDs()
	svc := productservice.NewInventoryService(testDB, testRedis, zap.NewNop())

	for r := 1; r <= rounds; r++ {
		t.Run(fmt.Sprintf("round_%d", r), func(t *testing.T) {
			// Clean previous departures for this product and the Redis stock key.
			_ = testDB.Where("product_id = ?", prodID).Delete(&productmodel.DepartureDate{}).Error

			dep := &productmodel.DepartureDate{
				ProductID:     prodID,
				DepartureDate: time.Now().Add(7 * 24 * time.Hour),
				ReturnDate:    time.Now().Add(8 * 24 * time.Hour),
				AdultPrice:    10000,
				ChildPrice:    8000,
				TotalStock:    20,
				SoldCount:     0,
				LockedCount:   0,
				CutoffDays:    0,
				Status:        productmodel.DepartureStatusOpen,
			}
			if err := testDB.Create(dep).Error; err != nil {
				t.Fatalf("seed departure: %v", err)
			}

			// Avoid a race on the initial Redis sync by populating the counter up front.
			if err := svc.InitRedisStock(testCtx, dep.ID); err != nil {
				t.Fatalf("init redis stock: %v", err)
			}
			// Remove the key at the end of the round regardless of test outcome.
			defer func(id int64) {
				_ = testRedis.Del(testCtx, fmt.Sprintf("stock:departure:%d", id)).Err()
			}(dep.ID)

			var successes int64
			var wg sync.WaitGroup
			for i := 0; i < concurrency; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					if err := svc.LockStock(testCtx, dep.ID, 1); err == nil {
						atomic.AddInt64(&successes, 1)
					}
				}()
			}
			wg.Wait()

			if successes != 20 {
				t.Fatalf("round %d: expected 20 LockStock successes, got %d", r, successes)
			}

			var fresh productmodel.DepartureDate
			if err := testDB.First(&fresh, dep.ID).Error; err != nil {
				t.Fatalf("reload departure: %v", err)
			}
			if fresh.LockedCount != 20 {
				t.Fatalf("round %d: expected locked_count=20, got %d", r, fresh.LockedCount)
			}
			if fresh.SoldCount != 0 {
				t.Fatalf("round %d: expected sold_count=0, got %d", r, fresh.SoldCount)
			}

			remaining, err := testRedis.Get(testCtx, fmt.Sprintf("stock:departure:%d", dep.ID)).Int64()
			if err != nil {
				t.Fatalf("read redis stock: %v", err)
			}
			if remaining != 0 {
				t.Fatalf("round %d: expected redis stock=0, got %d", r, remaining)
			}
		})
	}
}

// D. Supplier withdrawal balance integrity.
func testSupplierWithdrawalIntegrity(t *testing.T) {
	_, supID := getBaseIDs()
	balRepo := supplierrepo.NewBalanceRepository(testDB)
	wdRepo := supplierrepo.NewWithdrawalRepository(testDB)
	svc := supplierservice.NewWithdrawalService(testDB, balRepo, wdRepo)

	for r := 1; r <= rounds; r++ {
		t.Run(fmt.Sprintf("round_%d", r), func(t *testing.T) {
			// Reset withdrawals and balance for a clean round.
			if err := testDB.Where("supplier_id = ?", supID).Delete(&suppliermodel.SupplierWithdrawal{}).Error; err != nil {
				t.Fatalf("clear withdrawals: %v", err)
			}
			if err := testDB.Model(&suppliermodel.SupplierBalance{}).
				Where("supplier_id = ?", supID).
				Update("available_amount", 1000).Error; err != nil {
				t.Fatalf("reset balance: %v", err)
			}

			var successes int64
			var successAmount int64
			var wg sync.WaitGroup
			for i := 0; i < concurrency; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					w, err := svc.ApplyWithdrawal(testCtx, tenantID, supID, 1, 100)
					if err == nil {
						atomic.AddInt64(&successes, 1)
						atomic.AddInt64(&successAmount, w.Amount)
					}
				}()
			}
			wg.Wait()

			if successes != 10 {
				t.Fatalf("round %d: expected 10 successful withdrawals, got %d", r, successes)
			}
			if successAmount != 1000 {
				t.Fatalf("round %d: expected total withdrawn amount 1000, got %d", r, successAmount)
			}

			bal, err := balRepo.GetBySupplierID(tenantID, supID)
			if err != nil {
				t.Fatalf("get balance: %v", err)
			}
			if bal.AvailableAmount != 0 {
				t.Fatalf("round %d: expected available_amount=0, got %d", r, bal.AvailableAmount)
			}

			// Verify no overdraft: balance never went negative.
			var minAvail int64
			if err := testDB.Model(&suppliermodel.SupplierBalance{}).
				Select("COALESCE(MIN(available_amount),0)").
				Where("supplier_id = ?", supID).
				Scan(&minAvail).Error; err != nil {
				t.Fatalf("min balance check: %v", err)
			}
			if minAvail < 0 {
				t.Fatalf("round %d: balance overdraft detected (min=%d)", r, minAvail)
			}
		})
	}
}

func deleteKeysByPattern(pattern string) error {
	ctx := testCtx
	var cursor uint64
	for {
		keys, next, err := testRedis.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			if err := testRedis.Del(ctx, keys...).Err(); err != nil {
				return err
			}
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return nil
}
