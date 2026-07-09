// Package handler provides HTTP handlers for the multi-tenant management domain.
package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/common/middleware"
	sharedmw "github.com/travel-booking/server/internal/shared/middleware"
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
	lifecycleSvc := service.NewTenantLifecycleService(db, tenantRepo, quotaRepo, auditSvc, initSvc, logger)
	quotaSvc := service.NewTenantQuotaService(db, quotaRepo, auditSvc, rdb, logger)
	brandSvc := service.NewTenantBrandService(db, brandRepo, auditSvc, logger)
	paymentSvc := service.NewTenantPaymentConfigService(db, paymentRepo, auditSvc, encryptor, logger)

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
		// N015: apply sharedmw.TenantContext so GetTenantID reads the claim set by
		// the JWT middleware instead of falling back to the hardcoded 1. For admin
		// users whose JWT does not carry a tenant_id but who are linked to a supplier,
		// we additionally resolve the tenant from supplier.tenant_id.
		myTenant := platform.Group("/tenant")
		myTenant.Use(sharedmw.TenantContext(logger))
		myTenant.Use(resolveTenantForAdmin(db, logger))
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

// resolveTenantForAdmin is a fallback middleware for the /platform/tenant
// self-service group. When sharedmw.TenantContext leaves tenant_id at 0 (e.g. an
// admin JWT without an explicit tenant claim), it attempts to derive the tenant
// from the admin user's supplier linkage. This closes N015: without this
// middleware, GetTenantID hardcoded-fallback to 1 meant every tenant admin
// operated on tenant 1.
func resolveTenantForAdmin(db *gorm.DB, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		if middleware.GetTenantID(c) > 0 {
			c.Next()
			return
		}

		userID := middleware.GetUserID(c)
		if userID == 0 {
			c.Next()
			return
		}

		var tenantID int64
		err := db.Raw(`
			SELECT s.tenant_id
			FROM supplier s
			JOIN admin_user au ON au.supplier_id = s.id
			WHERE au.id = ?
			LIMIT 1
		`, userID).Scan(&tenantID).Error
		if err != nil || tenantID == 0 {
			logger.Warn("cannot resolve tenant for admin self-service",
				zap.Int64("user_id", userID),
				zap.Error(err),
			)
			c.Next()
			return
		}

		c.Set(middleware.ContextKeyTenantID, tenantID)
		c.Next()
	}
}
