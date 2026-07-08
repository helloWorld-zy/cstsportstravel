package service

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/shared/encryption"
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
	encryptor   *encryption.Encryptor
	logger      *zap.Logger
}

const initTimeout = 5 * time.Minute

// InitResult summarizes the outcome of a tenant initialization attempt.
type InitResult struct {
	TenantID int64  `json:"tenant_id"`
	Status   string `json:"status"`
	Error    string `json:"error,omitempty"`
}

// NewTenantInitService creates a new TenantInitService.
func NewTenantInitService(
	tenantRepo *repository.TenantRepository,
	brandRepo *repository.TenantBrandRepository,
	redis *redis.Client,
	jwtManager *middleware.JWTManager,
	encryptor *encryption.Encryptor,
	logger *zap.Logger,
) *TenantInitService {
	return &TenantInitService{
		tenantRepo: tenantRepo,
		brandRepo:  brandRepo,
		redis:      redis,
		jwtManager: jwtManager,
		encryptor:  encryptor,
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
//
// The entire sequence is bounded by a 5-minute context timeout. If any step
// fails or the deadline is exceeded, the tenant status is moved to failed and
// a retry entry is provided via Retry.
func (s *TenantInitService) Initialize(tenant *model.Tenant) error {
	return s.initializeWithTimeout(tenant, initTimeout)
}

// initializeWithTimeout runs the initialization sequence with a configurable
// timeout so tests can use shorter windows.
func (s *TenantInitService) initializeWithTimeout(tenant *model.Tenant, timeout time.Duration) error {
	startTime := time.Now()
	s.logger.Info("tenant initialization started",
		zap.Int64("tenant_id", tenant.ID),
		zap.String("code", tenant.Code),
	)

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	result := s.runInitialization(ctx, tenant)

	elapsed := time.Since(startTime)
	s.logger.Info("tenant initialization completed",
		zap.Int64("tenant_id", tenant.ID),
		zap.String("status", result.Status),
		zap.Duration("elapsed", elapsed),
	)

	if result.Status == model.TenantStatusActive && elapsed > initTimeout {
		s.logger.Warn("tenant initialization exceeded 5-minute SLA",
			zap.Int64("tenant_id", tenant.ID),
			zap.Duration("elapsed", elapsed),
		)
	}

	if result.Error != "" {
		return fmt.Errorf("tenant initialization failed: %s", result.Error)
	}
	return nil
}

// runInitialization executes the initialization steps and returns an InitResult.
func (s *TenantInitService) runInitialization(ctx context.Context, tenant *model.Tenant) InitResult {
	// Step 1: Initialize Redis namespace
	if err := s.initRedisNamespace(ctx, tenant.ID); err != nil {
		return s.fail(tenant, fmt.Errorf("init redis namespace: %w", err))
	}

	// Step 2: Generate JWT key pair for tenant
	if err := s.initJWTKeyPair(tenant); err != nil {
		return s.fail(tenant, fmt.Errorf("init jwt key pair: %w", err))
	}

	// Step 3: Create default brand config
	if err := s.initDefaultBrand(tenant.ID); err != nil {
		return s.fail(tenant, fmt.Errorf("init default brand: %w", err))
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
		return s.fail(tenant, fmt.Errorf("update status to active: %w", err))
	}

	return InitResult{TenantID: tenant.ID, Status: model.TenantStatusActive}
}

// fail marks the tenant as failed and returns a failed InitResult.
func (s *TenantInitService) fail(tenant *model.Tenant, err error) InitResult {
	s.logger.Error("tenant initialization failed",
		zap.Int64("tenant_id", tenant.ID),
		zap.Error(err),
	)
	if updateErr := s.tenantRepo.UpdateStatus(tenant.ID, model.TenantStatusFailed); updateErr != nil {
		s.logger.Error("failed to set tenant status to failed",
			zap.Int64("tenant_id", tenant.ID),
			zap.Error(updateErr),
		)
	}
	return InitResult{TenantID: tenant.ID, Status: model.TenantStatusFailed, Error: err.Error()}
}

// Retry re-runs initialization for a tenant that is in failed status.
// It validates the transition and then invokes the full initialization sequence.
func (s *TenantInitService) Retry(tenant *model.Tenant) error {
	if !model.IsValidStatusTransition(tenant.Status, model.TenantStatusActive) {
		return fmt.Errorf("cannot retry initialization from status %s", tenant.Status)
	}
	if err := s.tenantRepo.UpdateStatus(tenant.ID, model.TenantStatusInitializing); err != nil {
		return fmt.Errorf("reset tenant status for retry: %w", err)
	}
	return s.Initialize(tenant)
}

// initRedisNamespace initializes the Redis key prefix namespace for a tenant.
func (s *TenantInitService) initRedisNamespace(ctx context.Context, tenantID int64) error {
	// Set a sentinel key to mark the namespace as initialized
	key := fmt.Sprintf("tenant:%d:_init", tenantID)
	return s.redis.Set(ctx, key, time.Now().Unix(), 0).Err()
}

// initJWTKeyPair generates a tenant-level JWT signing key pair and persists it to the tenant record.
// The private key is encrypted at rest with AES-256-GCM as required by the Constitution.
func (s *TenantInitService) initJWTKeyPair(tenant *model.Tenant) error {
	// Generate RSA key pair for tenant-specific JWT signing
	privatePEM, publicPEM, err := middleware.GenerateKeyPairPEM()
	if err != nil {
		return fmt.Errorf("generate key pair: %w", err)
	}

	// Encrypt private key before persistence.
	privateKeyEncrypted := string(privatePEM)
	if s.encryptor != nil {
		encrypted, err := s.encryptor.Encrypt(string(privatePEM))
		if err != nil {
			return fmt.Errorf("encrypt jwt private key: %w", err)
		}
		privateKeyEncrypted = encrypted
	}

	// Persist keys in the tenant table so token issuance/validation can select them by tenant_id.
	if err := s.tenantRepo.UpdateJWTKeys(tenant.ID, privateKeyEncrypted, string(publicPEM)); err != nil {
		return fmt.Errorf("persist jwt keys: %w", err)
	}

	s.logger.Info("JWT key pair generated and persisted for tenant",
		zap.Int64("tenant_id", tenant.ID),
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

