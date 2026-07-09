package service

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// testMainOrder mirrors the order columns used by report queries.
type testMainOrder struct {
	ID             int64
	TenantID       int64
	OrderNo        string
	OrderStatus    string
	PaymentStatus  string
	TotalAmount    int64
	PayableAmount  int64
	DiscountAmount int64
	AdultCount     int
	ChildCount     int
	InfantCount    int
	Channel        string
	CreatedAt      time.Time
	PaidAt         *time.Time
	CompletedAt    *time.Time
	CancelledAt    *time.Time
	CancelReason   string
}

func (testMainOrder) TableName() string { return "main_order" }

// testUserAccount mirrors the user_account columns used by report queries.
type testUserAccount struct {
	ID             int64
	Phone          string
	PhoneHash      string
	Nickname       string
	Status         string
	MemberLevel    int
	RealNameStatus string
	CreatedAt      time.Time
	LastLogin      *time.Time
}

func (testUserAccount) TableName() string { return "user_account" }

func setupExportTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:"), &gorm.Config{})
	require.NoError(t, err)

	// Manual schema to avoid GORM tags that use Postgres-specific DEFAULT now().
	err = db.Exec(`CREATE TABLE main_order (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		tenant_id INTEGER NOT NULL,
		order_no TEXT NOT NULL,
		cruise_sailing_id INTEGER,
		cruise_cabin_category_id INTEGER,
		order_status TEXT NOT NULL,
		payment_status TEXT,
		total_amount INTEGER NOT NULL,
		payable_amount INTEGER NOT NULL,
		discount_amount INTEGER NOT NULL DEFAULT 0,
		adult_count INTEGER NOT NULL,
		child_count INTEGER NOT NULL DEFAULT 0,
		infant_count INTEGER NOT NULL DEFAULT 0,
		channel TEXT,
		created_at DATETIME NOT NULL,
    paid_at DATETIME,
    departed_at DATETIME,
    completed_at DATETIME,
    check_in_completed_at DATETIME,
    cancelled_at DATETIME,
		cancel_reason TEXT
	)`).Error
	require.NoError(t, err)

	err = db.Exec(`CREATE TABLE user_account (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		phone TEXT NOT NULL,
		phone_hash TEXT NOT NULL,
		nickname TEXT NOT NULL,
		status TEXT NOT NULL,
		member_level INTEGER NOT NULL DEFAULT 1,
		real_name_status TEXT NOT NULL DEFAULT 'unverified',
		created_at DATETIME NOT NULL,
		last_login_at DATETIME
	)`).Error
	require.NoError(t, err)

	return db
}

func cleanExports(t *testing.T) {
	t.Helper()
	require.NoError(t, os.RemoveAll("exports"))
}

