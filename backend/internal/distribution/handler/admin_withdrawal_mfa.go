// T178b: MFA enforcement for distributor withdrawal approval flow.
//
// This file adds MFA verification to distributor withdrawal operations:
// - Withdrawal approval
// - Withdrawal rejection
// - Batch withdrawal processing
//
// These operations require TOTP verification per constitution §III.
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/travel-booking/server/backend/internal/shared/middleware"
)

// WithdrawalMFAOperation defines a withdrawal operation requiring MFA.
type WithdrawalMFAOperation struct {
	Path        string
	Method      string
	Action      string
	Description string
}

// WithdrawalMFAConfig returns MFA enforcement rules for withdrawal operations.
func WithdrawalMFAConfig() []WithdrawalMFAOperation {
	return []WithdrawalMFAOperation{
		{
			Path:        "/api/v2/admin/distributors/withdrawals/:id/approve",
			Method:      "POST",
			Action:      "withdrawal_approve",
			Description: "分销商提现审批通过",
		},
		{
			Path:        "/api/v2/admin/distributors/withdrawals/:id/reject",
			Method:      "POST",
			Action:      "withdrawal_reject",
			Description: "分销商提现审批拒绝",
		},
		{
			Path:        "/api/v2/admin/distributors/withdrawals/batch-approve",
			Method:      "POST",
			Action:      "withdrawal_batch_approve",
			Description: "分销商提现批量审批",
		},
	}
}

// WithdrawalMFAEnforcementMiddleware returns a Gin middleware that enforces MFA
// for distributor withdrawal operations.
func WithdrawalMFAEnforcementMiddleware() gin.HandlerFunc {
	config := WithdrawalMFAConfig()

	return func(c *gin.Context) {
		for _, op := range config {
			if c.Request.Method == op.Method && pathMatchWithdrawal(c.Request.URL.Path, op.Path) {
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

				c.Set("mfa_verified", true)
				c.Set("mfa_action", op.Action)
				break
			}
		}
		c.Next()
	}
}

func pathMatchWithdrawal(actual, pattern string) bool {
	actualSegs := splitSegs(actual)
	patternSegs := splitSegs(pattern)
	if len(actualSegs) != len(patternSegs) {
		return false
	}
	for i, ps := range patternSegs {
		if len(ps) > 0 && ps[0] == ':' {
			continue
		}
		if ps != actualSegs[i] {
			return false
		}
	}
	return true
}

func splitSegs(path string) []string {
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
