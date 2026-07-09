package service

import (
	"context"
	"fmt"
	"math"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/distribution/domain"
	"github.com/travel-booking/server/internal/distribution/repository"
	sharedmw "github.com/travel-booking/server/internal/shared/middleware"
	paymentmodel "github.com/travel-booking/server/internal/payment/model"
	paymentrepo "github.com/travel-booking/server/internal/payment/repository"
)

// RecoveryService handles commission recovery on refunds.
type RecoveryService struct {
	commissionRepo  *repository.CommissionRepository
	distributorRepo *repository.DistributorRepository
	payRepo         *paymentrepo.PaymentRepository
	db              *gorm.DB
	logger          *zap.Logger
}

// NewRecoveryService creates a new RecoveryService.
func NewRecoveryService(
	commissionRepo *repository.CommissionRepository,
	distributorRepo *repository.DistributorRepository,
	payRepo *paymentrepo.PaymentRepository,
	db *gorm.DB,
	logger *zap.Logger,
) *RecoveryService {
	return &RecoveryService{
		commissionRepo:  commissionRepo,
		distributorRepo: distributorRepo,
		payRepo:         payRepo,
		db:              db,
		logger:          logger,
	}
}

// RecoveryInput represents the input for commission recovery (amounts in integer fen).
type RecoveryInput struct {
	TenantID        int64 `json:"tenant_id"`
	OrderID         int64 `json:"order_id"`
	RefundAmount    int64 `json:"refund_amount"`     // 本次退款金额（分）
	OrderPaidAmount int64 `json:"order_paid_amount"` // 订单实付金额（分）
}

// RecoveryResult represents the result of commission recovery (amounts in integer fen).
type RecoveryResult struct {
	RecoveredCommissions []*domain.CommissionDetail `json:"recovered_commissions"`
	TotalRecovered       int64                      `json:"total_recovered"` // fen
}

