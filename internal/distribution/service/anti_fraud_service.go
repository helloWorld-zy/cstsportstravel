package service

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/distribution/domain"
	"github.com/travel-booking/server/internal/distribution/repository"
	sharedmw "github.com/travel-booking/server/internal/shared/middleware"
)

// Violation type constants.
const (
	ViolationSelfPurchase    = "self_purchase"
	ViolationDeviceAssociate = "device_associate"
	ViolationIPAbuse         = "ip_abuse"
	ViolationIdentityIsolate = "identity_isolate"
)

// Punishment type constants.
const (
	PunishmentWarning    = "warning"
	PunishmentDeductComm = "commission_deduct"
	PunishmentFreeze     = "freeze"
	PunishmentDeactivate = "deactivate"
)

// Severity type constants.
const (
	SeverityLow    = "low"
	SeverityMedium = "medium"
	SeverityHigh   = "high"
)

// AntiFraudConfig holds anti-fraud configuration.
type AntiFraudConfig struct {
	IPClickLimitPerHour int           `json:"ip_click_limit_per_hour"` // 同IP同链接1小时>10次
	DeviceAssociateDays int           `json:"device_associate_days"`   // 设备关联30天
	ClickWindowDuration time.Duration `json:"click_window_duration"`
}

// DefaultAntiFraudConfig returns the default anti-fraud configuration.
func DefaultAntiFraudConfig() AntiFraudConfig {
	return AntiFraudConfig{
		IPClickLimitPerHour: 10,
		DeviceAssociateDays: 30,
		ClickWindowDuration: 1 * time.Hour,
	}
}

// severityForViolation maps a violation type to a severity level.
func severityForViolation(violationType string) string {
	switch violationType {
	case ViolationSelfPurchase, ViolationIdentityIsolate:
		return SeverityHigh
	case ViolationDeviceAssociate:
		return SeverityMedium
	case ViolationIPAbuse:
		return SeverityLow
	default:
		return SeverityMedium
	}
}

// punishmentForCountAndSeverity selects the punishment based on the violation
// history count and the severity of the current violation.
// Ladder: warning -> commission_deduct -> freeze -> deactivate.
func punishmentForCountAndSeverity(count int64, severity string) string {
	switch severity {
	case SeverityHigh:
		// Severe violations escalate faster.
		switch {
		case count == 1:
			return PunishmentDeductComm
		case count == 2:
			return PunishmentFreeze
		default:
			return PunishmentDeactivate
		}
	case SeverityLow:
		// Minor violations are given more leeway.
		switch {
		case count <= 2:
			return PunishmentWarning
		case count == 3:
			return PunishmentDeductComm
		case count == 4:
			return PunishmentFreeze
		default:
			return PunishmentDeactivate
		}
	default: // medium
		switch {
		case count == 1:
			return PunishmentWarning
		case count == 2:
			return PunishmentDeductComm
		case count == 3:
			return PunishmentFreeze
		default:
			return PunishmentDeactivate
		}
	}
}

// AntiFraudService handles anti-fraud detection and prevention.
type AntiFraudService struct {
	distributorRepo    *repository.DistributorRepository
	clickRepo          *repository.PromotionClickRepository
	promotionLinkRepo  *repository.PromotionLinkRepository
	db                 *gorm.DB
	logger             *zap.Logger
	config             AntiFraudConfig
}

// NewAntiFraudService creates a new AntiFraudService.
func NewAntiFraudService(
	distributorRepo *repository.DistributorRepository,
	clickRepo *repository.PromotionClickRepository,
	promotionLinkRepo *repository.PromotionLinkRepository,
	db *gorm.DB,
	logger *zap.Logger,
) *AntiFraudService {
	return &AntiFraudService{
		distributorRepo:   distributorRepo,
		clickRepo:         clickRepo,
		promotionLinkRepo: promotionLinkRepo,
		db:                db,
		logger:            logger,
		config:            DefaultAntiFraudConfig(),
	}
}

// CheckSelfPurchase checks if a distributor is trying to purchase through their own promotion link.
// PRD §8.7.2: 自购禁止规则 - 分销商不能购买自己推广的产品
func (s *AntiFraudService) CheckSelfPurchase(tenantID, distributorID, buyerUserID int64) (bool, error) {
	distributor, err := s.distributorRepo.FindByUserID(tenantID, buyerUserID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// Buyer is not a distributor, no self-purchase issue
			return false, nil
		}
		return false, fmt.Errorf("failed to check buyer distributor status: %w", err)
	}

	// If the buyer is the same distributor as the promotion owner
	if distributor.ID == distributorID {
		s.logger.Warn("self-purchase detected",
			zap.Int64("distributor_id", distributorID),
			zap.Int64("buyer_user_id", buyerUserID),
		)
		return true, nil
	}

	return false, nil
}

