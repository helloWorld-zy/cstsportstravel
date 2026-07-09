package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupUserAnalyticsTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	schema := `
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    gender TEXT,
    city TEXT,
    age INTEGER,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE orders (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);
`
	require.NoError(t, db.Exec(schema).Error)
	return db
}

func TestUserAnalyticsService_GetUserDashboard_RepurchaseRate(t *testing.T) {
	db := setupUserAnalyticsTestDB(t)
	svc := NewUserAnalyticsService(db, zap.NewNop())

	// User 1 placed one order (non-repeat).
	require.NoError(t, db.Exec("INSERT INTO users (tenant_id, created_at) VALUES (?, ?)", 1, time.Now()).Error)
	var user1ID int64
	require.NoError(t, db.Raw("SELECT last_insert_rowid()").Scan(&user1ID).Error)

	// User 2 placed two orders (repeat buyer).
	require.NoError(t, db.Exec("INSERT INTO users (tenant_id, created_at) VALUES (?, ?)", 1, time.Now()).Error)
	var user2ID int64
	require.NoError(t, db.Raw("SELECT last_insert_rowid()").Scan(&user2ID).Error)

	now := time.Now()
	for _, uid := range []int64{user1ID, user2ID, user2ID} {
		require.NoError(t, db.Exec(
			"INSERT INTO orders (tenant_id, user_id, created_at) VALUES (?, ?, ?)",
			1, uid, now,
		).Error)
	}

	ctx := context.Background()
	from := now.Add(-24 * time.Hour)
	to := now.Add(24 * time.Hour)
	dash, err := svc.GetUserDashboard(ctx, 1, from, to)
	require.NoError(t, err)
	require.NotNil(t, dash)

	assert.InDelta(t, 0.5, dash.RepurchaseRate, 0.001, "repurchase rate should be 1 repeat / 2 total buyers")
}
