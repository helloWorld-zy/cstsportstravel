// T178a: MFA enforcement for supplier workspace audit operations.
//
// This file adds MFA verification to supplier-sensitive operations:
// - Product approval/rejection
// - Settlement approval/dispute
// - Withdrawal approval/rejection
//
// These operations require TOTP verification per constitution §III.
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/travel-booking/server/backend/internal/shared/middleware"
)

// SupplierAuditMFAConfig returns MFA enforcement rules for supplier operations.
func SupplierAuditMFAConfig() *MFAEnforcementConfig {
	return &MFAEnforcementConfig{
		Operations: []MFAOperation{
			{
				Path:        "/api/v2/supplier/products/:id/approve",
				Method:      "POST",
				Action:      "product_approve",
				Description: "供应商产品审核通过",
			},
			{
				Path:        "/api/v2/supplier/products/:id/reject",
				Method:      "POST",
				Action:      "product_reject",
				Description: "供应商产品审核拒绝",
			},
			{
				Path:        "/api/v2/supplier/settlements/:id/confirm",
				Method:      "POST",
				Action:      "settlement_confirm",
				Description: "供应商结算确认",
			},
			{
				Path:        "/api/v2/supplier/settlements/:id/dispute",
				Method:      "POST",
				Action:      "settlement_dispute",
				Description: "供应商结算争议",
			},
			{
				Path:        "/api/v2/admin/suppliers/applications/:id/audit",
				Method:      "POST",
				Action:      "supplier_audit",
				Description: "供应商入驻审核",
			},
			{
				Path:        "/api/v2/supplier/withdrawals/:id/approve",
				Method:      "POST",
				Action:      "withdrawal_approve",
				Description: "供应商提现审批",
			},
		},
	}
}

// MFAOperation defines a single operation that requires MFA.
type MFAOperation struct {
	Path        string
	Method      string
	Action      string
	Description string
}

// MFAEnforcementConfig groups all MFA-required operations.
type MFAEnforcementConfig struct {
	Operations []MFAOperation
}

// SupplierMFAEnforcementMiddleware returns a Gin middleware that enforces MFA
// for supplier audit operations. This sits after the authentication middleware
// and before the actual handler.
func SupplierMFAEnforcementMiddleware() gin.HandlerFunc {
	config := SupplierAuditMFAConfig()

	return func(c *gin.Context) {
		// Check if current request matches any MFA-required operation
		for _, op := range config.Operations {
			if matchOperation(c, op) {
				// Verify MFA
				mfaCode := c.GetHeader("X-MFA-Code")
				if mfaCode == "" {
					c.JSON(http.StatusForbidden, gin.H{
						"code":    40301,
						"message": "此操作需要MFA验证，请提供X-MFA-Code请求头",
						"action":  op.Action,
					})
					c.Abort()
					return
				}

				// Validate TOTP
				mfaSecret := c.GetString("mfa_secret")
				if !middleware.ValidateTOTP(mfaSecret, mfaCode, 1) {
					c.JSON(http.StatusForbidden, gin.H{
						"code":    40302,
						"message": "MFA验证码无效，请检查认证器应用",
						"action":  op.Action,
					})
					c.Abort()
					return
				}

				// MFA verified — record in context for audit log
				c.Set("mfa_verified", true)
				c.Set("mfa_action", op.Action)
				break
			}
		}
		c.Next()
	}
}

// matchOperation checks if the current request matches the given operation.
func matchOperation(c *gin.Context, op MFAOperation) bool {
	if c.Request.Method != op.Method {
		return false
	}
	// Use Gin's route matching (simplified path prefix check)
	// In production, this would use the actual registered route pattern
	return pathMatch(c.Request.URL.Path, op.Path)
}

// pathMatch performs a simple pattern match with :param support.
func pathMatch(actual, pattern string) bool {
	// Simple implementation: match segments
	actualSegs := splitPath(actual)
	patternSegs := splitPath(pattern)
	if len(actualSegs) != len(patternSegs) {
		return false
	}
	for i, ps := range patternSegs {
		if len(ps) > 0 && ps[0] == ':' {
			continue // wildcard segment
		}
		if ps != actualSegs[i] {
			return false
		}
	}
	return true
}

func splitPath(path string) []string {
	var segs []string
	start := 0
	for i := 0; i < len(path); i++ {
		if path[i] == '/' {
			if i > start {
				segs = append(segs, path[start:i])
			}
			start = i + 1
		}
	}
	if start < len(path) {
		segs = append(segs, path[start:])
	}
	return segs
}
