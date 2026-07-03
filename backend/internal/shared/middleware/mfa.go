// Package middleware provides shared HTTP middleware for the travel booking platform.
// T178: MFA (TOTP) configuration and enforcement middleware.
//
// This middleware enforces MFA verification for sensitive admin operations:
// - Supplier audit (product approval, settlement approval)
// - Distribution withdrawal approval
// - Financial operations (refund, export, permission changes)
// - Data export operations
package middleware

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// MFAConfig defines which operations require MFA verification.
type MFAConfig struct {
	// RequiredPaths lists URL path prefixes that require MFA.
	RequiredPaths []string
	// RequiredRoles lists roles that must use MFA for sensitive operations.
	RequiredRoles []string
	// TOTPWindowSize is the number of 30-second windows to check (default: 1).
	TOTPWindowSize int
	// SkipMFARoles lists roles that bypass MFA (e.g., read-only roles).
	SkipMFARoles []string
}

// DefaultMFAConfig returns the default MFA configuration per constitution §III.
// MFA is required for: supplier auditor, distribution manager, finance, admin.
func DefaultMFAConfig() *MFAConfig {
	return &MFAConfig{
		RequiredPaths: []string{
			"/api/v2/admin/suppliers/",        // Supplier audit operations
			"/api/v2/admin/distributors/",      // Distribution management
			"/api/v2/admin/finance/",           // Financial operations
			"/api/v2/admin/refunds/",           // Refund approval
			"/api/v2/admin/permissions/",       // Permission changes
			"/api/v2/admin/export/",            // Data export
			"/api/v2/supplier/settlements/",    // Settlement approval
			"/api/v2/distributor/withdrawals/", // Withdrawal approval
		},
		RequiredRoles: []string{
			"admin",
			"supplier_auditor",
			"distribution_manager",
			"finance",
			"supplier",     // for settlement confirmation
			"distributor",  // for withdrawal operations
		},
		TOTPWindowSize: 1,
		SkipMFARoles:   []string{"viewer", "readonly"},
	}
}

// MFAMiddleware returns a Gin middleware that enforces TOTP-based MFA.
func MFAMiddleware(config *MFAConfig) gin.HandlerFunc {
	if config == nil {
		config = DefaultMFAConfig()
	}

	return func(c *gin.Context) {
		// Check if this path requires MFA
		if !requiresMFA(c.Request.URL.Path, config.RequiredPaths) {
			c.Next()
			return
		}

		// Check if the user's role requires MFA
		role := c.GetString("role")
		if !roleRequiresMFA(role, config.RequiredRoles) {
			c.Next()
			return
		}

		// Check if role is exempt from MFA
		if roleIsExempt(role, config.SkipMFARoles) {
			c.Next()
			return
		}

		// Extract TOTP code from header
		totpCode := c.GetHeader("X-MFA-Code")
		if totpCode == "" {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    40301,
				"message": "MFA verification required. Please provide X-MFA-Code header.",
			})
			c.Abort()
			return
		}

		// Validate TOTP code
		userSecret := c.GetString("mfa_secret") // Set during auth
		if !ValidateTOTP(userSecret, totpCode, config.TOTPWindowSize) {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    40302,
				"message": "Invalid MFA code. Please check your authenticator app.",
			})
			c.Abort()
			return
		}

		// MFA verified, record in audit log
		c.Set("mfa_verified", true)
		c.Set("mfa_verified_at", time.Now().Format(time.RFC3339))
		c.Next()
	}
}

// requiresMFA checks if the given path matches any of the required MFA paths.
func requiresMFA(path string, requiredPaths []string) bool {
	for _, prefix := range requiredPaths {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

// roleRequiresMFA checks if the user's role is in the MFA-required list.
func roleRequiresMFA(role string, requiredRoles []string) bool {
	for _, r := range requiredRoles {
		if r == role {
			return true
		}
	}
	return false
}

// roleIsExempt checks if the role is exempt from MFA.
func roleIsExempt(role string, exemptRoles []string) bool {
	for _, r := range exemptRoles {
		if r == role {
			return true
		}
	}
	return false
}

// ValidateTOTP validates a TOTP code against a secret.
// The secret should be base32-encoded.
// window is the number of 30-second windows to check on each side.
func ValidateTOTP(secret, code string, window int) bool {
	if secret == "" || code == "" {
		return false
	}

	// Decode base32 secret
	secretBytes, err := base32.StdEncoding.DecodeString(strings.ToUpper(secret))
	if err != nil {
		return false
	}

	// Get current time step (30-second intervals)
	now := time.Now().Unix()
	timeStep := now / 30

	// Check current window and adjacent windows
	for i := -window; i <= window; i++ {
		if generateTOTP(secretBytes, timeStep+int64(i)) == code {
			return true
		}
	}
	return false
}

// generateTOTP generates a 6-digit TOTP code for the given time step.
func generateTOTP(secret []byte, timeStep int64) string {
	// Convert time step to bytes
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, uint64(timeStep))

	// HMAC-SHA1
	mac := hmac.New(sha1.New, secret)
	mac.Write(buf)
	hash := mac.Sum(nil)

	// Dynamic truncation
	offset := hash[len(hash)-1] & 0x0F
	code := binary.BigEndian.Uint32(hash[offset:offset+4]) & 0x7FFFFFFF

	// Format as 6-digit code
	return fmt.Sprintf("%06d", code%1000000)
}

// GenerateMFASecret generates a new base32-encoded secret for TOTP setup.
func GenerateMFASecret() string {
	// Generate 20 random bytes
	secret := make([]byte, 20)
	for i := range secret {
		secret[i] = byte(time.Now().UnixNano() >> (i * 8) % 256)
	}
	return base32.StdEncoding.EncodeToString(secret)
}

// MFARequiredRoles returns the list of roles that require MFA per constitution §III.
// This is used by the admin UI to show MFA setup prompts.
func MFARequiredRoles() []string {
	return []string{
		"admin",
		"supplier_auditor",  // 供应商审核员
		"distribution_manager", // 分销管理员
		"finance",           // 财务人员
	}
}

// SensitiveOperations lists operations that always require MFA regardless of path.
var SensitiveOperations = []string{
	"supplier_audit_approve",     // 供应商审核通过
	"supplier_audit_reject",      // 供应商审核拒绝
	"settlement_approve",         // 结算审批
	"withdrawal_approve",         // 提现审批
	"withdrawal_reject",          // 提现拒绝
	"refund_approve",             // 退款审批
	"permission_grant",           // 权限授予
	"permission_revoke",          // 权限撤销
	"data_export",                // 数据导出
	"commission_rule_change",     // 佣金规则变更
	"financial_report_export",    // 财务报表导出
}
