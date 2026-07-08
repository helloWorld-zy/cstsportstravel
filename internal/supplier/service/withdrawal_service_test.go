package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/supplier/model"
	"github.com/travel-booking/server/internal/supplier/repository"
)

func setupWithdrawalTestDB(t *testing.T) *gorm.DB {
	dsn := fmt.Sprintf("file:mem-%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&model.SupplierBalance{},
		&model.SupplierWithdrawal{},
	))
	return db
}

func seedBalance(t *testing.T, db *gorm.DB, tenantID, supplierID, amount int64) {
	require.NoError(t, db.Create(&model.SupplierBalance{
		TenantID:        tenantID,
		SupplierID:      supplierID,
		AvailableAmount: amount,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}).Error)
}

func TestWithdrawalService_ApplyWithdrawal_SufficientBalance(t *testing.T) {
	db := setupWithdrawalTestDB(t)
	balanceRepo := repository.NewBalanceRepository(db)
	withdrawalRepo := repository.NewWithdrawalRepository(db)
	svc := NewWithdrawalService(db, balanceRepo, withdrawalRepo)

	seedBalance(t, db, 1, 100, 10000)

	withdrawal, err := svc.ApplyWithdrawal(context.Background(), 1, 100, 1, 5000)
	require.NoError(t, err)
	assert.Equal(t, int64(5000), withdrawal.Amount)
	assert.Equal(t, model.WithdrawalStatusPending, withdrawal.Status)
	assert.NotEmpty(t, withdrawal.WithdrawalNo)
	assert.NotNil(t, withdrawal.ReviewDeadline)
	assert.WithinDuration(t, time.Now().Add(24*time.Hour), *withdrawal.ReviewDeadline, 5*time.Second)

	balance, err := balanceRepo.GetBySupplierID(1, 100)
	require.NoError(t, err)
	assert.Equal(t, int64(5000), balance.AvailableAmount)
}

func TestWithdrawalService_ApplyWithdrawal_InsufficientBalance(t *testing.T) {
	db := setupWithdrawalTestDB(t)
	balanceRepo := repository.NewBalanceRepository(db)
	withdrawalRepo := repository.NewWithdrawalRepository(db)
	svc := NewWithdrawalService(db, balanceRepo, withdrawalRepo)

	seedBalance(t, db, 1, 100, 1000)

	_, err := svc.ApplyWithdrawal(context.Background(), 1, 100, 1, 5000)
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInsufficientBalance)

	balance, err := balanceRepo.GetBySupplierID(1, 100)
	require.NoError(t, err)
	assert.Equal(t, int64(1000), balance.AvailableAmount)
}

func TestWithdrawalService_ApplyWithdrawal_MissingBalanceRecord(t *testing.T) {
	db := setupWithdrawalTestDB(t)
	balanceRepo := repository.NewBalanceRepository(db)
	withdrawalRepo := repository.NewWithdrawalRepository(db)
	svc := NewWithdrawalService(db, balanceRepo, withdrawalRepo)

	_, err := svc.ApplyWithdrawal(context.Background(), 1, 100, 1, 100)
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInsufficientBalance)
}

func TestWithdrawalService_ListWithdrawals(t *testing.T) {
	db := setupWithdrawalTestDB(t)
	balanceRepo := repository.NewBalanceRepository(db)
	withdrawalRepo := repository.NewWithdrawalRepository(db)
	svc := NewWithdrawalService(db, balanceRepo, withdrawalRepo)

	seedBalance(t, db, 1, 100, 20000)
	_, err := svc.ApplyWithdrawal(context.Background(), 1, 100, 1, 5000)
	require.NoError(t, err)

	items, total, err := svc.ListWithdrawals(1, 100, "all", 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, items, 1)
	assert.Equal(t, int64(5000), items[0].Amount)
}

func TestYuanToCents(t *testing.T) {
	assert.Equal(t, int64(100), YuanToCents(1.00))
	assert.Equal(t, int64(123), YuanToCents(1.23))
	assert.Equal(t, int64(125), YuanToCents(1.245))
}
