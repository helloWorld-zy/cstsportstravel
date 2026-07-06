package model

import (
	"time"
)

// TenantQuota represents resource quota configuration for a tenant.
// Seven quota types: product_count, supplier_count, storage_mb, admin_concurrent,
// monthly_orders, api_qps, domain_count.
type TenantQuota struct {
	ID              int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID        int64     `gorm:"column:tenant_id;not null;uniqueIndex:uk_tenant_quota_type" json:"tenant_id"`
	QuotaType       string    `gorm:"column:quota_type;size:50;not null;uniqueIndex:uk_tenant_quota_type" json:"quota_type"`
	MaxValue        int64     `gorm:"column:max_value;not null" json:"max_value"`
	CurrentValue    int64     `gorm:"column:current_value;not null;default:0" json:"current_value"`
	WarnThresholdPct int     `gorm:"column:warn_threshold_pct;default:80" json:"warn_threshold_pct"`
	CreatedAt       time.Time `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
}

// TableName overrides the table name.
func (TenantQuota) TableName() string {
	return "tenant_quota"
}

// Quota type constants.
const (
	QuotaTypeProductCount    = "product_count"
	QuotaTypeSupplierCount   = "supplier_count"
	QuotaTypeStorageMB       = "storage_mb"
	QuotaTypeAdminConcurrent = "admin_concurrent"
	QuotaTypeMonthlyOrders   = "monthly_orders"
	QuotaTypeAPIQPS          = "api_qps"
	QuotaTypeDomainCount     = "domain_count"
)

// AllQuotaTypes returns all valid quota types.
func AllQuotaTypes() []string {
	return []string{
		QuotaTypeProductCount,
		QuotaTypeSupplierCount,
		QuotaTypeStorageMB,
		QuotaTypeAdminConcurrent,
		QuotaTypeMonthlyOrders,
		QuotaTypeAPIQPS,
		QuotaTypeDomainCount,
	}
}

// DefaultQuotaPlan defines default max values per plan type.
// Index: plan_type → quota_type → max_value
var DefaultQuotaPlan = map[string]map[string]int64{
	TenantPlanBasic: {
		QuotaTypeProductCount:    200,
		QuotaTypeSupplierCount:   10,
		QuotaTypeStorageMB:       10240,   // 10GB
		QuotaTypeAdminConcurrent: 5,
		QuotaTypeMonthlyOrders:   5000,
		QuotaTypeAPIQPS:          100,
		QuotaTypeDomainCount:     1,
	},
	TenantPlanStandard: {
		QuotaTypeProductCount:    1000,
		QuotaTypeSupplierCount:   50,
		QuotaTypeStorageMB:       51200,   // 50GB
		QuotaTypeAdminConcurrent: 20,
		QuotaTypeMonthlyOrders:   20000,
		QuotaTypeAPIQPS:          500,
		QuotaTypeDomainCount:     3,
	},
	TenantPlanEnterprise: {
		QuotaTypeProductCount:    5000,
		QuotaTypeSupplierCount:   200,
		QuotaTypeStorageMB:       204800,  // 200GB
		QuotaTypeAdminConcurrent: 100,
		QuotaTypeMonthlyOrders:   100000,
		QuotaTypeAPIQPS:          2000,
		QuotaTypeDomainCount:     10,
	},
}

// Percentage returns the usage percentage (0-100).
func (q *TenantQuota) Percentage() int {
	if q.MaxValue <= 0 {
		return 100
	}
	return int(q.CurrentValue * 100 / q.MaxValue)
}

// IsOverLimit checks if current usage exceeds the max value.
func (q *TenantQuota) IsOverLimit() bool {
	return q.CurrentValue >= q.MaxValue
}

// IsWarning checks if usage has reached the warning threshold.
func (q *TenantQuota) IsWarning() bool {
	return q.Percentage() >= q.WarnThresholdPct
}
