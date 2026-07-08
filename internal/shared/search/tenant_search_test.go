package search

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTenantSearch_IndexName(t *testing.T) {
	ts := NewTenantSearch()

	t.Run("product index name", func(t *testing.T) {
		assert.Equal(t, "products_tenant_42", ts.ProductIndexName(42))
	})

	t.Run("generic entity index name", func(t *testing.T) {
		assert.Equal(t, "suggestions_tenant_7", ts.IndexName(7, "suggestions"))
	})

	t.Run("negative tenant id", func(t *testing.T) {
		assert.Equal(t, "products_tenant_-1", ts.ProductIndexName(-1))
	})
}

func TestTenantSearch_FilterExpression(t *testing.T) {
	ts := NewTenantSearch()

	t.Run("generates tenant filter", func(t *testing.T) {
		assert.Equal(t, "tenant_id = 99", ts.FilterExpression(99))
	})
}

func TestTenantSearch_ProductIndexName_NoHardcodedProducts(t *testing.T) {
	// R010: ensure index name is always derived from tenant_id and never
	// a constant like "products".
	ts := NewTenantSearch()
	for tenantID := int64(1); tenantID <= 5; tenantID++ {
		want := fmt.Sprintf("products_tenant_%d", tenantID)
		assert.Equal(t, want, ts.ProductIndexName(tenantID))
	}
}
