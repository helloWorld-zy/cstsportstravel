package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/product/model"
)

var productSeedCounter int64

func setupProductTestDB(t *testing.T) *gorm.DB {
	// Use a unique on-disk temp DB per test and aggressively clean it up to avoid data leaking between runs.
	dbPath := fmt.Sprintf("%s%cproduct_test_%s_%d.db", os.TempDir(), os.PathSeparator, t.Name(), atomic.AddInt64(&productSeedCounter, 1))
	_ = os.Remove(dbPath)
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = sqlDB.Close()
		_ = os.Remove(dbPath)
	})
	require.NoError(t, createProductSchema(db))
	return db
}

func createProductSchema(db *gorm.DB) error {
	schema := `
CREATE TABLE IF NOT EXISTS category (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	tenant_id INTEGER NOT NULL DEFAULT 0,
	code TEXT NOT NULL DEFAULT '',
	name TEXT NOT NULL,
	parent_id INTEGER,
	icon_url TEXT,
	sort_order INTEGER NOT NULL DEFAULT 0,
	status TEXT NOT NULL DEFAULT 'active',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS destination (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	tenant_id INTEGER NOT NULL DEFAULT 0,
	name TEXT NOT NULL,
	province TEXT,
	city TEXT,
	cover_image TEXT,
	description TEXT,
	sort_order INTEGER NOT NULL DEFAULT 0,
	status TEXT NOT NULL DEFAULT 'active',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS product_review (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	tenant_id INTEGER NOT NULL DEFAULT 0,
	product_id INTEGER NOT NULL,
	user_id INTEGER NOT NULL,
	order_id INTEGER NOT NULL UNIQUE,
	rating INTEGER NOT NULL,
	service_rating INTEGER,
	itinerary_rating INTEGER,
	accommodation_rating INTEGER,
	transport_rating INTEGER,
	guide_rating INTEGER,
	content TEXT,
	images TEXT,
	is_anonymous INTEGER NOT NULL DEFAULT 0,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS product (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	tenant_id INTEGER NOT NULL,
	product_no TEXT NOT NULL UNIQUE,
	product_name TEXT NOT NULL,
	category_id INTEGER NOT NULL,
	product_type TEXT NOT NULL DEFAULT 'group_tour',
	destination_country_id INTEGER,
	visa_info TEXT,
	international_flight_info TEXT,
	insurance_requirements TEXT,
	pre_trip_services TEXT,
	origin_city TEXT NOT NULL,
	destination_cities TEXT NOT NULL,
	destination_tags TEXT,
	days INTEGER NOT NULL,
	nights INTEGER NOT NULL,
	transport_mode TEXT,
	min_group_size INTEGER NOT NULL DEFAULT 2,
	max_group_size INTEGER NOT NULL DEFAULT 50,
	product_grade TEXT,
	cover_image TEXT,
	images TEXT,
	summary TEXT,
	description TEXT,
	fee_included TEXT,
	fee_excluded TEXT,
	booking_notes TEXT,
	status TEXT NOT NULL DEFAULT 'draft',
	reject_reason TEXT,
	supplier_id INTEGER,
	commission_rate REAL DEFAULT 0,
	view_count INTEGER NOT NULL DEFAULT 0,
	order_count INTEGER NOT NULL DEFAULT 0,
	satisfaction_rate REAL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS departure_date (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	product_id INTEGER NOT NULL,
	departure_date DATETIME NOT NULL,
	return_date DATETIME NOT NULL,
	adult_price INTEGER NOT NULL,
	child_price INTEGER NOT NULL,
	infant_price INTEGER NOT NULL DEFAULT 0,
	single_supplement INTEGER NOT NULL DEFAULT 0,
	total_stock INTEGER NOT NULL,
	sold_count INTEGER NOT NULL DEFAULT 0,
	locked_count INTEGER NOT NULL DEFAULT 0,
	cutoff_days INTEGER NOT NULL DEFAULT 1,
	status TEXT NOT NULL DEFAULT 'open',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS country (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	tenant_id INTEGER NOT NULL,
	name_cn TEXT NOT NULL,
	name_en TEXT NOT NULL,
	continent TEXT NOT NULL,
	visa_type TEXT NOT NULL,
	visa_processing_days INTEGER,
	passport_validity_months INTEGER NOT NULL DEFAULT 6,
	entry_policy TEXT,
	cash_regulation TEXT,
	prohibited_items TEXT,
	entry_card_guide TEXT,
	customs_guide TEXT,
	emergency_contacts TEXT,
	status TEXT NOT NULL DEFAULT 'active',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	return db.Exec(schema).Error
}

func seedCategory(t *testing.T, db *gorm.DB, tenantID ...int64) *model.Category {
	tid := int64(1)
	if len(tenantID) > 0 {
		tid = tenantID[0]
	}
	cat := &model.Category{TenantID: tid, Name: "国内游", CreatedAt: time.Now()}
	require.NoError(t, db.Create(cat).Error)
	return cat
}

func seedProduct(t *testing.T, db *gorm.DB, tenantID int64, name, status string, categoryID int64) *model.Product {
	cities, _ := json.Marshal([]string{"北京"})
	n := atomic.AddInt64(&productSeedCounter, 1)
	p := &model.Product{
		TenantID:          tenantID,
		ProductNo:         fmt.Sprintf("P%d%06d%09d", tenantID, n, time.Now().UnixNano()%1e9),
		ProductName:       name,
		CategoryID:        categoryID,
		OriginCity:        "上海",
		DestinationCities: cities,
		Days:              5,
		Nights:            4,
		Status:            status,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}
	require.NoError(t, db.Create(p).Error)
	return p
}

func seedDeparture(t *testing.T, db *gorm.DB, productID int64, dateStr string, price int) *model.DepartureDate {
	date, err := time.Parse("2006-01-02", dateStr)
	require.NoError(t, err)
	d := &model.DepartureDate{
		ProductID:     productID,
		DepartureDate: date,
		ReturnDate:    date.AddDate(0, 0, 5),
		AdultPrice:    price,
		TotalStock:    20,
		Status:        model.DepartureStatusOpen,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	require.NoError(t, db.Create(d).Error)
	return d
}

func seedCountry(t *testing.T, db *gorm.DB, tenantID int64, nameCN, nameEN, continent, visaType string) *model.Country {
	c := &model.Country{
		TenantID:               tenantID,
		NameCN:                 nameCN,
		NameEN:                 nameEN,
		Continent:              continent,
		VisaType:               visaType,
		PassportValidityMonths: 6,
		Status:                 model.CountryStatusActive,
		CreatedAt:              time.Now(),
		UpdatedAt:              time.Now(),
	}
	require.NoError(t, db.Create(c).Error)
	return c
}

func TestProductRepository_FindWithFilters_DepartureDate(t *testing.T) {
	db := setupProductTestDB(t)
	cat := seedCategory(t, db)
	repo := NewProductRepository(db, zap.NewNop())
	ctx := context.Background()

	p1 := seedProduct(t, db, 1, "北京5日游", model.ProductStatusApproved, cat.ID)
	p2 := seedProduct(t, db, 1, "北京6日游", model.ProductStatusApproved, cat.ID)
	seedDeparture(t, db, p1.ID, "2025-07-15", 200000)
	seedDeparture(t, db, p2.ID, "2025-07-16", 250000)

	items, total, err := repo.FindWithFilters(ctx, 1, ProductFilter{DepartureDate: "2025-07-15"}, SortRecommended, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	require.Len(t, items, 1)
	assert.Equal(t, p1.ID, items[0].ID)
}

func TestProductRepository_FindWithFilters_PriceSort(t *testing.T) {
	db := setupProductTestDB(t)
	cat := seedCategory(t, db)
	repo := NewProductRepository(db, zap.NewNop())
	ctx := context.Background()

	p1 := seedProduct(t, db, 1, "高端游", model.ProductStatusApproved, cat.ID)
	p2 := seedProduct(t, db, 1, "经济游", model.ProductStatusApproved, cat.ID)
	seedDeparture(t, db, p1.ID, "2025-07-15", 300000)
	seedDeparture(t, db, p2.ID, "2025-07-15", 100000)

	asc, total, err := repo.FindWithFilters(ctx, 1, ProductFilter{}, SortPriceAsc, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	require.Len(t, asc, 2)
	assert.Equal(t, p2.ID, asc[0].ID)
	assert.Equal(t, p1.ID, asc[1].ID)

	desc, total, err := repo.FindWithFilters(ctx, 1, ProductFilter{}, SortPriceDesc, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	require.Len(t, desc, 2)
	assert.Equal(t, p1.ID, desc[0].ID)
	assert.Equal(t, p2.ID, desc[1].ID)
}