// CheckIdentityIsolation checks if a buyer is a sub-distributor of the promotion owner.
// PRD §8.7.2: 身份隔离规则 - 同一用户不能既是分销商又是其下级分销商的消费者
func (s *AntiFraudService) CheckIdentityIsolation(tenantID, distributorID, buyerUserID int64) (bool, error) {
	buyerDistributor, err := s.distributorRepo.FindByUserID(tenantID, buyerUserID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, nil
		}
		return false, fmt.Errorf("failed to check buyer: %w", err)
	}

	db, cleanup, err := sharedmw.WithTenantSession(context.Background(), s.db, tenantID, s.logger)
	if err != nil {
		return false, fmt.Errorf("tenant session: %w", err)
	}
	defer cleanup()

	// Check if the buyer is a sub-distributor of the promotion owner
	var rel domain.DistributorRelation
	err = db.Where("distributor_id = ? AND parent_id = ?", buyerDistributor.ID, distributorID).First(&rel).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, nil
		}
		return false, fmt.Errorf("failed to check relation: %w", err)
	}

	s.logger.Warn("identity isolation violation detected",
		zap.Int64("distributor_id", distributorID),
		zap.Int64("buyer_distributor_id", buyerDistributor.ID),
	)
	return true, nil
}

// CheckDeviceAssociation checks if the same device is associated with multiple accounts.
// PRD §8.7.2: 设备关联规则 - 同一设备30天内关联多账号检测
func (s *AntiFraudService) CheckDeviceAssociation(tenantID int64, deviceFingerprint string, distributorID int64) (bool, error) {
	if deviceFingerprint == "" {
		return false, nil
	}

	since := time.Now().AddDate(0, 0, -s.config.DeviceAssociateDays)
	count, err := s.clickRepo.CountDistinctDistributorsByDevice(tenantID, deviceFingerprint, distributorID, since)
	if err != nil {
		return false, fmt.Errorf("failed to check device association: %w", err)
	}

	// If device has been used with another distributor account, flag as abuse.
	if count > 0 {
		s.logger.Warn("device association detected",
			zap.String("device_fingerprint", deviceFingerprint),
			zap.Int64("distributor_id", distributorID),
			zap.Int64("distinct_account_count", count),
		)
		return true, nil
	}

	return false, nil
}

// CheckIPFrequency checks if the same IP has exceeded the click limit on the same link.
// PRD §8.7.2: IP频率限制规则 - 同IP同链接1小时>10次点击触发反作弊
func (s *AntiFraudService) CheckIPFrequency(tenantID int64, ipAddress string, promotionLinkID int64) (bool, error) {
	since := time.Now().Add(-s.config.ClickWindowDuration)
	count, err := s.clickRepo.CountByIPAndLink(tenantID, ipAddress, promotionLinkID, since)
	if err != nil {
		return false, fmt.Errorf("failed to check IP frequency: %w", err)
	}

	if count > int64(s.config.IPClickLimitPerHour) {
		s.logger.Warn("IP frequency limit exceeded",
			zap.String("ip_address", ipAddress),
			zap.Int64("promotion_link_id", promotionLinkID),
			zap.Int64("click_count", count),
		)
		return true, nil
	}

	return false, nil
}

// FraudCheckResult represents the result of all fraud checks.
type FraudCheckResult struct {
	IsSelfPurchase    bool `json:"is_self_purchase"`
	IsIdentityViolate bool `json:"is_identity_violate"`
	IsDeviceAbuse     bool `json:"is_device_abuse"`
	IsIPAbuse         bool `json:"is_ip_abuse"`
	ShouldBlock       bool `json:"should_block"`
}

// RunAllChecks runs all anti-fraud checks for a promotion click/order.
func (s *AntiFraudService) RunAllChecks(
	tenantID int64,
	distributorID int64,
	buyerUserID int64,
	ipAddress string,
	promotionLinkID int64,
	deviceFingerprint string,
) (*FraudCheckResult, error) {
	result := &FraudCheckResult{}

	// Check self-purchase
	isSelf, err := s.CheckSelfPurchase(tenantID, distributorID, buyerUserID)
	if err != nil {
		return nil, err
	}
	result.IsSelfPurchase = isSelf

	// Check identity isolation
	isIdentity, err := s.CheckIdentityIsolation(tenantID, distributorID, buyerUserID)
	if err != nil {
		return nil, err
	}
	result.IsIdentityViolate = isIdentity

	// Check device association
	isDevice, err := s.CheckDeviceAssociation(tenantID, deviceFingerprint, distributorID)
	if err != nil {
		return nil, err
	}
	result.IsDeviceAbuse = isDevice

	// Check IP frequency
	isIP, err := s.CheckIPFrequency(tenantID, ipAddress, promotionLinkID)
	if err != nil {
		return nil, err
	}
	result.IsIPAbuse = isIP

	// Block if any check fails
	result.ShouldBlock = result.IsSelfPurchase || result.IsIdentityViolate || result.IsDeviceAbuse || result.IsIPAbuse

	return result, nil
}

