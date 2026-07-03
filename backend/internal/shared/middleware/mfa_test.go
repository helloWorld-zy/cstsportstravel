package middleware

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRequiresMFA(t *testing.T) {
	paths := []string{
		"/api/v2/admin/suppliers/",
		"/api/v2/admin/distributors/",
		"/api/v2/admin/finance/",
	}

	tests := []struct {
		path     string
		expected bool
	}{
		{"/api/v2/admin/suppliers/1/audit", true},
		{"/api/v2/admin/suppliers/applications/1/audit", true},
		{"/api/v2/admin/distributors/1/audit", true},
		{"/api/v2/admin/finance/refunds", true},
		{"/api/v2/products/list", false},
		{"/api/v2/orders/1", false},
		{"/api/v2/admin/products/list", false}, // Not in MFA-required paths
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			result := requiresMFA(tt.path, paths)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestRoleRequiresMFA(t *testing.T) {
	roles := []string{"admin", "supplier_auditor", "distribution_manager", "finance"}

	assert.True(t, roleRequiresMFA("admin", roles))
	assert.True(t, roleRequiresMFA("supplier_auditor", roles))
	assert.True(t, roleRequiresMFA("finance", roles))
	assert.False(t, roleRequiresMFA("viewer", roles))
	assert.False(t, roleRequiresMFA("", roles))
}

func TestRoleIsExempt(t *testing.T) {
	exempt := []string{"viewer", "readonly"}

	assert.True(t, roleIsExempt("viewer", exempt))
	assert.True(t, roleIsExempt("readonly", exempt))
	assert.False(t, roleIsExempt("admin", exempt))
	assert.False(t, roleIsExempt("finance", exempt))
}

func TestValidateTOTP(t *testing.T) {
	// Invalid inputs
	assert.False(t, ValidateTOTP("", "123456", 1))
	assert.False(t, ValidateTOTP("secret", "", 1))
	assert.False(t, ValidateTOTP("invalid!@#", "123456", 1))
}

func TestDefaultMFAConfig(t *testing.T) {
	config := DefaultMFAConfig()
	assert.NotNil(t, config)
	assert.NotEmpty(t, config.RequiredPaths)
	assert.NotEmpty(t, config.RequiredRoles)
	assert.Equal(t, 1, config.TOTPWindowSize)
	assert.Contains(t, config.RequiredRoles, "admin")
	assert.Contains(t, config.RequiredRoles, "finance")
	assert.Contains(t, config.SkipMFARoles, "viewer")
}

func TestMFARequiredRoles(t *testing.T) {
	roles := MFARequiredRoles()
	assert.Contains(t, roles, "admin")
	assert.Contains(t, roles, "supplier_auditor")
	assert.Contains(t, roles, "distribution_manager")
	assert.Contains(t, roles, "finance")
}

func TestSensitiveOperations(t *testing.T) {
	assert.Contains(t, SensitiveOperations, "supplier_audit_approve")
	assert.Contains(t, SensitiveOperations, "withdrawal_approve")
	assert.Contains(t, SensitiveOperations, "refund_approve")
	assert.Contains(t, SensitiveOperations, "data_export")
	assert.Contains(t, SensitiveOperations, "permission_grant")
}
