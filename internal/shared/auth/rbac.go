// Package auth provides RBAC (Role-Based Access Control) with three dimensions:
// function permission, data permission, and field permission.
//
// Constitution Principle III: All administrative operations MUST be protected
// by RBAC (function permission + data permission + field permission).
// 等保三级 访问控制: 最小权限 + 权限分离 + 控制粒度到按钮/API级
package auth

import (
	"errors"
	"fmt"
	"strings"
	"sync"
)

// ────────────────────────────────────────────────────────────────────────────
// Permission Types
// ────────────────────────────────────────────────────────────────────────────

// PermissionType defines the three dimensions of RBAC.
type PermissionType string

const (
	// PermFunction controls menu/button/API access (功能权限)
	PermFunction PermissionType = "function"

	// PermData controls data scope: own/department/all (数据权限)
	PermData PermissionType = "data"

	// PermField controls field-level visibility: view/edit (字段权限)
	PermField PermissionType = "field"
)

// DataScope defines the data access scope.
type DataScope string

const (
	DataScopeOwn        DataScope = "own"         // 本人数据
	DataScopeDepartment DataScope = "department"   // 本部门数据
	DataScopeTenant     DataScope = "tenant"       // 本租户全量数据
	DataScopeAll        DataScope = "all"          // 跨租户全量（超级管理员）
)

// FieldAction defines field-level actions.
type FieldAction string

const (
	FieldView FieldAction = "view" // 查看
	FieldEdit FieldAction = "edit" // 编辑
)

// ────────────────────────────────────────────────────────────────────────────
// Errors
// ────────────────────────────────────────────────────────────────────────────

var (
	ErrPermissionDenied   = errors.New("permission denied")
	ErrRoleNotFound       = errors.New("role not found")
	ErrInsufficientScope  = errors.New("insufficient data scope")
	ErrFieldAccessDenied  = errors.New("field access denied")
)

// ────────────────────────────────────────────────────────────────────────────
// Core Types
// ────────────────────────────────────────────────────────────────────────────

