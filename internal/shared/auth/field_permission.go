// Package auth provides shared RBAC helpers used across service boundaries.
package auth

// FieldPermissionChecker checks whether a set of role codes can access a
// sensitive field on a given resource. It is intentionally decoupled from the
// in-memory RBACManager so it can be injected into admin services at wiring
// time without requiring role IDs or a populated permission cache.
type FieldPermissionChecker func(roleCodes []string, resource, field string) bool

// fieldRules maps role code -> resource -> field -> allowed.
type fieldRules map[string]map[string]map[string]struct{}

// defaultFieldRules defines the built-in field-level visibility rules.
// It keeps phone numbers visible to administrative/finance roles and masks
// them for less-privileged roles, matching the historical production behavior
// in the admin order/refund services.
var defaultFieldRules = fieldRules{
	"super_admin": {
		"user":  {"*": {}},
		"order": {"*": {}},
	},
	"admin": {
		"user":  {"*": {}},
		"order": {"*": {}},
	},
	"tenant_admin": {
		"user":  {"*": {}},
		"order": {"*": {}},
	},
	"finance": {
		"user":  {"phone": {}},
		"order": {"phone": {}},
	},
	"finance_director": {
		"user":  {"phone": {}},
		"order": {"phone": {}},
	},
	"director": {
		"user":  {"phone": {}},
		"order": {"phone": {}},
	},
}

// NewFieldPermissionChecker returns a FieldPermissionChecker backed by the
// default role-code rules. The returned function is safe for concurrent use.
func NewFieldPermissionChecker() FieldPermissionChecker {
	return DefaultFieldPermissionChecker
}

// DefaultFieldPermissionChecker is the default role-code based implementation.
// It returns true when any of the supplied roles is granted access to the
// requested resource/field, and false otherwise (fail-closed).
func DefaultFieldPermissionChecker(roleCodes []string, resource, field string) bool {
	if len(roleCodes) == 0 || resource == "" || field == "" {
		return false
	}
	for _, roleCode := range roleCodes {
		if defaultFieldRules.allowed(roleCode, resource, field) {
			return true
		}
	}
	return false
}

func (r fieldRules) allowed(roleCode, resource, field string) bool {
	resources, ok := r[roleCode]
	if !ok {
		return false
	}
	fields, ok := resources[resource]
	if !ok {
		// Also allow a wildcard resource grant (e.g. super_admin on any resource).
		fields, ok = resources["*"]
		if !ok {
			return false
		}
	}
	if _, ok := fields["*"]; ok {
		return true
	}
	_, ok = fields[field]
	return ok
}
