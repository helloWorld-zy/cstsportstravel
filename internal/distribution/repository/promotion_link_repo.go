package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/distribution/domain"
	sharedmw "github.com/travel-booking/server/internal/shared/middleware"
)

// PromotionLinkRepository provides data access for PromotionLink.
type PromotionLinkRepository struct {
	db *gorm.DB
}

// NewPromotionLinkRepository creates a new PromotionLinkRepository.
func NewPromotionLinkRepository(db *gorm.DB) *PromotionLinkRepository {
	return &PromotionLinkRepository{db: db}
}

// tenantDB returns a GORM DB scoped to the tenant with RLS context set.
// If tenantID is 0, the caller should use r.db directly when no tenant context exists.
func (r *PromotionLinkRepository) tenantDB(tenantID int64) (*gorm.DB, func() error, error) {
	if tenantID == 0 {
		return r.db, func() error { return nil }, nil
	}
	db, cleanup, err := sharedmw.WithTenantSession(context.Background(), r.db, tenantID, zap.NewNop())
	if err != nil {
		return nil, nil, fmt.Errorf("promotion link tenant session: %w", err)
	}
	return db.Where("tenant_id = ?", tenantID), cleanup, nil
}

// Create inserts a new promotion link record.
func (r *PromotionLinkRepository) Create(link *domain.PromotionLink) error {
	db, cleanup, err := r.tenantDB(link.TenantID)
	if err != nil {
		return err
	}
	defer cleanup()
	return db.Create(link).Error
}

// FindByID returns a promotion link by ID with tenant isolation.
func (r *PromotionLinkRepository) FindByID(tenantID, id int64) (*domain.PromotionLink, error) {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	var link domain.PromotionLink
	if err := db.Where("id = ?", id).First(&link).Error; err != nil {
		return nil, err
	}
	return &link, nil
}

// FindByDistributorAndProduct returns a promotion link for a specific distributor and product with tenant isolation.
func (r *PromotionLinkRepository) FindByDistributorAndProduct(tenantID, distributorID, productID int64) (*domain.PromotionLink, error) {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	var link domain.PromotionLink
	err = db.Where("distributor_id = ? AND product_id = ?", distributorID, productID).
		First(&link).Error
	if err != nil {
		return nil, err
	}
	return &link, nil
}

// FindByShortLink returns a promotion link by its short link with tenant isolation.
func (r *PromotionLinkRepository) FindByShortLink(tenantID int64, shortLink string) (*domain.PromotionLink, error) {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	var link domain.PromotionLink
	if err := db.Where("short_link = ?", shortLink).First(&link).Error; err != nil {
		return nil, err
	}
	return &link, nil
}

// FindByShortLinkPublic resolves a promotion link by its short link without a tenant
// context. It uses a SECURITY DEFINER database function so the application role
// (which is RLS-restricted) can still resolve public short links for the tracking
// endpoint without exposing a cross-tenant query surface.
func (r *PromotionLinkRepository) FindByShortLinkPublic(shortLink string) (*domain.PromotionLink, error) {
	var link domain.PromotionLink
	if err := r.db.Raw("SELECT * FROM public.resolve_promotion_link(?)", shortLink).Scan(&link).Error; err != nil {
		return nil, err
	}
	if link.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &link, nil
}

// FindByDistributorID returns all promotion links for a distributor with tenant isolation.
func (r *PromotionLinkRepository) FindByDistributorID(tenantID, distributorID int64, page, pageSize int) ([]domain.PromotionLink, int64, error) {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return nil, 0, err
	}
	defer cleanup()

	var links []domain.PromotionLink
	var total int64

	query := db.Model(&domain.PromotionLink{}).Where("distributor_id = ?", distributorID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err = query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&links).Error
	return links, total, err
}

// IncrementClickPV increments the click PV for a promotion link with tenant isolation.
func (r *PromotionLinkRepository) IncrementClickPV(tenantID, id int64) error {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return err
	}
	defer cleanup()

	return db.Model(&domain.PromotionLink{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"click_pv":   gorm.Expr("click_pv + 1"),
			"updated_at": time.Now(),
		}).Error
}

// IncrementClickUV increments the click UV for a promotion link with tenant isolation.
func (r *PromotionLinkRepository) IncrementClickUV(tenantID, id int64) error {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return err
	}
	defer cleanup()

	return db.Model(&domain.PromotionLink{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"click_uv":   gorm.Expr("click_uv + 1"),
			"updated_at": time.Now(),
		}).Error
}