// Role represents a named role with hierarchical permissions.
type Role struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`         // e.g., "super_admin", "tenant_admin", "operator"
	DisplayName string   `json:"display_name"` // e.g., "超级管理员"
	TenantID    int64    `json:"tenant_id"`    // 0 = system-level role
	ParentID    int64    `json:"parent_id"`    // Parent role for inheritance
	IsSystem    bool     `json:"is_system"`    // System roles cannot be deleted
	BypassRLS   bool     `json:"bypass_rls"`   // Super admin bypasses RLS
}

// FunctionPermission controls API/menu/button access.
type FunctionPermission struct {
	ID       int64  `json:"id"`
	Code     string `json:"code"`      // e.g., "cruise:line:create", "platform:tenant:list"
	Name     string `json:"name"`
	Resource string `json:"resource"`  // e.g., "cruise_line"
	Action   string `json:"action"`    // e.g., "create", "read", "update", "delete"
}

// DataPermission controls data scope per resource.
type DataPermission struct {
	ID        int64     `json:"id"`
	RoleID    int64     `json:"role_id"`
	Resource  string    `json:"resource"`   // e.g., "order", "product"
	Scope     DataScope `json:"scope"`      // own, department, tenant, all
}

// FieldPermission controls field-level visibility.
type FieldPermission struct {
	ID       int64       `json:"id"`
	RoleID   int64       `json:"role_id"`
	Resource string      `json:"resource"` // e.g., "user", "order"
	Field    string      `json:"field"`    // e.g., "national_id", "phone", "bank_card"
	Action   FieldAction `json:"action"`   // view, edit
}

// UserPermissionSet contains all permissions for a user.
type UserPermissionSet struct {
	UserID     int64                `json:"user_id"`
	TenantID   int64                `json:"tenant_id"`
	Roles      []Role               `json:"roles"`
	Functions  []FunctionPermission `json:"functions"`
	DataScopes map[string]DataScope `json:"data_scopes"` // resource -> scope
	FieldPerms map[string][]string  `json:"field_perms"` // resource -> [field:action]
	BypassRLS  bool                 `json:"bypass_rls"`
}

// ────────────────────────────────────────────────────────────────────────────
// RBAC Manager
// ────────────────────────────────────────────────────────────────────────────

// RBACManager manages roles and permissions.
// Super admin (bypass_rls=true) bypasses all permission checks.
type RBACManager struct {
	mu          sync.RWMutex
	roles       map[int64]*Role
	roleByName  map[string]*Role
	functions   map[int64][]FunctionPermission // roleID -> permissions
	dataPerms   map[int64][]DataPermission     // roleID -> data scopes
	fieldPerms  map[int64][]FieldPermission    // roleID -> field permissions
}

// NewRBACManager creates a new RBAC manager.
func NewRBACManager() *RBACManager {
	return &RBACManager{
		roles:      make(map[int64]*Role),
		roleByName: make(map[string]*Role),
		functions:  make(map[int64][]FunctionPermission),
		dataPerms:  make(map[int64][]DataPermission),
		fieldPerms: make(map[int64][]FieldPermission),
	}
}

// ────────────────────────────────────────────────────────────────────────────
// Role Management
// ────────────────────────────────────────────────────────────────────────────

// RegisterRole registers a role in the RBAC system.
func (m *RBACManager) RegisterRole(role *Role) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.roles[role.ID] = role
	m.roleByName[role.Name] = role
}

// GetRole returns a role by ID.
func (m *RBACManager) GetRole(roleID int64) (*Role, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	r, ok := m.roles[roleID]
	return r, ok
}

// GetRoleByName returns a role by name.
func (m *RBACManager) GetRoleByName(name string) (*Role, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	r, ok := m.roleByName[name]
	return r, ok
}

// ────────────────────────────────────────────────────────────────────────────
// Permission Assignment
// ────────────────────────────────────────────────────────────────────────────

// SetFunctionPermissions sets function permissions for a role.
func (m *RBACManager) SetFunctionPermissions(roleID int64, perms []FunctionPermission) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.functions[roleID] = perms
}

// SetDataPermissions sets data scope permissions for a role.
func (m *RBACManager) SetDataPermissions(roleID int64, perms []DataPermission) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.dataPerms[roleID] = perms
}

// SetFieldPermissions sets field-level permissions for a role.
func (m *RBACManager) SetFieldPermissions(roleID int64, perms []FieldPermission) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.fieldPerms[roleID] = perms
}

// ────────────────────────────────────────────────────────────────────────────
// Permission Checks
// ────────────────────────────────────────────────────────────────────────────

// CheckFunctionPermission checks if a user has a specific function permission.
// Returns nil if authorized, error otherwise.
func (m *RBACManager) CheckFunctionPermission(userPerm *UserPermissionSet, resource, action string) error {
	if userPerm == nil {
		return ErrPermissionDenied
	}

	// Super admin bypasses all checks
	if userPerm.BypassRLS {
		return nil
	}

	code := resource + ":" + action
	for _, fn := range userPerm.Functions {
		if fn.Code == code || fn.Code == resource+":*" || fn.Code == "*:*" {
			return nil
		}
	}

	return fmt.Errorf("%w: %s:%s", ErrPermissionDenied, resource, action)
}

// CheckDataPermission checks if a user has sufficient data scope for a resource.
// Returns the effective data scope, or error if denied.
func (m *RBACManager) CheckDataPermission(userPerm *UserPermissionSet, resource string) (DataScope, error) {
	if userPerm == nil {
		return "", ErrPermissionDenied
	}

	// Super admin gets full access
	if userPerm.BypassRLS {
		return DataScopeAll, nil
	}

	scope, ok := userPerm.DataScopes[resource]
	if !ok {
		// Check wildcard
		scope, ok = userPerm.DataScopes["*"]
	}
	if !ok {
		return "", fmt.Errorf("%w: no data scope for %s", ErrInsufficientScope, resource)
	}

	return scope, nil
}

// CheckFieldPermission checks if a user can access a specific field.
// action: "view" or "edit"
func (m *RBACManager) CheckFieldPermission(userPerm *UserPermissionSet, resource, field, action string) error {
	if userPerm == nil {
		return ErrFieldAccessDenied
	}

	// Super admin bypasses field checks
	if userPerm.BypassRLS {
		return nil
	}

	key := resource + "." + field + ":" + action
	for _, perm := range userPerm.FieldPerms[resource] {
		fullKey := resource + "." + perm.Field + ":" + string(perm.Action)
		if fullKey == key || (perm.Field == "*" && string(perm.Action) == action) {
			return nil
		}
	}

	return fmt.Errorf("%w: %s.%s:%s", ErrFieldAccessDenied, resource, field, action)
}

// BuildUserPermissionSet builds a complete permission set for a user from their roles.
func (m *RBACManager) BuildUserPermissionSet(userID, tenantID int64, roleIDs []int64) *UserPermissionSet {
	m.mu.RLock()
	defer m.mu.RUnlock()

	permSet := &UserPermissionSet{
		UserID:     userID,
		TenantID:   tenantID,
		DataScopes: make(map[string]DataScope),
		FieldPerms: make(map[string][]string),
	}

	seenFunctions := make(map[string]bool)
	seenDataScope := make(map[string]DataScope)

	for _, roleID := range roleIDs {
		role, ok := m.roles[roleID]
		if !ok {
			continue
		}

		permSet.Roles = append(permSet.Roles, *role)

		if role.BypassRLS {
			permSet.BypassRLS = true
		}

		// Merge function permissions
		for _, fn := range m.functions[roleID] {
			if !seenFunctions[fn.Code] {
				seenFunctions[fn.Code] = true
				permSet.Functions = append(permSet.Functions, fn)
			}
		}

		// Merge data permissions (highest scope wins)
		for _, dp := range m.dataPerms[roleID] {
			existing, exists := seenDataScope[dp.Resource]
			if !exists || scopeRank(dp.Scope) > scopeRank(existing) {
				seenDataScope[dp.Resource] = dp.Scope
				permSet.DataScopes[dp.Resource] = dp.Scope
			}
		}

		// Merge field permissions
		for _, fp := range m.fieldPerms[roleID] {
			key := string(fp.Action) + ":" + fp.Field
			permSet.FieldPerms[fp.Resource] = appendUnique(permSet.FieldPerms[fp.Resource], key)
		}
	}

	return permSet
}

// ────────────────────────────────────────────────────────────────────────────
// Helper: Data Scope Ranking
// ────────────────────────────────────────────────────────────────────────────

func scopeRank(scope DataScope) int {
	switch scope {
	case DataScopeOwn:
		return 1
	case DataScopeDepartment:
		return 2
	case DataScopeTenant:
		return 3
	case DataScopeAll:
		return 4
	default:
		return 0
	}
}

func appendUnique(slice []string, item string) []string {
	for _, s := range slice {
		if s == item {
			return slice
		}
	}
	return append(slice, item)
}

// ────────────────────────────────────────────────────────────────────────────
// Predefined System Roles (等保三级要求: 五角色隔离设计)
// ────────────────────────────────────────────────────────────────────────────

// SystemRoleNames defines the five system roles per 等保三级 requirement.
// 权限分离: 管理员与普通用户分离 (表9-1 #8)
var SystemRoleNames = map[string]string{
	"super_admin":   "超级管理员", // bypass_rls, 全量数据+全量字段
	"tenant_admin":  "租户管理员", // 租户内全量数据
	"operator":      "运营人员",   // 本部门数据
	"supplier":      "供应商",     // 仅本供应商数据
	"user":          "普通用户",   // 仅本人数据
}

// DefaultFunctionPermissions returns default function permissions for built-in roles.
func DefaultFunctionPermissions() map[string][]FunctionPermission {
	return map[string][]FunctionPermission{
		"super_admin": {
			{Code: "*:*", Name: "全部权限", Resource: "*", Action: "*"},
		},
		"tenant_admin": {
			{Code: "cruise:*", Name: "邮轮管理", Resource: "cruise", Action: "*"},
			{Code: "order:*", Name: "订单管理", Resource: "order", Action: "*"},
			{Code: "product:*", Name: "产品管理", Resource: "product", Action: "*"},
			{Code: "user:*", Name: "用户管理", Resource: "user", Action: "*"},
			{Code: "analytics:*", Name: "数据分析", Resource: "analytics", Action: "*"},
			{Code: "marketing:*", Name: "营销管理", Resource: "marketing", Action: "*"},
			{Code: "platform:read", Name: "平台查看", Resource: "platform", Action: "read"},
		},
		"operator": {
			{Code: "cruise:read", Name: "邮轮查看", Resource: "cruise", Action: "read"},
			{Code: "cruise:update", Name: "邮轮编辑", Resource: "cruise", Action: "update"},
			{Code: "order:read", Name: "订单查看", Resource: "order", Action: "read"},
			{Code: "order:update", Name: "订单处理", Resource: "order", Action: "update"},
			{Code: "product:read", Name: "产品查看", Resource: "product", Action: "read"},
			{Code: "product:update", Name: "产品编辑", Resource: "product", Action: "update"},
			{Code: "analytics:read", Name: "数据查看", Resource: "analytics", Action: "read"},
		},
		"supplier": {
			{Code: "product:read", Name: "产品查看", Resource: "product", Action: "read"},
			{Code: "product:create", Name: "产品创建", Resource: "product", Action: "create"},
			{Code: "product:update", Name: "产品编辑", Resource: "product", Action: "update"},
			{Code: "order:read", Name: "订单查看", Resource: "order", Action: "read"},
		},
		"user": {
			{Code: "product:read", Name: "产品查看", Resource: "product", Action: "read"},
			{Code: "order:read", Name: "订单查看", Resource: "order", Action: "read"},
			{Code: "order:create", Name: "订单创建", Resource: "order", Action: "create"},
		},
	}
}

// DefaultDataPermissions returns default data scope for built-in roles.
func DefaultDataPermissions() map[string][]DataPermission {
	return map[string][]DataPermission{
		"super_admin": {
			{Resource: "*", Scope: DataScopeAll},
		},
		"tenant_admin": {
			{Resource: "*", Scope: DataScopeTenant},
		},
		"operator": {
			{Resource: "order", Scope: DataScopeDepartment},
			{Resource: "product", Scope: DataScopeTenant},
			{Resource: "cruise", Scope: DataScopeTenant},
		},
		"supplier": {
			{Resource: "product", Scope: DataScopeOwn},
			{Resource: "order", Scope: DataScopeOwn},
		},
		"user": {
			{Resource: "order", Scope: DataScopeOwn},
		},
	}
}

// DefaultFieldPermissions returns default field visibility for built-in roles.
// Sensitive fields (national_id, passport, bank_card) restricted to admin roles.
func DefaultFieldPermissions() map[string][]FieldPermission {
	return map[string][]FieldPermission{
		"super_admin": {
			{Resource: "user", Field: "*", Action: FieldView},
			{Resource: "user", Field: "*", Action: FieldEdit},
			{Resource: "order", Field: "*", Action: FieldView},
			{Resource: "order", Field: "*", Action: FieldEdit},
		},
		"tenant_admin": {
			{Resource: "user", Field: "*", Action: FieldView},
			{Resource: "user", Field: "*", Action: FieldEdit},
			{Resource: "order", Field: "*", Action: FieldView},
		},
		"operator": {
			{Resource: "user", Field: "name", Action: FieldView},
			{Resource: "user", Field: "phone", Action: FieldView},
			{Resource: "user", Field: "email", Action: FieldView},
			{Resource: "order", Field: "*", Action: FieldView},
		},
		"supplier": {
			{Resource: "user", Field: "name", Action: FieldView},
			{Resource: "order", Field: "status", Action: FieldView},
			{Resource: "order", Field: "amount", Action: FieldView},
		},
		"user": {
			{Resource: "user", Field: "name", Action: FieldView},
			{Resource: "user", Field: "phone", Action: FieldView},
			{Resource: "order", Field: "status", Action: FieldView},
		},
	}
}

// ────────────────────────────────────────────────────────────────────────────
// Sensitive Fields (等保三级 数据保密性: 字段级加密)
// ────────────────────────────────────────────────────────────────────────────

// SensitiveFields lists fields that require AES-256-GCM encryption.
// These fields MUST NOT appear in plaintext in database or logs.
var SensitiveFields = []string{
	"national_id",    // 身份证号
	"passport_number", // 护照号码
	"bank_card",      // 银行卡号
	"phone_number",   // 手机号（脱敏展示）
	"api_key",        // API密钥
	"api_secret",     // API Secret
	"private_key",    // 私钥
}

// SensitiveFieldMaskPatterns defines display masking rules.
// 等保三级 数据保密性: 展示脱敏 (表9-1 #26)
var SensitiveFieldMaskPatterns = map[string]string{
	"phone_number":    "前3后4",     // 138****1234
	"national_id":     "前6后4",     // 110101****1234
	"passport_number": "前2后2",     // AB****YZ
	"bank_card":       "前6后4",     // 622588****1234
	"email":           "前2@后",     // zh****@example.com
}

// MaskField applies masking to a sensitive field value.
func MaskField(field, value string) string {
	if value == "" {
		return ""
	}

	runes := []rune(value)
	n := len(runes)

	switch field {
	case "phone_number":
		if n >= 7 {
			return string(runes[:3]) + "****" + string(runes[n-4:])
		}
	case "national_id":
		if n >= 10 {
			return string(runes[:6]) + "****" + string(runes[n-4:])
		}
	case "passport_number":
		if n >= 4 {
			return string(runes[:2]) + "****" + string(runes[n-2:])
		}
	case "bank_card":
		if n >= 10 {
			return string(runes[:6]) + "****" + string(runes[n-4:])
		}
	case "email":
		idx := strings.Index(value, "@")
		if idx > 2 {
			return string(runes[:2]) + "****" + value[idx:]
		}
	}

	// Default: show first 2 and last 2
	if n > 4 {
		return string(runes[:2]) + strings.Repeat("*", n-4) + string(runes[n-2:])
	}
	return strings.Repeat("*", n)
}
