// Package handler provides HTTP handlers for the multi-tenant management domain.
package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/shared/encryption"
	"github.com/travel-booking/server/internal/tenant/repository"
	"github.com/travel-booking/server/internal/tenant/service"
)

// RegisterTenantRoutes registers all multi-tenant management routes (R053).
//
// Routes are mounted under:
//   - /platform/tenants     platform-admin CRUD over any tenant (RBAC tenant:list/tenant:manage)
//   - /platform/tenant      self-service endpoints for the caller's own tenant (tenant context from JWT)
//
// This function was previously never called from the production router, meaning
// FR-241~251 (multi-tenant management) was 100% unreachable despite complete handler/
// service/repository implementations (R053).
func RegisterTenantRoutes(
	rg *gin.RouterGroup,
	db *gorm.DB,
	rdb *redis.Client,
	jwtManager *middleware.JWTManager,
	encryptor *encryption.Encryptor,
	logger *zap.Logger,
) {
	// Repositories
	tenantRepo := repository.NewTenantRepository(db)
	quotaRepo := repository.NewTenantQuotaRepository(db)
	brandRepo := repository.NewTenantBrandRepository(db)
	paymentRepo := repository.NewTenantPaymentConfigRepository(db)
	auditRepo := repository.NewAuditLogRepository(db)
	domainRepo := repository.NewTenantDomainRepository(db)

	// Services
	auditSvc := service.NewAuditLogService(auditRepo, logger)
	initSvc := service.NewTenantInitService(tenantRepo, brandRepo, rdb, jwtManager, encryptor, logger)
	lifecycleSvc := service.NewTenantLifecycleService(tenantRepo, quotaRepo, auditSvc, initSvc, logger)
	quotaSvc := service.NewTenantQuotaService(quotaRepo, auditSvc, rdb, logger)
	brandSvc := service.NewTenantBrandService(brandRepo, auditSvc, logger)
	paymentSvc := service.NewTenantPaymentConfigService(paymentRepo, auditSvc, encryptor, logger)

	// Handlers
	tenantH := NewTenantHandler(lifecycleSvc, logger)
	quotaH := NewTenantQuotaHandler(quotaSvc, logger)
	brandH := NewTenantBrandHandler(brandSvc, logger)
	paymentH := NewTenantPaymentConfigHandler(paymentSvc, logger)
	auditH := NewTenantAuditLogHandler(auditSvc, logger)

	platform := rg.Group("/platform")
	platform.Use(middleware.AuthRequired(jwtManager))
	{
		// ── Platform-admin tenant lifecycle management ───────────────────
		adminTenants := platform.Group("/tenants")
		adminTenants.Use(middleware.RBACAny("tenant:list", "tenant:manage"))
		{
			adminTenants.POST("", middleware.RBACRequired("tenant:manage"), tenantH.CreateTenant)
			adminTenants.GET("", tenantH.ListTenants)
			adminTenants.GET("/:id", tenantH.GetTenant)
			adminTenants.PUT("/:id", middleware.RBACRequired("tenant:manage"), tenantH.UpdateTenant)
		adminTenants.POST("/:id/status", middleware.RBACRequired("tenant:manage"), tenantH.ChangeStatus)
		adminTenants.POST("/:id/renew", middleware.RBACRequired("tenant:manage"), tenantH.Renew)
		adminTenants.POST("/:id/retry-init", middleware.RBACRequired("tenant:manage"), tenantH.RetryInit)

		adminTenants.GET("/:id/quotas", quotaH.GetQuotas)
			adminTenants.PUT("/:id/quotas/:type", middleware.RBACRequired("tenant:manage"), quotaH.AdjustQuota)

			adminTenants.GET("/:id/brand", brandH.GetBrand)
			adminTenants.PUT("/:id/brand", middleware.RBACRequired("tenant:manage"), brandH.UpdateBrand)

			adminTenants.GET("/:id/payment-configs", paymentH.GetPaymentConfigs)
			adminTenants.PUT("/:id/payment-configs/:channel", middleware.RBACRequired("tenant:manage"), paymentH.UpdatePaymentConfig)
			adminTenants.POST("/:id/payment-configs/:channel/review", middleware.RBACRequired("tenant:manage"), paymentH.ReviewPaymentConfig)

			adminTenants.GET("/:id/audit-logs", auditH.GetAuditLogs)

			// Multiple-domain support (R146)
			RegisterDomainRoutes(adminTenants, domainRepo, logger)
		}

		// ── Tenant-admin self-service (current tenant resolved from JWT) ─
		myTenant := platform.Group("/tenant")
		{
			myTenant.GET("/quotas", quotaH.GetMyQuotas)
			myTenant.GET("/brand", brandH.GetMyBrand)
			myTenant.PUT("/brand", middleware.RBACAny("tenant:brand:manage", "tenant:manage"), brandH.UpdateMyBrand)
			myTenant.GET("/payment-configs", paymentH.GetMyPaymentConfigs)
			myTenant.PUT("/payment-configs/:channel", middleware.RBACAny("tenant:payment:manage", "tenant:manage"), paymentH.UpdateMyPaymentConfig)
			myTenant.GET("/audit-logs", auditH.GetMyAuditLogs)
		}
	}
}
