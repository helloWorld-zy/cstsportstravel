// Package integration provides shared test helpers for integration tests.
package integration

import (
	"testing"

	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/tenant/model"
)

// DB is a type alias for test database operations.
// In integration tests, this wraps gorm.DB.
type DB = gorm.DB

// setupTestDB creates a test database connection.
func setupTestDB(t *testing.T) *DB {
	t.Helper()
	// In a real test environment, this would connect to a test PostgreSQL instance
	// and run migrations. For now, this is a placeholder that tests can override.
	t.Skip("test database not configured")
	return nil
}

// cleanupTestDB cleans up test data.
func cleanupTestDB(t *testing.T, db *DB) {
	t.Helper()
	if db != nil {
		// Cleanup test data
	}
}

// createTestTenant creates a test tenant in the database.
func createTestTenant(t *testing.T, db *DB, code, name string) *model.Tenant {
	t.Helper()
	tenant := &model.Tenant{
		Name:         name,
		Code:         code,
		ContactName:  "Test Contact",
		ContactPhone: "13800138000",
		PlanType:     model.TenantPlanBasic,
		Status:       model.TenantStatusActive,
		DBMode:       model.TenantDBModeShared,
	}
	if db != nil {
		db.Create(tenant)
	}
	return tenant
}

// createTestCruiseLine creates a test cruise line in the database.
func createTestCruiseLine(t *testing.T, db *DB, tenantID int64, name string) *CruiseLine {
	t.Helper()
	cl := &CruiseLine{
		TenantID: tenantID,
		NameCN:   name,
		NameEN:   name,
		Status:   "enabled",
	}
	if db != nil {
		db.Create(cl)
	}
	return cl
}

// createTestQuota creates a test quota in the database.
func createTestQuota(t *testing.T, db *DB, tenantID int64, quotaType string, maxValue, currentValue int64) {
	t.Helper()
	quota := &model.TenantQuota{
		TenantID:         tenantID,
		QuotaType:        quotaType,
		MaxValue:         maxValue,
		CurrentValue:     currentValue,
		WarnThresholdPct: 80,
	}
	if db != nil {
		db.Create(quota)
	}
}

// CruiseLine is a test model matching the cruise_line table.
type CruiseLine struct {
	ID       int64  `gorm:"primaryKey"`
	TenantID int64  `gorm:"column:tenant_id"`
	NameCN   string `gorm:"column:name_cn"`
	NameEN   string `gorm:"column:name_en"`
	Status   string `gorm:"column:status"`
}

func (CruiseLine) TableName() string { return "cruise_line" }
