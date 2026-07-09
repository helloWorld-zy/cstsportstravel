package service

import (
	"context"
	"fmt"
	"math"
	"time"

	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/supplier/model"
)

// BalanceRepository defines the balance operations required by WithdrawalService.
type BalanceRepository interface {
	GetBySupplierIDForUpdate(ctx context.Context, tx *gorm.DB, tenantID, supplierID int64) (*model.SupplierBalance, error)
	DeductAvailable(ctx context.Context, tx *gorm.DB, balance *model.SupplierBalance, amount int64) error
}

// WithdrawalRepository defines the withdrawal operations required by WithdrawalService.
type WithdrawalRepository interface {
	Create(db *gorm.DB, withdrawal *model.SupplierWithdrawal) error
	ListBySupplier(tenantID, supplierID int64, status string, page, pageSize int) ([]model.SupplierWithdrawal, int64, error)
	GenerateWithdrawalNo() (string, error)
}

// WithdrawalService handles supplier withdrawal business logic.
type WithdrawalService struct {
	db             *gorm.DB
	balanceRepo    BalanceRepository
	withdrawalRepo WithdrawalRepository
}

// NewWithdrawalService creates a new WithdrawalService.
func NewWithdrawalService(db *gorm.DB, balanceRepo BalanceRepository, withdrawalRepo WithdrawalRepository) *WithdrawalService {
	return &WithdrawalService{
		db:             db,
		balanceRepo:    balanceRepo,
		withdrawalRepo: withdrawalRepo,
	}
}

// ErrInsufficientBalance is returned when the supplier balance is insufficient.
var ErrInsufficientBalance = fmt.Errorf("insufficient balance")

// ApplyWithdrawal submits a withdrawal application and deducts the balance in a transaction.
// amountCents is the withdrawal amount in integer cents.
func (s *WithdrawalService) ApplyWithdrawal(ctx context.Context, tenantID, supplierID, bankAccountID, amountCents int64) (*model.SupplierWithdrawal, error) {
	if amountCents <= 0 {
		return nil, fmt.Errorf("invalid withdrawal amount")
	}

	var withdrawal *model.SupplierWithdrawal
	err := s.db.Transaction(func(tx *gorm.DB) error {
		balance, err := s.balanceRepo.GetBySupplierIDForUpdate(ctx, tx, tenantID, supplierID)
		if err != nil {
			return fmt.Errorf("get balance: %w", err)
		}
		if err := s.balanceRepo.DeductAvailable(ctx, tx, balance, amountCents); err != nil {
			if err.Error() == "insufficient balance" {
				return ErrInsufficientBalance
			}
			return fmt.Errorf("deduct balance: %w", err)
		}

		// Generate the withdrawal number inside the transaction after acquiring the
		// balance row lock. This serializes number allocation and prevents unique
		// constraint violations under concurrent withdrawal requests.
		withdrawalNo, err := s.withdrawalRepo.GenerateWithdrawalNo()
		if err != nil {
			return fmt.Errorf("generate withdrawal number: %w", err)
		}

		now := time.Now()
		reviewDeadline := now.Add(24 * time.Hour)
		withdrawal = &model.SupplierWithdrawal{
			TenantID:       tenantID,
			SupplierID:     supplierID,
			WithdrawalNo:   withdrawalNo,
			Amount:         amountCents,
			BankAccountID:  bankAccountID,
			Status:         model.WithdrawalStatusPending,
			ReviewDeadline: &reviewDeadline,
			AppliedAt:      now,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		if err := s.withdrawalRepo.Create(tx, withdrawal); err != nil {
			return fmt.Errorf("create withdrawal: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return withdrawal, nil
}

// ListWithdrawals returns paginated withdrawals for a supplier.
func (s *WithdrawalService) ListWithdrawals(tenantID, supplierID int64, status string, page, pageSize int) ([]model.SupplierWithdrawal, int64, error) {
	return s.withdrawalRepo.ListBySupplier(tenantID, supplierID, status, page, pageSize)
}

// YuanToCents converts an amount in yuan (with up to two decimals) to integer cents.
func YuanToCents(yuan float64) int64 {
	return int64(math.Round(yuan * 100))
}