// ProcessRefundRecovery processes commission recovery when an order is refunded.
// PRD §8.7.3:
// - 全额退款: 全额追回佣金
// - 部分退款: 按累计退款比例逐步追回 (应追回佣金 = 原佣金 × 累计退款金额 ÷ 实付金额)
// - 多次部分退款时，以累计退款金额计算总应追回佣金，减去已追回部分，得到本次应追回金额
// - 冻结期内退款: 直接调整佣金记录
// - 冻结期外退款: 从可提现余额扣除
func (s *RecoveryService) ProcessRefundRecovery(input RecoveryInput) (*RecoveryResult, error) {
	if input.RefundAmount <= 0 {
		return nil, fmt.Errorf("refund amount must be positive")
	}
	if input.OrderPaidAmount <= 0 {
		return nil, fmt.Errorf("order paid amount must be positive")
	}
	if input.RefundAmount > input.OrderPaidAmount {
		return nil, fmt.Errorf("refund amount (%d) cannot exceed order paid amount (%d)", input.RefundAmount, input.OrderPaidAmount)
	}

	// Get all commission details for this order scoped to tenant.
	commissions, err := s.commissionRepo.FindByOrderIDAndTenant(input.OrderID, input.TenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to find commissions for order: %w", err)
	}

	if len(commissions) == 0 {
		return &RecoveryResult{}, nil
	}

	paidFen := input.OrderPaidAmount
	refundFen := input.RefundAmount

	// Calculate cumulative refund amount (already-successful refunds + current refund).
	var cumulativeFen int64
	if s.payRepo != nil {
		refundedCents, err := s.payRepo.SumRefundAmountByOrderID(context.Background(), input.TenantID, input.OrderID, []string{paymentmodel.RefundStatusSuccess})
		if err != nil {
			return nil, fmt.Errorf("failed to sum refunded amount: %w", err)
		}
		cumulativeFen = refundedCents
	}
	cumulativeFen += refundFen
	if cumulativeFen > paidFen {
		cumulativeFen = paidFen
	}

	refundRatio := 1.0
	if paidFen > 0 {
		refundRatio = float64(cumulativeFen) / float64(paidFen)
	}
	isFullRefund := cumulativeFen >= paidFen

	result := &RecoveryResult{
		RecoveredCommissions: make([]*domain.CommissionDetail, 0),
	}
	var totalRecoveredFen int64

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := sharedmw.SetTenantOnTx(tx, input.TenantID); err != nil {
			return err
		}

		for i := range commissions {
			commission := &commissions[i]
			commissionFen := commission.CommissionAmount
			if commissionFen <= 0 {
				continue
			}

			alreadyFen := int64(0)
			if commission.RecoveredAmount != nil {
				alreadyFen = *commission.RecoveredAmount
			}

			// If already fully recovered, skip.
			if alreadyFen >= commissionFen {
				continue
			}

			var totalRecoverFen int64
			if isFullRefund {
				// 全额退款: 全额追回
				totalRecoverFen = commissionFen
			} else {
				// 部分退款: 按累计退款比例追回
				totalRecoverFen = int64(math.Round(float64(commissionFen) * refundRatio))
			}
			// Cap at commission amount
			if totalRecoverFen > commissionFen {
				totalRecoverFen = commissionFen
			}

			incrementalFen := totalRecoverFen - alreadyFen
			if incrementalFen <= 0 {
				continue
			}

			newRecoveredFen := alreadyFen + incrementalFen
			commission.RecoveredAmount = &newRecoveredFen
			commission.UpdatedAt = time.Now()

			fullyRecovered := newRecoveredFen >= commissionFen

			switch commission.Status {
			case domain.CommissionStatusPending, domain.CommissionStatusFrozen:
				if fullyRecovered {
					commission.Status = domain.CommissionStatusRecovered
				}
				if err := tx.Save(commission).Error; err != nil {
					return fmt.Errorf("failed to update commission %d: %w", commission.ID, err)
				}

			case domain.CommissionStatusWithdrawable, domain.CommissionStatusWithdrawn:
				// Deduct incremental amount from distributor's withdrawable balance.
				if err := s.deductFromBalance(tx, commission.DistributorID, incrementalFen); err != nil {
					return err
				}
				if fullyRecovered {
					commission.Status = domain.CommissionStatusRecovered
				}
				if err := tx.Save(commission).Error; err != nil {
					return fmt.Errorf("failed to update commission %d: %w", commission.ID, err)
				}
			}

			result.RecoveredCommissions = append(result.RecoveredCommissions, commission)
			totalRecoveredFen += incrementalFen

			s.logger.Info("commission recovered",
				zap.Int64("commission_id", commission.ID),
				zap.Int64("distributor_id", commission.DistributorID),
				zap.Int64("incremental_fen", incrementalFen),
				zap.Int64("total_recovered_fen", newRecoveredFen),
				zap.String("status", commission.Status),
			)
		}

		// Update distributor totals within the same transaction.
		distIDs := make(map[int64]bool)
		for _, c := range result.RecoveredCommissions {
			distIDs[c.DistributorID] = true
		}
		for distID := range distIDs {
			if err := s.distributorRepo.UpdateCommissionTotalsWithTx(tx, input.TenantID, distID); err != nil {
				return fmt.Errorf("failed to update distributor %d totals: %w", distID, err)
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	result.TotalRecovered = totalRecoveredFen
	return result, nil
}

// deductFromBalance deducts an amount (in fen) from the distributor's withdrawable balance.
func (s *RecoveryService) deductFromBalance(tx *gorm.DB, distributorID int64, amountFen int64) error {
	return tx.Model(&domain.Distributor{}).
		Where("id = ?", distributorID).
		Updates(map[string]interface{}{
			"withdrawable_amount": gorm.Expr("withdrawable_amount - ?", amountFen),
			"updated_at":          time.Now(),
		}).Error
}
