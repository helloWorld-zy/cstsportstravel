package service

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/product/model"
	"github.com/travel-booking/server/internal/product/repository"
)

func setupProductServiceTestDB(t *testing.T) *gorm.DB {
	dsn := fmt.Sprintf("file:mem-%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.Exec(`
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
`).Error)
	return db
}

func TestProductService_ListProducts_DepartureDateFilter(t *testing.T) {
	db := setupProductServiceTestDB(t)

	cat := &model.Category{TenantID: 1, Name: "国内游", CreatedAt: time.Now()}
	require.NoError(t, db.Create(cat).Error)

	cities, _ := json.Marshal([]string{"北京"})
	p1 := &model.Product{
		TenantID: 1, ProductNo: "P001", ProductName: "北京5日游", CategoryID: cat.ID,
		OriginCity: "上海", DestinationCities: cities, Days: 5, Nights: 4,
		Status: model.ProductStatusApproved, CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	p2 := &model.Product{
		TenantID: 1, ProductNo: "P002", ProductName: "北京6日游", CategoryID: cat.ID,
		OriginCity: "上海", DestinationCities: cities, Days: 6, Nights: 5,
		Status: model.ProductStatusApproved, CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	require.NoError(t, db.Create(p1).Error)
	require.NoError(t, db.Create(p2).Error)

	date1, _ := time.Parse("2006-01-02", "2025-07-15")
	date2, _ := time.Parse("2006-01-02", "2025-07-16")
	require.NoError(t, db.Create(&model.DepartureDate{ProductID: p1.ID, DepartureDate: date1, ReturnDate: date1.AddDate(0, 0, 5), AdultPrice: 200000, ChildPrice: 150000, TotalStock: 20, Status: model.DepartureStatusOpen}).Error)
	require.NoError(t, db.Create(&model.DepartureDate{ProductID: p2.ID, DepartureDate: date2, ReturnDate: date2.AddDate(0, 0, 6), AdultPrice: 250000, ChildPrice: 180000, TotalStock: 20, Status: model.DepartureStatusOpen}).Error)

	productRepo := repository.NewProductRepository(db, zap.NewNop())
	categoryRepo := repository.NewCategoryRepository(db)
	revSvc := NewReviewService(nil, zap.NewNop())
	svc := NewProductService(productRepo, categoryRepo, nil, revSvc, zap.NewNop())

	resp, err := svc.ListProducts(context.Background(), 1, ListProductsRequest{DepartureDate: "2025-07-15", Page: 1, PageSize: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), resp.Total)
	require.Len(t, resp.Items, 1)
	assert.Equal(t, p1.ID, resp.Items[0].ID)
}
