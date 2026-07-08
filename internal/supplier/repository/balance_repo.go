package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/travel-booking/server/internal/supplier/model"
)

// BalanceRepository provides data access for SupplierBalance.
type BalanceRepository struct {
	db *gorm.DB
}

// NewBalanceRepository creates a new BalanceRepository.
func NewBalanceRepository(db *gorm.DB) *BalanceRepository {
	return &BalanceRepository{db: db}
}

// GetBySupplierID returns the balance for a supplier with tenant isolation.
func (r *BalanceRepository) GetBySupplierID(tenantID, supplierID int64) (*model.SupplierBalance, error) {
	var balance model.SupplierBalance
	err := r.db.Where("tenant_id = ? AND supplier_id = ?", tenantID, supplierID).First(&balance).Error
	if err != nil {
		return nil, err
	}
	return &balance, nil
}

func withUpdateLock(tx *gorm.DB) *gorm.DB {
	if tx.Dialector != nil && tx.Dialector.Name() == "sqlite" {
		return tx
	}
	return tx.Clauses(clause.Locking{Strength: "UPDATE"})
}

// GetBySupplierIDForUpdate returns the balance with SELECT FOR UPDATE, creating a zero
// balance record if none exists.
func (r *BalanceRepository) GetBySupplierIDForUpdate(ctx context.Context, tx *gorm.DB, tenantID, supplierID int64) (*model.SupplierBalance, error) {
	var balance model.SupplierBalance
	err := withUpdateLock(tx.WithContext(ctx)).
		Where("tenant_id = ? AND supplier_id = ?", tenantID, supplierID).
		First(&balance).Error
	if err == nil {
		return &balance, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	now := time.Now()
	balance = model.SupplierBalance{
		TenantID:        tenantID,
		SupplierID:      supplierID,
		AvailableAmount: 0,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := tx.WithContext(ctx).Create(&balance).Error; err != nil {
		return nil, err
	}
	// Re-fetch with lock to ensure subsequent updates are safe.
	if err := withUpdateLock(tx.WithContext(ctx)).
		Where("tenant_id = ? AND supplier_id = ?", tenantID, supplierID).
		First(&balance).Error; err != nil {
		return nil, err
	}
	return &balance, nil
}

// Create inserts a new balance record.
func (r *BalanceRepository) Create(balance *model.SupplierBalance) error {
	return r.db.Create(balance).Error
}

// DeductAvailable atomically reduces the available balance by the given amount.
func (r *BalanceRepository) DeductAvailable(ctx context.Context, tx *gorm.DB, balance *model.SupplierBalance, amount int64) error {
	if amount <= 0 {
		return fmt.Errorf("invalid deduction amount")
	}
	if balance.AvailableAmount < amount {
		return fmt.Errorf("insufficient balance")
	}
	balance.AvailableAmount -= amount
	balance.UpdatedAt = time.Now()
	return tx.WithContext(ctx).Model(&model.SupplierBalance{}).
		Where("id = ? AND available_amount >= ?", balance.ID, amount).
		Updates(map[string]interface{}{
			"available_amount": gorm.Expr("available_amount - ?", amount),
			"updated_at":       balance.UpdatedAt,
		}).Error
}