// ApplyPunishment records a violation and applies escalating punishment based on
// the distributor's violation history and the severity of the current violation.
// Ladder: warning -> commission_deduct -> freeze -> deactivate.
// Deduct-comm and freeze both set the distributor status to frozen with an
// appropriate frozen_until timestamp; deactivate sets the status to deactivated.
func (s *AntiFraudService) ApplyPunishment(tenantID, distributorID int64, violationType, evidence string) (string, error) {
	severity := severityForViolation(violationType)
	punishment := punishmentForCountAndSeverity(0, severity)
	freezeUntil := s.freezeUntilForPunishment(punishment)

	var count int64
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := sharedmw.SetTenantOnTx(tx, tenantID); err != nil {
			return err
		}

		// Count existing violations within the tenant-scoped transaction.
		if err := tx.Model(&domain.DistributorViolationRecord{}).
			Where("distributor_id = ?", distributorID).
			Count(&count).Error; err != nil {
			return fmt.Errorf("failed to count violations: %w", err)
		}
		count++ // include the current violation being recorded
		punishment = punishmentForCountAndSeverity(count, severity)
		freezeUntil = s.freezeUntilForPunishment(punishment)

		// Record the violation
		record := &domain.DistributorViolationRecord{
			TenantID:      tenantID,
			DistributorID: distributorID,
			ViolationType: violationType,
			Punishment:    punishment,
			Evidence:      evidence,
			PunishedAt:    time.Now(),
			CreatedAt:     time.Now(),
		}
		if err := tx.Create(record).Error; err != nil {
			return fmt.Errorf("create violation record: %w", err)
		}

		// Apply state changes within the same transaction.
		var distributor domain.Distributor
		if err := tx.Where("id = ?", distributorID).First(&distributor).Error; err != nil {
			return fmt.Errorf("find distributor: %w", err)
		}

		switch punishment {
		case PunishmentFreeze, PunishmentDeductComm:
			if distributor.CanTransitionTo(domain.DistributorStatusFrozen) {
				distributor.Status = domain.DistributorStatusFrozen
				distributor.FrozenUntil = freezeUntil
				distributor.FrozenReason = fmt.Sprintf("auto punishment: %s for %s", punishment, violationType)
			} else {
				s.logger.Warn("skipping freeze status transition",
					zap.Int64("tenant_id", tenantID),
					zap.Int64("distributor_id", distributorID),
					zap.String("current_status", distributor.Status),
					zap.String("punishment", punishment),
				)
			}
		case PunishmentDeactivate:
			if distributor.CanTransitionTo(domain.DistributorStatusDeactivated) {
				distributor.Status = domain.DistributorStatusDeactivated
				distributor.FrozenReason = fmt.Sprintf("auto punishment: %s for %s", punishment, violationType)
			} else {
				s.logger.Warn("skipping deactivate status transition",
					zap.Int64("tenant_id", tenantID),
					zap.Int64("distributor_id", distributorID),
					zap.String("current_status", distributor.Status),
					zap.String("punishment", punishment),
				)
			}
		}
		distributor.UpdatedAt = time.Now()

		if err := tx.Save(&distributor).Error; err != nil {
			return fmt.Errorf("update distributor: %w", err)
		}

		return nil
	})
	if err != nil {
		return "", err
	}

	s.logger.Warn("punishment applied",
		zap.Int64("tenant_id", tenantID),
		zap.Int64("distributor_id", distributorID),
		zap.String("violation", violationType),
		zap.String("severity", severity),
		zap.String("punishment", punishment),
		zap.Int64("violation_count", count),
	)
	return punishment, nil
}

// freezeUntilForPunishment returns the frozen_until timestamp for punishments
// that freeze the distributor account.
func (s *AntiFraudService) freezeUntilForPunishment(punishment string) *time.Time {
	now := time.Now()
	switch punishment {
	case PunishmentDeductComm:
		t := now.AddDate(0, 0, 7)
		return &t
	case PunishmentFreeze:
		t := now.AddDate(0, 0, 30)
		return &t
	}
	return nil
}

// ApplyPunishmentForResult applies escalating punishment for each violation
// flagged in a FraudCheckResult and returns the first error encountered.
func (s *AntiFraudService) ApplyPunishmentForResult(tenantID, distributorID int64, result *FraudCheckResult, evidence string) error {
	if result == nil || !result.ShouldBlock {
		return nil
	}
	if s == nil {
		return nil
	}
	var errs []error
	if result.IsSelfPurchase {
		if _, err := s.ApplyPunishment(tenantID, distributorID, ViolationSelfPurchase, evidence); err != nil {
			errs = append(errs, err)
		}
	}
	if result.IsIdentityViolate {
		if _, err := s.ApplyPunishment(tenantID, distributorID, ViolationIdentityIsolate, evidence); err != nil {
			errs = append(errs, err)
		}
	}
	if result.IsDeviceAbuse {
		if _, err := s.ApplyPunishment(tenantID, distributorID, ViolationDeviceAssociate, evidence); err != nil {
			errs = append(errs, err)
		}
	}
	if result.IsIPAbuse {
		if _, err := s.ApplyPunishment(tenantID, distributorID, ViolationIPAbuse, evidence); err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		return errs[0]
	}
	return nil
}
