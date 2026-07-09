// +build ignore

// check_gorm_migration_consistency connects to a PostgreSQL database, runs all
// migrations via the external `migrate` CLI, and then verifies that every field
// declared in the registered GORM models has a matching column in the migrated
// schema. It is intended to catch the class of bug where Go model fields are
// added without a corresponding migration (e.g. N006).
//
// Usage:
//   go run scripts/check_gorm_migration_consistency.go \
//     -db "postgres://user:password@localhost:5432/dbname?sslmode=disable"
//
// Environment fallback: DATABASE_URL.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"sync"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"

	adminmodel "github.com/travel-booking/server/internal/admin/model"
	cruisemodel "github.com/travel-booking/server/internal/cruise/model"
	distributiondomain "github.com/travel-booking/server/internal/distribution/domain"
	marketingdomain "github.com/travel-booking/server/internal/marketing/domain"
	ordermodel "github.com/travel-booking/server/internal/order/model"
	paymentmodel "github.com/travel-booking/server/internal/payment/model"
	productmodel "github.com/travel-booking/server/internal/product/model"
	suppliermodel "github.com/travel-booking/server/internal/supplier/model"
	tenantmodel "github.com/travel-booking/server/internal/tenant/model"
	usermodel "github.com/travel-booking/server/internal/user/model"
)

// modelInstances holds representative zero-value instances of every GORM model
// that should be reflected in the database migrations. When a new model is
// added, register it here.
var modelInstances = []interface{}{
	// User
	&usermodel.UserAccount{},
	&usermodel.RealNameVerification{},
	&usermodel.FrequentTraveller{},

	// Admin
	&adminmodel.AdminUser{},
	&adminmodel.Role{},
	&adminmodel.Permission{},
	&adminmodel.Menu{},
	&adminmodel.AdminUserRole{},
	&adminmodel.RolePermission{},
	&adminmodel.RoleMenu{},
	&adminmodel.AuditLog{},
	&adminmodel.HomepageBanner{},

	// Product
	&productmodel.Category{},
	&productmodel.Product{},
	&productmodel.Itinerary{},
	&productmodel.DepartureDate{},
	&productmodel.PriceRule{},
	&productmodel.RefundRule{},
	&productmodel.ProductReview{},
	&productmodel.Destination{},
	&productmodel.Country{},
	&productmodel.VisaMaterialTemplate{},

	// Order
	&ordermodel.MainOrder{},
	&ordermodel.SubOrder{},
	&ordermodel.OrderStatusLog{},
	&ordermodel.OrderTraveller{},
	&ordermodel.PassportInfo{},
	&ordermodel.VisaOrder{},
	&ordermodel.VisaMaterial{},
	&ordermodel.VisaProgress{},

	// Payment
	&paymentmodel.PaymentTransaction{},
	&paymentmodel.RefundRecord{},
	&paymentmodel.ReconciliationRecord{},
	&paymentmodel.ReconciliationDifference{},

	// Marketing
	&marketingdomain.Coupon{},
	&marketingdomain.CouponClaim{},
	&marketingdomain.PromotionActivity{},
	&marketingdomain.Banner{},
	&marketingdomain.Recommendation{},
	&marketingdomain.CampaignPage{},
	&marketingdomain.UserRFM{},
	&marketingdomain.AnalyticsDailySales{},

	// Distribution
	&distributiondomain.Distributor{},
	&distributiondomain.DistributorRelation{},
	&distributiondomain.PromotionLink{},
	&distributiondomain.PromotionClick{},
	&distributiondomain.CommissionDetail{},
	&distributiondomain.WithdrawalRecord{},
	&distributiondomain.CommissionRule{},
	&distributiondomain.DistributorViolationRecord{},

	// Supplier
	&suppliermodel.Supplier{},
	&suppliermodel.SupplierQualification{},
	&suppliermodel.CommissionRule{},
	&suppliermodel.SettlementStatement{},
	&suppliermodel.SupplierWithdrawal{},
	&suppliermodel.SupplierBalance{},

	// Cruise
	&cruisemodel.CruiseLine{},
	&cruisemodel.CruiseShip{},
	&cruisemodel.CabinCategory{},
	&cruisemodel.CabinRoom{},
	&cruisemodel.CruiseFacility{},
	&cruisemodel.Sailing{},
	&cruisemodel.PortOfCall{},
	&cruisemodel.CabinPrice{},
	&cruisemodel.CabinPriceAgeRange{},
	&cruisemodel.CabinInventory{},
	&cruisemodel.CheckInDocument{},
	&cruisemodel.ShipTicket{},
	&cruisemodel.CheckInReminder{},
	&cruisemodel.CruiseRefundRule{},

	// Tenant
	&tenantmodel.Tenant{},
	&tenantmodel.TenantQuota{},
	&tenantmodel.TenantBrand{},
	&tenantmodel.TenantPaymentConfig{},
	&tenantmodel.TenantDomain{},
	&tenantmodel.AuditLog{},
}

func main() {
	flagDB := flag.String("db", os.Getenv("DATABASE_URL"), "PostgreSQL DSN (defaults to DATABASE_URL)")
	flag.Parse()

	dsn := *flagDB
	if dsn == "" {
		log.Fatal("database DSN required; pass -db or set DATABASE_URL")
	}

	// Run migrations using the external migrate CLI (same command CI uses).
	cmd := exec.Command("migrate", "-path", "migrations", "-database", dsn, "up")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{SingularTable: false},
	})
	if err != nil {
		log.Fatalf("open gorm connection: %v", err)
	}

	migrator := db.Migrator()

	var missingColumns []string
	var missingTables []string
	cache := &sync.Map{}

	for _, inst := range modelInstances {
		s, err := schema.Parse(inst, cache, schema.NamingStrategy{})
		if err != nil {
			log.Printf("WARN: failed to parse schema for %T: %v", inst, err)
			continue
		}

		table := s.Table
		if !migrator.HasTable(table) {
			missingTables = append(missingTables, table)
			continue
		}

		for _, f := range s.Fields {
			if f.DBName == "" {
				continue
			}
			// GORM-managed timestamps and soft-delete are usually added by
			// migrations; if they are missing it is still a real mismatch.
			if !migrator.HasColumn(table, f.DBName) {
				missingColumns = append(missingColumns, fmt.Sprintf("%s.%s", table, f.DBName))
			}
		}
	}

	if len(missingTables) > 0 {
		fmt.Println("ERROR: the following GORM model tables are missing from the migrated schema:")
		for _, t := range missingTables {
			fmt.Printf("  - %s\n", t)
		}
	}
	if len(missingColumns) > 0 {
		fmt.Println("ERROR: the following GORM model fields are missing from the migrated schema:")
		for _, c := range missingColumns {
			fmt.Printf("  - %s\n", c)
		}
	}

	if len(missingTables) > 0 || len(missingColumns) > 0 {
		os.Exit(1)
	}

	fmt.Println("OK: all registered GORM model fields have matching columns in the migrated schema.")
}
