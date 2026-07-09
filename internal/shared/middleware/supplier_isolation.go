package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/supplier/model"
)

// supplierByUserResult is a minimal projection for the supplier lookup by user_id.
type supplierByUserResult struct {
	ID     int64
	Status string
}

// SupplierDataIsolation enforces supplier-level data isolation.
// It validates that the authenticated supplier can only access their own data.
// Constitution Principle III: tenant_id + supplier_id dual isolation, RLS enforcement.
// N007: supplier identity is derived server-side from the authenticated user's
// admin_user.supplier_id; the client-controllable X-Supplier-ID header is ignored.
func SupplierDataIsolation(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := GetTenantID(c)
		if tenantID == 0 {
			c.JSON(http.StatusForbidden, gin.H{"code": 1003, "message": "tenant context required"})
			c.Abort()
			return
		}

		// N007: supplier_id must be resolved from the authenticated user_id on the server.
		supplier, err := resolveSupplierForCurrentUser(db, c, tenantID)
		if err != nil || supplier == nil {
			c.JSON(http.StatusForbidden, gin.H{"code": 1003, "message": "supplier context required"})
			c.Abort()
			return
		}

		if supplier.Status != model.SupplierStatusActive {
			c.JSON(http.StatusForbidden, gin.H{"code": 1003, "message": "supplier account is not active"})
			c.Abort()
			return
		}

		c.Set(ContextKeySupplierID, supplier.ID)
		c.Set("supplier_model", supplier)
		c.Next()
	}
}

// SupplierWorkspaceAuth validates supplier workspace access.
// Used for supplier workspace APIs that require an active supplier account.
// N007: supplier identity is derived server-side from the authenticated user_id.
func SupplierWorkspaceAuth(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := GetTenantID(c)
		if tenantID == 0 {
			c.JSON(http.StatusForbidden, gin.H{"code": 1003, "message": "tenant context required"})
			c.Abort()
			return
		}

		supplier, err := resolveSupplierForCurrentUser(db, c, tenantID)
		if err != nil || supplier == nil {
			c.JSON(http.StatusForbidden, gin.H{"code": 1003, "message": "supplier workspace access denied"})
			c.Abort()
			return
		}

		if supplier.Status != model.SupplierStatusActive {
			c.JSON(http.StatusForbidden, gin.H{"code": 1003, "message": "supplier account is not active"})
			c.Abort()
			return
		}

		c.Set(ContextKeySupplierID, supplier.ID)
		c.Set("supplier_model", supplier)
		c.Next()
	}
}

// resolveSupplierForCurrentUser looks up the supplier that belongs to the
// currently authenticated admin user (admin_user.supplier_id) and the request tenant.
// It never trusts client-provided headers such as X-Supplier-ID.
func resolveSupplierForCurrentUser(db *gorm.DB, c *gin.Context, tenantID int64) (*model.Supplier, error) {
	userID := GetUserID(c)
	if userID == 0 {
		return nil, nil
	}

	var supplier model.Supplier
	err := db.Raw(`
		SELECT s.id, s.status
		FROM supplier s
		JOIN admin_user au ON au.supplier_id = s.id
		WHERE au.id = ? AND s.tenant_id = ?
		LIMIT 1
	`, userID, tenantID).Scan(&supplier).Error
	if err != nil {
		return nil, err
	}
	if supplier.ID == 0 {
		return nil, nil
	}
	return &supplier, nil
}
