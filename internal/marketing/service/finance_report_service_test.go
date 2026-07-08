package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/marketing/domain"
	"github.com/travel-booking/server/internal/marketing/repository"
)

// mockFinanceReportRepository is a manual test double for FinanceReportRepository.
type mockFinanceReportRepository struct {
	dailyRevenue      []repository.RevenueRow
	dailyDiscount     map[string]int64
	dailyCommission   map[string]int64
	discountCost      int64
	discountCostErr   error
	monthlyRevenue    []repository.MonthlyRevenueRow
	lastYearRevenue   map[string]int64
	commission        []repository.DimensionCommissionRow
	grossProfit       []repository.GrossProfitRow
	grossProfitCost   map[string]int64
	supplierBase      []domain.SupplierPerformance
	supplierRatings   map[int64]float64
	supplierFulfill   map[int64]float64
}

func (m *mockFinanceReportRepository) GetDailyRevenue(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time) ([]repository.RevenueRow, error) {
	return m.dailyRevenue, nil
}

func (m *mockFinanceReportRepository) GetDailyDiscount(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time) (map[string]int64, error) {
	return m.dailyDiscount, nil
}

func (m *mockFinanceReportRepository) GetDailyCommission(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time) (map[string]int64, error) {
	return m.dailyCommission, nil
}

func (m *mockFinanceReportRepository) GetDiscountCost(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time) (int64, error) {
	return m.discountCost, m.discountCostErr
}

func (m *mockFinanceReportRepository) GetMonthlyRevenue(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time) ([]repository.MonthlyRevenueRow, error) {
	return m.monthlyRevenue, nil
}

func (m *mockFinanceReportRepository) GetLastYearMonthlyRevenue(ctx context.Context, tenantID int64, months []string) (map[string]int64, error) {
	return m.lastYearRevenue, nil
}

func (m *mockFinanceReportRepository) GetCommissionByDimension(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time, dimension string) ([]repository.DimensionCommissionRow, error) {
	return m.commission, nil
}

func (m *mockFinanceReportRepository) GetGrossProfitByDimension(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time, dimension string) ([]repository.GrossProfitRow, error) {
	return m.grossProfit, nil
}

func (m *mockFinanceReportRepository) GetGrossProfitCostByDimension(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time, dimension string) (map[string]int64, error) {
	return m.grossProfitCost, nil
}

func (m *mockFinanceReportRepository) GetSupplierRating(ctx context.Context, tenantID int64, supplierID int64) (float64, error) {
	if r, ok := m.supplierRatings[supplierID]; ok {
		return r, nil
	}
	return 0, nil
}

func (m *mockFinanceReportRepository) GetSupplierFulfillRate(ctx context.Context, tenantID int64, supplierID int64, dateFrom, dateTo time.Time) (float64, error) {
	if f, ok := m.supplierFulfill[supplierID]; ok {
		return f, nil
	}
	return 0, nil
}

func (m *mockFinanceReportRepository) GetSupplierPerformanceBase(ctx context.Context, tenantID int64, dateFrom, dateTo time.Time) ([]domain.SupplierPerformance, error) {
	return m.supplierBase, nil
}