// IncrementOrderStats increments the order count and amount for a promotion link with tenant isolation.
func (r *PromotionLinkRepository) IncrementOrderStats(tenantID, id int64, amount int64) error {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return err
	}
	defer cleanup()

	return db.Model(&domain.PromotionLink{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"order_count":  gorm.Expr("order_count + 1"),
			"order_amount": gorm.Expr("order_amount + ?", amount),
			"updated_at":   time.Now(),
		}).Error
}

// GenerateShortLink generates a candidate short link.
// Global uniqueness is enforced by the unique constraint on promotion_link.short_link
// at insert time; callers should retry on duplicate-key errors rather than relying
// on a pre-insert count, because the application role is RLS-restricted and cannot
// scan across tenants.
func (r *PromotionLinkRepository) GenerateShortLink() (string, error) {
	bytes := make([]byte, 4)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// PromotionClickRepository provides data access for PromotionClick.
type PromotionClickRepository struct {
	db *gorm.DB
}

// NewPromotionClickRepository creates a new PromotionClickRepository.
func NewPromotionClickRepository(db *gorm.DB) *PromotionClickRepository {
	return &PromotionClickRepository{db: db}
}

// tenantDB returns a GORM DB scoped to the tenant with RLS context set.
// If tenantID is 0, the caller should use r.db directly when no tenant context exists.
func (r *PromotionClickRepository) tenantDB(tenantID int64) (*gorm.DB, func() error, error) {
	if tenantID == 0 {
		return r.db, func() error { return nil }, nil
	}
	db, cleanup, err := sharedmw.WithTenantSession(context.Background(), r.db, tenantID, zap.NewNop())
	if err != nil {
		return nil, nil, fmt.Errorf("promotion click tenant session: %w", err)
	}
	return db.Where("tenant_id = ?", tenantID), cleanup, nil
}

// Create inserts a new promotion click record.
func (r *PromotionClickRepository) Create(click *domain.PromotionClick) error {
	db, cleanup, err := r.tenantDB(click.TenantID)
	if err != nil {
		return err
	}
	defer cleanup()
	return db.Create(click).Error
}

// CountByIPAndLink counts clicks from the same IP on the same link within a time window.
func (r *PromotionClickRepository) CountByIPAndLink(tenantID int64, ipAddress string, promotionLinkID int64, since time.Time) (int64, error) {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return 0, err
	}
	defer cleanup()

	var count int64
	err = db.Model(&domain.PromotionClick{}).
		Where("ip_address = ? AND promotion_link_id = ? AND created_at >= ?", ipAddress, promotionLinkID, since).
		Count(&count).Error
	return count, err
}

// CountDistinctDistributorsByDevice counts how many distinct distributors other than
// the given distributor have been associated with the same device fingerprint within a time window.
func (r *PromotionClickRepository) CountDistinctDistributorsByDevice(tenantID int64, deviceFingerprint string, distributorID int64, since time.Time) (int64, error) {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return 0, err
	}
	defer cleanup()

	var count int64
	err = db.Model(&domain.PromotionClick{}).
		Where("device_fingerprint = ? AND distributor_id != ? AND created_at >= ?", deviceFingerprint, distributorID, since).
		Distinct("distributor_id").
		Count(&count).Error
	return count, err
}

// CountByDeviceAndDistributor counts clicks from the same device for a distributor within a time window.
func (r *PromotionClickRepository) CountByDeviceAndDistributor(tenantID int64, deviceFingerprint string, distributorID int64, since time.Time) (int64, error) {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return 0, err
	}
	defer cleanup()

	var count int64
	err = db.Model(&domain.PromotionClick{}).
		Where("device_fingerprint = ? AND distributor_id = ? AND created_at >= ?", deviceFingerprint, distributorID, since).
		Count(&count).Error
	return count, err
}

// CountUVByLink counts unique visitors for a promotion link within a time window.
func (r *PromotionClickRepository) CountUVByLink(tenantID int64, promotionLinkID int64, since time.Time) (int64, error) {
	db, cleanup, err := r.tenantDB(tenantID)
	if err != nil {
		return 0, err
	}
	defer cleanup()

	var count int64
	err = db.Model(&domain.PromotionClick{}).
		Where("promotion_link_id = ? AND created_at >= ?", promotionLinkID, since).
		Distinct("visitor_id").
		Count(&count).Error
	return count, err
}
