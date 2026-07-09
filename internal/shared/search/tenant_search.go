// Package search provides tenant-isolated Meilisearch operations.
// Index naming: products_tenant_{tenant_id}
// All search queries automatically filter by tenant_id.
package search

import "fmt"

// TenantSearch provides Meilisearch index operations with tenant isolation.
type TenantSearch struct {
	// In production, this would hold a Meilisearch client reference.
	// For now, we define the interface and key naming conventions.
}

// NewTenantSearch creates a new TenantSearch.
func NewTenantSearch() *TenantSearch {
	return &TenantSearch{}
}

// IndexName generates a tenant-isolated Meilisearch index name.
// Format: {entity}_tenant_{tenant_id}
func (s *TenantSearch) IndexName(tenantID int64, entity string) string {
	return fmt.Sprintf("%s_tenant_%d", entity, tenantID)
}

// ProductIndexName returns the product index name for a tenant.
func (s *TenantSearch) ProductIndexName(tenantID int64) string {
	return s.IndexName(tenantID, "products")
}

// SuggestionsIndexName returns the tenant-scoped suggestion index name.
func (s *TenantSearch) SuggestionsIndexName(tenantID int64) string {
	return s.IndexName(tenantID, "suggestions")
}

// FilterExpression generates a tenant_id filter for Meilisearch queries.
// Used in search requests: filter = ["tenant_id = 1"]
func (s *TenantSearch) FilterExpression(tenantID int64) string {
	return fmt.Sprintf("tenant_id = %d", tenantID)
}
