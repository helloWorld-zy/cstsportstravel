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

func TestRFMCalculationTask_ProcessTask(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared&parseTime=true"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&domain.UserRFM{})
	require.NoError(t, err)
	createOrdersTable(t, db)

	now := time.Date(2026, 7, 6, 10, 0, 0, 0, time.UTC)
	yesterday := now.AddDate(0, 0, -1)
	db.Exec(`INSERT INTO orders (tenant_id, user_id, product_type, total_amount_cents, paid_amount_cents, refund_amount_cents, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		1, 100, "cruise", 20000, 20000, 0, "paid", yesterday)
	db.Exec(`INSERT INTO orders (tenant_id, user_id, product_type, total_amount_cents, paid_amount_cents, refund_amount_cents, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		1, 100, "cruise", 15000, 15000, 0, "paid", yesterday)

	task := NewRFMCalculationTask(db, zaptest.NewLogger(t))
	payload, err := json.Marshal(RFMCalculationPayload{TenantID: 1, Date: "2026-07-06"})
	require.NoError(t, err)

	err = task.ProcessTask(context.Background(), asynq.NewTask(TaskTypeRFMCalculation, payload))
	require.NoError(t, err)

	var rfm domain.UserRFM
	err = db.Where("tenant_id = ? AND user_id = ?", 1, 100).First(&rfm).Error
	require.NoError(t, err)
	require.Equal(t, 2, rfm.Frequency90D)
	require.Equal(t, int64(35000), rfm.MonetaryCents90D)
	require.NotEmpty(t, rfm.Segment)
}
