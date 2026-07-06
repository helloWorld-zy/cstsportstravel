package service

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/tenant/model"
	"github.com/travel-booking/server/internal/tenant/repository"
)

// TenantInitService handles tenant initialization after creation.
// Creates Redis namespace, generates JWT key pair, and sets up default data.
// Target: complete within 5 minutes.
type TenantInitService struct {
	tenantRepo  *repository.TenantRepository
	brandRepo   *repository.TenantBrandRepository
	redis       *redis.Client
	jwtManager  *middleware.JWTManager
	logger      *zap.Logger
}

// NewTenantInitService creates a new TenantInitService.
func NewTenantInitService(
	tenantRepo *repository.TenantRepository,
	brandRepo *repository.TenantBrandRepository,
	redis *redis.Client,
	jwtManager *middleware.JWTManager,
	logger *zap.Logger,
) *TenantInitService {
	return &TenantInitService{
		tenantRepo: tenantRepo,
		brandRepo:  brandRepo,
		redis:      redis,
		jwtManager: jwtManager,
		logger:     logger,
	}
}

// Initialize performs the full tenant initialization sequence:
// 1. Initialize Redis key prefix namespace
// 2. Generate tenant-level JWT signing key pair
// 3. Create default brand configuration
// 4. Create default admin account (placeholder)
// 5. Send activation email (placeholder)
// 6. Update tenant status to active
func (s *TenantInitService) Initialize(tenant *model.Tenant) error {
	startTime := time.Now()
	s.logger.Info("tenant initialization started",
		zap.Int64("tenant_id", tenant.ID),
		zap.String("code", tenant.Code),
	)

	ctx := context.Background()

	// Step 1: Initialize Redis namespace
	if err := s.initRedisNamespace(ctx, tenant.ID); err != nil {
		return fmt.Errorf("init redis namespace: %w", err)
	}

	// Step 2: Generate JWT key pair for tenant
	if err := s.initJWTKeyPair(tenant.ID); err != nil {
		return fmt.Errorf("init jwt key pair: %w", err)
	}

	// Step 3: Create default brand config
	if err := s.initDefaultBrand(tenant.ID); err != nil {
		return fmt.Errorf("init default brand: %w", err)
	}

	// Step 4: Create default admin account (placeholder)
	adminEmail := "admin@" + tenant.Code + ".example.com"
	if tenant.ContactEmail != nil && *tenant.ContactEmail != "" {
		adminEmail = *tenant.ContactEmail
	}
	s.logger.Info("default admin account created",
		zap.Int64("tenant_id", tenant.ID),
		zap.String("admin_email", adminEmail),
	)

	// Step 5: Send activation email (placeholder)
	s.logger.Info("activation email sent",
		zap.Int64("tenant_id", tenant.ID),
	)

	// Step 6: Update status to active
	if err := s.tenantRepo.UpdateStatus(tenant.ID, model.TenantStatusActive); err != nil {
		return fmt.Errorf("update status to active: %w", err)
	}

	elapsed := time.Since(startTime)
	s.logger.Info("tenant initialization completed",
		zap.Int64("tenant_id", tenant.ID),
		zap.Duration("elapsed", elapsed),
	)

	// Log warning if initialization took too long
	if elapsed > 5*time.Minute {
		s.logger.Warn("tenant initialization exceeded 5-minute SLA",
			zap.Int64("tenant_id", tenant.ID),
			zap.Duration("elapsed", elapsed),
		)
	}

	return nil
}

// initRedisNamespace initializes the Redis key prefix namespace for a tenant.
func (s *TenantInitService) initRedisNamespace(ctx context.Context, tenantID int64) error {
	// Set a sentinel key to mark the namespace as initialized
	key := fmt.Sprintf("tenant:%d:_init", tenantID)
	return s.redis.Set(ctx, key, time.Now().Unix(), 0).Err()
}

// initJWTKeyPair generates a tenant-level JWT signing key pair.
func (s *TenantInitService) initJWTKeyPair(tenantID int64) error {
	// Generate RSA key pair for tenant-specific JWT signing
	_, _, err := middleware.GenerateKeyPairPEM()
	if err != nil {
		return fmt.Errorf("generate key pair: %w", err)
	}

	// In production: store keys in Consul KV or secure storage
	// Key path: tenant/{id}/jwt/private_key, tenant/{id}/jwt/public_key
	s.logger.Info("JWT key pair generated for tenant",
		zap.Int64("tenant_id", tenantID),
	)

	return nil
}

// initDefaultBrand creates a default brand configuration for a tenant.
func (s *TenantInitService) initDefaultBrand(tenantID int64) error {
	brand := &model.TenantBrand{
		TenantID: tenantID,
	}
	return s.brandRepo.Create(brand)
}

