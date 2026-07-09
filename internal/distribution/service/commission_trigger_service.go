// Package service provides business logic for the Distribution domain.
package service

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/distribution/repository"
	orderrepo "github.com/travel-booking/server/internal/order/repository"
	productmodel "github.com/travel-booking/server/internal/product/model"
	productrepo "github.com/travel-booking/server/internal/product/repository"
)

// CommissionTriggerService triggers commission calculation for an order once its
// payment has succeeded (R041). It resolves the applicable level1/level2 rates
// (R046) and persists the resulting commission records, so distribution
// commission actually gets calculated instead of the commission/freeze/recovery/
// grade services sitting completely disconnected from any HTTP or event entry point.
type CommissionTriggerService struct {
	commissionSvc   *CommissionService
	antiFraudSvc    *AntiFraudService
	promotionLinkRepo *repository.PromotionLinkRepository
	ruleRepo        *repository.CommissionRuleConfigRepository
	orderRepo       *orderrepo.OrderRepository
	productRepo     *productrepo.ProductRepository
	logger          *zap.Logger
}

// NewCommissionTriggerService creates a new CommissionTriggerService.
func NewCommissionTriggerService(
	commissionSvc *CommissionService,
	antiFraudSvc *AntiFraudService,
	promotionLinkRepo *repository.PromotionLinkRepository,
	ruleRepo *repository.CommissionRuleConfigRepository,
	orderRepo *orderrepo.OrderRepository,
	productRepo *productrepo.ProductRepository,
	logger *zap.Logger,
) *CommissionTriggerService {
	return &CommissionTriggerService{
		commissionSvc:   commissionSvc,
		antiFraudSvc:    antiFraudSvc,
		promotionLinkRepo: promotionLinkRepo,
		ruleRepo:        ruleRepo,
		orderRepo:       orderRepo,
		productRepo:     productRepo,
		logger:          logger,
	}
}

// TriggerForOrder calculates and persists commission for an order after its
// payment has succeeded. It is a no-op (returns nil) when the order has no
// level-1 distributor attached, since the order was not placed through a
// distribution promotion link.
func (s *CommissionTriggerService) TriggerForOrder(ctx context.Context, tenantID, orderID int64) error {
	order, err := s.orderRepo.FindByIDBasic(ctx, tenantID, orderID)
	if err != nil {
		return fmt.Errorf("find order: %w", err)
	}

	if order.DistributorIDL1 == nil {
		return nil // not a distribution order
	}

	// R093: run anti-fraud checks before commission calculation.
	var promotionLinkID int64
	if order.PromotionCode != "" && s.promotionLinkRepo != nil {
		if link, err := s.promotionLinkRepo.FindByShortLink(order.TenantID, order.PromotionCode); err == nil {
			promotionLinkID = link.ID
		}
	}
	if s.antiFraudSvc != nil {
		result, err := s.antiFraudSvc.RunAllChecks(
			order.TenantID,
			*order.DistributorIDL1,
			order.UserID,
			"", // IP not available at commission trigger time
			promotionLinkID,
			"", // device fingerprint not available at commission trigger time
		)
		if err != nil {
			return fmt.Errorf("anti-fraud check failed: %w", err)
		}
		if result.ShouldBlock {
			return fmt.Errorf("order blocked by anti-fraud policy")
		}
	}

	product, err := s.productRepo.FindByIDBasic(context.Background(), tenantID, order.ProductID)
	if err != nil {
		return fmt.Errorf("find product: %w", err)
	}

	category := "domestic"
	if product.ProductType == productmodel.ProductTypeOutbound {
		category = "outbound"
	}

	level1Rate, level2Rate, err := s.ruleRepo.FindApplicableRates(tenantID, &product.CategoryID, &order.ProductID)
	if err != nil {
		return fmt.Errorf("resolve commission rates: %w", err)
	}

	result, err := s.commissionSvc.CalculateCommission(CommissionInput{
		TenantID:          tenantID,
		OrderID:           orderID,
		OrderActualAmount: order.PayableAmount, // payable amount is already integer fen
		ProductCategory:   category,
		DistributorIDL1:   order.DistributorIDL1,
		DistributorIDL2:   order.DistributorIDL2,
		Level1Rate:        level1Rate,
		Level2Rate:        level2Rate,
	})
	if err != nil {
		return fmt.Errorf("calculate commission: %w", err)
	}

	if err := s.commissionSvc.SaveCommission(result); err != nil {
		return fmt.Errorf("save commission: %w", err)
	}

	s.logger.Info("distribution commission calculated for order",
		zap.Int64("order_id", orderID),
		zap.Int64("distributor_id_l1", *order.DistributorIDL1),
	)
	return nil
}
