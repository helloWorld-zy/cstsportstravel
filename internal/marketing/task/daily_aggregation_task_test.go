package task

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/marketing/domain"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared&parseTime=true"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&domain.AnalyticsDailySales{})
	require.NoError(t, err)
	return db
}

func createOrdersTable(t *testing.T, db *gorm.DB) {
	stmt := `CREATE TABLE IF NOT EXISTS orders (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		tenant_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		product_type VARCHAR(20) NOT NULL,
		destination_id INTEGER,
		supplier_id INTEGER,
		total_amount_cents INTEGER NOT NULL DEFAULT 0,
		paid_amount_cents INTEGER NOT NULL DEFAULT 0,
		refund_amount_cents INTEGER NOT NULL DEFAULT 0,
		status VARCHAR(20) NOT NULL,
		created_at DATETIME NOT NULL,
		deleted_at DATETIME
	)`
	require.NoError(t, db.Exec(stmt).Error)
}

func TestDailyAggregationTask_ProcessTask(t *testing.T) {
	db := setupTestDB(t)
	createOrdersTable(t, db)

	date := time.Date(2026, 7, 6, 10, 0, 0, 0, time.UTC)
	db.Exec(`INSERT INTO orders (tenant_id, user_id, product_type, destination_id, supplier_id, total_amount_cents, paid_amount_cents, refund_amount_cents, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		1, 1, "cruise", 10, 20, 10000, 10000, 0, "paid", date)
	db.Exec(`INSERT INTO orders (tenant_id, user_id, product_type, destination_id, supplier_id, total_amount_cents, paid_amount_cents, refund_amount_cents, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		1, 2, "outbound", 11, 21, 5000, 0, 0, "pending_pay", date)

	task := NewDailyAggregationTask(db, zaptest.NewLogger(t))
	payload, err := json.Marshal(DailyAggregationPayload{TenantID: 1, Date: "2026-07-06"})
	require.NoError(t, err)

	err = task.ProcessTask(context.Background(), asynq.NewTask(TaskTypeDailySalesAggregation, payload))
	require.NoError(t, err)

	dateOnly := time.Date(2026, 7, 6, 0, 0, 0, 0, time.UTC)
	var records []domain.AnalyticsDailySales
	err = db.Where("tenant_id = ? AND stat_date = ?", 1, dateOnly).Find(&records).Error
	require.NoError(t, err)
	require.NotEmpty(t, records)

	var foundCruise bool
	for _, r := range records {
		if r.ProductType == "cruise" {
			foundCruise = true
			require.Equal(t, 1, r.OrderCount)
			require.Equal(t, int64(10000), r.GMVCents)
			require.Equal(t, int64(10000), r.PaidGMVCents)
		}
	}
	require.True(t, foundCruise, "expected cruise aggregate record")
}
