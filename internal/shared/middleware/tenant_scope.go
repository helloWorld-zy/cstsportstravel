// Package middleware provides shared middleware for multi-tenant RLS support.
package middleware

import (
	"gorm.io/gorm"
)

// TenantScope returns a GORM scope that automatically injects tenant_id filtering.
// This provides application-layer data isolation on top of PostgreSQL RLS.
// Usage: db.Scopes(TenantScope(tenantID)).Find(&results)
func TenantScope(tenantID int64) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("tenant_id = ?", tenantID)
	}
}

// TenantCreateScope returns a GORM scope that sets tenant_id on Create operations.
// Used with db.Scopes(TenantCreateScope(tenantID)).Create(&entity)
func TenantCreateScope(tenantID int64) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Set("tenant_id", tenantID)
	}
}