func TestReportExportService_SubmitExport_InvalidFormat(t *testing.T) {
	svc := NewReportExportService(nil, nil, nil, zap.NewNop())
	_, err := svc.SubmitExport(context.Background(), 1, ExportRequest{Format: "doc"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported format")
}

func TestReportExportService_generateSalesReport(t *testing.T) {
	db := setupExportTestDB(t)
	defer cleanExports(t)

	svc := NewReportExportService(db, nil, nil, zap.NewNop())
	ctx := context.Background()
	now := time.Now()

	db.Create(&testMainOrder{
		TenantID:      1,
		OrderNo:       "S001",
		OrderStatus:   "paid_full",
		PaymentStatus: "paid",
		TotalAmount:   10000,
		PayableAmount: 9000,
		DiscountAmount: 1000,
		AdultCount:    2,
		ChildCount:    1,
		Channel:       "web",
		CreatedAt:     now,
	})
	db.Create(&testMainOrder{
		TenantID:    1,
		OrderNo:     "S002",
		OrderStatus: "pending_pay",
		TotalAmount: 5000,
		PayableAmount: 5000,
		Channel:     "miniapp",
		CreatedAt:   now,
	})

	date := now.Format("2006-01-02")
	filePath, err := svc.generateSalesReport(ctx, 1, ExportRequest{ReportType: "sales", DateFrom: date, DateTo: date, Format: "xlsx"})
	require.NoError(t, err)
	assert.FileExists(t, filePath)
	assert.Contains(t, filePath, "sales")
	assert.Contains(t, filePath, filepath.Join("exports", "1"))
}

func TestReportExportService_generateFinanceReport(t *testing.T) {
	db := setupExportTestDB(t)
	defer cleanExports(t)

	svc := NewReportExportService(db, nil, nil, zap.NewNop())
	ctx := context.Background()
	now := time.Now()

	db.Create(&testMainOrder{
		TenantID:      1,
		OrderNo:       "F001",
		OrderStatus:   "paid_full",
		TotalAmount:   10000,
		PayableAmount: 9000,
		DiscountAmount: 1000,
		CreatedAt:     now,
	})
	db.Create(&testMainOrder{
		TenantID:      1,
		OrderNo:       "F002",
		OrderStatus:   "refunded",
		TotalAmount:   5000,
		PayableAmount: 5000,
		DiscountAmount: 0,
		CreatedAt:     now,
	})

	date := now.Format("2006-01-02")
	filePath, err := svc.generateFinanceReport(ctx, 1, ExportRequest{ReportType: "finance", DateFrom: date, DateTo: date, Format: "xlsx"})
	require.NoError(t, err)
	assert.FileExists(t, filePath)
	assert.Contains(t, filePath, "finance")
}

func TestReportExportService_generateUserReport(t *testing.T) {
	db := setupExportTestDB(t)
	defer cleanExports(t)

	svc := NewReportExportService(db, nil, nil, zap.NewNop())
	ctx := context.Background()
	now := time.Now()

	db.Create(&testUserAccount{
		Phone:     "13800138000",
		PhoneHash: "hash1",
		Nickname:  "Alice",
		Status:       "active",
		MemberLevel:  1,
		CreatedAt:    now,
	})
	db.Create(&testUserAccount{
		Phone:     "13800138001",
		PhoneHash: "hash2",
		Nickname:  "Bob",
		Status:       "active",
		MemberLevel:  2,
		CreatedAt:    now,
	})

	date := now.Format("2006-01-02")
	filePath, err := svc.generateUserReport(ctx, 1, ExportRequest{ReportType: "user", DateFrom: date, DateTo: date, Format: "xlsx"})
	require.NoError(t, err)
	assert.FileExists(t, filePath)
	assert.Contains(t, filePath, "user")
}

func TestReportExportService_generateRefundReport(t *testing.T) {
	db := setupExportTestDB(t)
	defer cleanExports(t)

	svc := NewReportExportService(db, nil, nil, zap.NewNop())
	ctx := context.Background()
	now := time.Now()
	cancelledAt := now.Add(-time.Hour)

	db.Create(&testMainOrder{
		TenantID:     1,
		OrderNo:      "R001",
		OrderStatus:  "refunded",
		TotalAmount:  10000,
		PayableAmount: 9000,
		CancelReason: "Customer request",
		CancelledAt:  &cancelledAt,
		CreatedAt:    now,
	})

	date := now.Format("2006-01-02")
	filePath, err := svc.generateRefundReport(ctx, 1, ExportRequest{ReportType: "refund", DateFrom: date, DateTo: date, Format: "xlsx"})
	require.NoError(t, err)
	assert.FileExists(t, filePath)
	assert.Contains(t, filePath, "refund")
}

func TestReportExportService_parseDateRange(t *testing.T) {
	svc := NewReportExportService(nil, nil, nil, zap.NewNop())
	dateFrom, dateTo, err := svc.parseDateRange(ExportRequest{DateFrom: "2026-01-01", DateTo: "2026-01-31"})
	require.NoError(t, err)
	assert.Equal(t, 2026, dateFrom.Year())
	assert.Equal(t, time.January, dateFrom.Month())
	assert.Equal(t, 1, dateFrom.Day())
	assert.Equal(t, 31, dateTo.Day())
}

func TestReportExportService_parseDateRange_Invalid(t *testing.T) {
	svc := NewReportExportService(nil, nil, nil, zap.NewNop())
	_, _, err := svc.parseDateRange(ExportRequest{DateFrom: "invalid", DateTo: "2026-01-31"})
	assert.Error(t, err)
}

func TestReportExportService_ensureExportDir(t *testing.T) {
	defer cleanExports(t)
	svc := NewReportExportService(nil, nil, nil, zap.NewNop())
	dir, err := svc.ensureExportDir(42)
	require.NoError(t, err)
	assert.Equal(t, "exports/42", dir)
	assert.DirExists(t, dir)
}

func TestReportExportService_saveExcel(t *testing.T) {
	defer cleanExports(t)
	svc := NewReportExportService(nil, nil, nil, zap.NewNop())
	f := excelize.NewFile()
	filePath, err := svc.saveExcel(f, 99, "test")
	require.NoError(t, err)
	assert.FileExists(t, filePath)
	assert.Equal(t, filepath.Base(filePath)[:4], "test")
	assert.Contains(t, filePath, filepath.Join("exports", "99"))
}