func setupFinanceReportService() (*FinanceReportService, *mockFinanceReportRepository) {
	db, err := gorm.Open(sqlite.Open("file::memory:"), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	repo := &mockFinanceReportRepository{
		dailyRevenue: []repository.RevenueRow{
			{StatDate: mustDate("2026-01-01"), PaidGMVCents: 100000, RefundAmountCents: 5000},
			{StatDate: mustDate("2026-01-02"), PaidGMVCents: 150000, RefundAmountCents: 10000},
		},
		dailyDiscount: map[string]int64{
			"2026-01-01": 3000,
			"2026-01-02": 7000,
		},
		dailyCommission: map[string]int64{
			"2026-01-01": 2000,
			"2026-01-02": 5000,
		},
		discountCost: 10000,
		monthlyRevenue: []repository.MonthlyRevenueRow{
			{Month: "2026-01", RevenueCents: 250000},
			{Month: "2026-02", RevenueCents: 300000},
		},
		lastYearRevenue: map[string]int64{
			"2026-01": 200000,
			"2026-02": 250000,
		},
		commission: []repository.DimensionCommissionRow{
			{Label: "tour", CommissionCents: 7000},
			{Label: "Supplier A", CommissionCents: 5000},
		},
		grossProfit: []repository.GrossProfitRow{
			{Label: "tour", RevenueCents: 250000},
			{Label: "Supplier A", RevenueCents: 200000},
		},
		grossProfitCost: map[string]int64{
			"Supplier A": 150000,
		},
		supplierBase: []domain.SupplierPerformance{
			{SupplierID: 1, SupplierName: "Supplier A", OrderCount: 10, GMVCents: 250000},
		},
		supplierRatings: map[int64]float64{1: 4.5},
		supplierFulfill: map[int64]float64{1: 0.95},
	}
	svc := newFinanceReportService(repo, db, zap.NewNop())
	return svc, repo
}

func mustDate(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestFinanceReportService_GetRevenueReport_NotAllZeros(t *testing.T) {
	svc, _ := setupFinanceReportService()
	ctx := context.Background()

	q := FinanceReportQuery{
		TenantID: 1,
		DateFrom: mustDate("2026-01-01"),
		DateTo:   mustDate("2026-01-02"),
	}
	report, err := svc.GetRevenueReport(ctx, q)
	require.NoError(t, err)
	require.NotNil(t, report)

	assert.NotZero(t, report.DiscountCost, "discount cost should not be zero")
	assert.NotEmpty(t, report.DailyRevenue, "daily revenue should not be empty")
	assert.NotEmpty(t, report.MonthlyTrend, "monthly trend should not be empty")
	assert.NotEmpty(t, report.Commission, "commission should not be empty")

	var totalDailyRevenue int64
	for _, d := range report.DailyRevenue {
		totalDailyRevenue += d.RevenueCents
		assert.NotZero(t, d.RevenueCents, "daily revenue should not be zero")
		assert.NotZero(t, d.DiscountCents, "daily discount should not be zero")
		assert.NotZero(t, d.CommissionCents, "daily commission should not be zero")
	}
	assert.Equal(t, int64(250000), totalDailyRevenue)

	for _, m := range report.MonthlyTrend {
		assert.NotZero(t, m.Revenue, "monthly revenue should not be zero")
		assert.NotZero(t, m.YoYGrowth, "YoY growth should not be zero")
	}
}

func TestFinanceReportService_GetGrossProfit_NotAllZeros(t *testing.T) {
	svc, _ := setupFinanceReportService()
	ctx := context.Background()

	q := FinanceReportQuery{
		TenantID:  1,
		DateFrom:  mustDate("2026-01-01"),
		DateTo:    mustDate("2026-01-31"),
		Dimension: "product_type",
	}
	data, err := svc.GetGrossProfit(ctx, q)
	require.NoError(t, err)
	require.NotEmpty(t, data)

	for _, gp := range data {
		assert.NotZero(t, gp.RevenueCents, "revenue should not be zero")
		assert.NotZero(t, gp.CostCents, "cost should not be zero")
		assert.NotZero(t, gp.ProfitCents, "profit should not be zero")
	}
}

func TestFinanceReportService_GetGrossProfit_RealCost(t *testing.T) {
	svc, _ := setupFinanceReportService()
	ctx := context.Background()

	q := FinanceReportQuery{
		TenantID:  1,
		DateFrom:  mustDate("2026-01-01"),
		DateTo:    mustDate("2026-01-31"),
		Dimension: "supplier",
	}
	data, err := svc.GetGrossProfit(ctx, q)
	require.NoError(t, err)
	require.NotEmpty(t, data)

	for _, gp := range data {
		require.NotZero(t, gp.RevenueCents)
		require.NotZero(t, gp.CostCents)
		if gp.Label == "Supplier A" {
			assert.Equal(t, int64(150000), gp.CostCents, "real settlement cost should be used")
		}
	}
}

func TestFinanceReportService_GetSupplierPerformance_NotAllZeros(t *testing.T) {
	svc, _ := setupFinanceReportService()
	ctx := context.Background()

	results, err := svc.GetSupplierPerformance(ctx, 1, mustDate("2026-01-01"), mustDate("2026-01-31"))
	require.NoError(t, err)
	require.NotEmpty(t, results)

	for _, sp := range results {
		assert.NotZero(t, sp.SupplierID, "supplier id should not be zero")
		assert.NotZero(t, sp.GMVCents, "gmv should not be zero")
		assert.NotZero(t, sp.Rating, "rating should not be zero")
		assert.NotZero(t, sp.FulfillRate, "fulfill rate should not be zero")
	}
}

func TestFinanceReportService_GetRevenueReport_DiscountFallbackOnError(t *testing.T) {
	svc, repo := setupFinanceReportService()
	repo.discountCostErr = errors.New("db unavailable")
	ctx := context.Background()

	// Create a tiny analytics table so the fallback query can compute a value.
	err := svc.db.Exec(`CREATE TABLE analytics_daily_sales (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		tenant_id INTEGER NOT NULL,
		stat_date DATE NOT NULL,
		product_type TEXT,
		order_count INTEGER NOT NULL DEFAULT 0,
		gmv_cents INTEGER NOT NULL DEFAULT 0,
		paid_gmv_cents INTEGER NOT NULL DEFAULT 0,
		refund_amount_cents INTEGER NOT NULL DEFAULT 0,
		refund_rate REAL DEFAULT 0
	)`).Error
	require.NoError(t, err)
	err = svc.db.Exec(`INSERT INTO analytics_daily_sales (tenant_id, stat_date, paid_gmv_cents) VALUES (?, ?, ?)`, 1, mustDate("2026-01-01"), 100000).Error
	require.NoError(t, err)

	q := FinanceReportQuery{
		TenantID: 1,
		DateFrom: mustDate("2026-01-01"),
		DateTo:   mustDate("2026-01-01"),
	}
	report, err := svc.GetRevenueReport(ctx, q)
	require.NoError(t, err)
	assert.True(t, report.DiscountCost > 0, "fallback discount cost should be non-zero")
}
