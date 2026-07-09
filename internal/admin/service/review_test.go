package service

import (
	cryptoRand "crypto/rand"
	"encoding/hex"
	"fmt"
	"math/rand"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	adminmodel "github.com/travel-booking/server/internal/admin/model"
	adminrepo "github.com/travel-booking/server/internal/admin/repository"
	productmodel "github.com/travel-booking/server/internal/product/model"
)

func newReviewTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	uniq := make([]byte, 8)
	_, err := cryptoRand.Read(uniq)
	require.NoError(t, err)

	dbPath := fmt.Sprintf("%s%creview_test_%s_%d_%d.db", os.TempDir(), os.PathSeparator,
		hex.EncodeToString(uniq), time.Now().UnixNano(), rand.Int())
	_ = os.Remove(dbPath)
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = sqlDB.Close()
		_ = os.Remove(dbPath)
	})

	schema := `
CREATE TABLE product (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL DEFAULT 1,
    product_no TEXT NOT NULL,
    product_name TEXT NOT NULL,
    category_id INTEGER NOT NULL DEFAULT 1,
    product_type TEXT NOT NULL DEFAULT 'group_tour',
    destination_country_id INTEGER,
    visa_info TEXT,
    international_flight_info TEXT,
    insurance_requirements TEXT,
    pre_trip_services TEXT,
    origin_city TEXT NOT NULL DEFAULT '',
    destination_cities TEXT NOT NULL DEFAULT '',
    destination_tags TEXT,
    days INTEGER NOT NULL DEFAULT 1,
    nights INTEGER NOT NULL DEFAULT 1,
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
CREATE TABLE category (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    code TEXT,
    status TEXT NOT NULL DEFAULT 'active',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE audit_log (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    operator_id INTEGER,
    operator_type TEXT NOT NULL,
    action TEXT NOT NULL,
    target_type TEXT NOT NULL,
    target_id INTEGER,
    detail TEXT,
    ip_address TEXT,
    user_agent TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	_, err = sqlDB.Exec(schema)
	require.NoError(t, err)
	return db
}

func TestReviewService_ApproveReview_AuditLog(t *testing.T) {
	db := newReviewTestDB(t)
	repo := adminrepo.NewAdminProductRepository(db)
	auditSvc := NewAuditLogService(db, zap.NewNop())
	svc := NewReviewService(repo, nil, auditSvc, zap.NewNop())

	product := &productmodel.Product{
		ProductNo:         "P001",
		ProductName:       "Test Tour",
		OriginCity:        "上海",
		DestinationCities: []byte(`["丽江"]`),
		Days:              5,
		Nights:            4,
		Status:            productmodel.ProductStatusPendingReview,
	}
	require.NoError(t, db.Create(product).Error)

	_, err := svc.ApproveReview(product.ID, 5, "approved for launch")
	require.NoError(t, err)

	var logs []adminmodel.AuditLog
	require.NoError(t, db.Where("action = ? AND target_type = ? AND target_id = ?", "product_approved", "product", product.ID).Find(&logs).Error)
	require.Len(t, logs, 1)
	assert.Equal(t, int64(5), *logs[0].OperatorID)
	assert.Equal(t, adminmodel.OperatorTypeAdmin, logs[0].OperatorType)
	assert.Contains(t, string(logs[0].Detail), "approved for launch")
}

func TestReviewService_RejectReview_AuditLog(t *testing.T) {
	db := newReviewTestDB(t)
	repo := adminrepo.NewAdminProductRepository(db)
	auditSvc := NewAuditLogService(db, zap.NewNop())
	svc := NewReviewService(repo, nil, auditSvc, zap.NewNop())

	product := &productmodel.Product{
		ProductNo:         "P002",
		ProductName:       "Test Tour 2",
		OriginCity:        "上海",
		DestinationCities: []byte(`["丽江"]`),
		Days:              5,
		Nights:            4,
		Status:            productmodel.ProductStatusPendingReview,
	}
	require.NoError(t, db.Create(product).Error)

	_, err := svc.RejectReview(product.ID, 6, "missing itinerary")
	require.NoError(t, err)

	var logs []adminmodel.AuditLog
	require.NoError(t, db.Where("action = ? AND target_type = ? AND target_id = ?", "product_rejected", "product", product.ID).Find(&logs).Error)
	require.Len(t, logs, 1)
	assert.Equal(t, int64(6), *logs[0].OperatorID)
	assert.Equal(t, adminmodel.OperatorTypeAdmin, logs[0].OperatorType)
	assert.Contains(t, string(logs[0].Detail), "missing itinerary")
}

func TestAdminProductService_SuspendProduct_AuditLog(t *testing.T) {
	db := newReviewTestDB(t)
	repo := adminrepo.NewAdminProductRepository(db)
	auditSvc := NewAuditLogService(db, zap.NewNop())
	svc := NewAdminProductService(repo, nil, auditSvc, zap.NewNop())

	product := &productmodel.Product{
		ProductNo:         "P003",
		ProductName:       "Test Tour 3",
		OriginCity:        "上海",
		DestinationCities: []byte(`["丽江"]`),
		Days:              5,
		Nights:            4,
		Status:            productmodel.ProductStatusApproved,
	}
	require.NoError(t, db.Create(product).Error)

	_, err := svc.SuspendProduct(product.ID, 7, "seasonal suspension")
	require.NoError(t, err)

	var logs []adminmodel.AuditLog
	require.NoError(t, db.Where("action = ? AND target_type = ? AND target_id = ?", "product_suspended", "product", product.ID).Find(&logs).Error)
	require.Len(t, logs, 1)
	assert.Equal(t, int64(7), *logs[0].OperatorID)
	assert.Equal(t, adminmodel.OperatorTypeAdmin, logs[0].OperatorType)
	assert.Contains(t, string(logs[0].Detail), "seasonal suspension")
}
