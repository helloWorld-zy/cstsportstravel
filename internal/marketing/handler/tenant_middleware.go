// Package handler provides HTTP handlers for the Marketing domain.
package handler

import (
	"net"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"

	sharedmw "github.com/travel-booking/server/internal/shared/middleware"
	"github.com/travel-booking/server/internal/tenant/model"
	tenantrepo "github.com/travel-booking/server/internal/tenant/repository"
)

// TenantResolver resolves tenant identity from request identifiers.
type TenantResolver interface {
	FindByID(id int64) (*model.Tenant, error)
	FindByDomain(domain string) (*model.Tenant, error)
}

type dbTenantResolver struct {
	repo *tenantrepo.TenantRepository
}

func (r *dbTenantResolver) FindByID(id int64) (*model.Tenant, error) {
	return r.repo.FindByID(id)
}

func (r *dbTenantResolver) FindByDomain(domain string) (*model.Tenant, error) {
	return r.repo.FindByDomain(domain)
}

// NewTenantResolver creates a TenantResolver backed by the application database.
func NewTenantResolver(db *gorm.DB) TenantResolver {
	return &dbTenantResolver{repo: tenantrepo.NewTenantRepository(db)}
}

// TenantResolutionMiddleware resolves tenant_id for public marketing endpoints
// that do not require authentication. It tries, in order:
//  1. X-Tenant-ID header (numeric tenant ID)
//  2. X-Tenant-Domain header
//  3. Host header (with port stripped)
//
// If no active tenant can be resolved, it falls back to tenant_id = 1 to
// preserve compatibility with single-tenant operation. The resolved tenant_id
// is written to the Gin context under the shared tenant_id key.
func TenantResolutionMiddleware(resolver TenantResolver, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := resolveTenant(c, resolver, logger)
		c.Set(sharedmw.ContextKeyTenantID, tenantID)
		c.Next()
	}
}

func resolveTenant(c *gin.Context, resolver TenantResolver, logger *zap.Logger) int64 {
	// 1. Explicit tenant ID header.
	if header := c.GetHeader("X-Tenant-ID"); header != "" {
		if id, err := strconv.ParseInt(header, 10, 64); err == nil && id > 0 {
			if tenant, err := resolver.FindByID(id); err == nil && tenantIsActive(tenant) {
				return tenant.ID
			} else if err != nil {
				logger.Warn("failed to resolve tenant by id", zap.Int64("tenant_id", id), zap.Error(err))
			}
		}
	}

	// 2. Tenant domain header or request host.
	domain := c.GetHeader("X-Tenant-Domain")
	if domain == "" {
		domain = c.Request.Host
	}
	domain = stripPort(domain)

	if domain != "" {
		if tenant, err := resolver.FindByDomain(domain); err == nil && tenantIsActive(tenant) {
			return tenant.ID
		} else if err != nil {
			logger.Warn("failed to resolve tenant by domain", zap.String("domain", domain), zap.Error(err))
		}
	}

	return 1
}

func tenantIsActive(t *model.Tenant) bool {
	return t != nil && t.Status == model.TenantStatusActive
}

func stripPort(host string) string {
	if host == "" {
		return ""
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		return h
	}
	return host
}
