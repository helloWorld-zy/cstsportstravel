// Package middleware provides shared middleware for multi-tenant RLS support.
package middleware

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	commonmw "github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
)

const (
	// ContextKeyBypassRLS is the Gin context key indicating the user can bypass RLS.
	ContextKeyBypassRLS = "bypass_rls"
)

// TenantContext returns Gin middleware that extracts tenant_id from JWT claims
// and injects it into the request context. This is the single entry point for
// tenant identity in the multi-tenant system.
//
// The tenant_id is extracted from the JWT token claims and set in:
// 1. Gin context (for handler access via GetTenantID)
// 2. Used as the basis for SET LOCAL app.current_tenant in the RLS hook
//
// For super_admin users, bypass_rls is set to true, allowing them to access
// data across all tenants.
func TenantContext(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		claimsVal, exists := c.Get(commonmw.ContextKeyClaims)
		if !exists {
			// No claims means no auth — let downstream handle it
			c.Next()
			return
		}

		claims, ok := claimsVal.(*commonmw.Claims)
		if !ok {
			response.Unauthorized(c, "invalid token claims")
			c.Abort()
			return
		}

		// Set tenant context from JWT claims
		if claims.TenantID > 0 {
			c.Set(commonmw.ContextKeyTenantID, claims.TenantID)
		}

		// Set bypass RLS flag for super_admin
		if claims.BypassRLS {
			c.Set(ContextKeyBypassRLS, true)
		}

		c.Next()
	}
}

// GetBypassRLS checks if the current request should bypass RLS (super_admin).
func GetBypassRLS(c *gin.Context) bool {
	if v, exists := c.Get(ContextKeyBypassRLS); exists {
		if bypass, ok := v.(bool); ok {
			return bypass
		}
	}
	return false
}
