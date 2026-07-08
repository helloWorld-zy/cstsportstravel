package middleware

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/common/auth"
	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/shared/encryption"
)

// MFAResponse is the response returned when MFA verification is required.
type MFAResponse struct {
	RequireMFA bool   `json:"require_mfa"`
	Message    string `json:"message"`
}

// MFARequired returns middleware that intercepts sensitive operations and requires
// TOTP verification. The TOTP code should be sent in the X-TOTP-Code header.
//
// If the user has not enrolled in MFA, the middleware behaviour depends on
// defaultDeny:
//   - defaultDeny == true (recommended, constitution §III): sensitive operations
//     are rejected until MFA enrollment is completed.
//   - defaultDeny == false: requests are allowed through for backward compatibility.
//     This is insecure and should only be used during transitional rollout.
//
// The middleware checks:
//  1. If user has MFA enabled (admin_user.mfa_enabled = true)
//  2. If a valid TOTP code is provided in X-TOTP-Code header
//  3. Falls back to SMS verification if X-SMS-Code header is provided
func MFARequired(db *gorm.DB, encryptor *encryption.Encryptor, totpService *auth.TOTPService, defaultDeny bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)
		if userID == 0 {
			response.Unauthorized(c, "authentication required")
			c.Abort()
			return
		}

		// Check if MFA is enabled for the user
		var mfaEnabled bool
		err := db.Table("admin_user").
			Select("mfa_enabled").
			Where("id = ?", userID).
			Scan(&mfaEnabled).Error
		if err != nil {
			response.ServerError(c, "failed to check MFA status")
			c.Abort()
			return
		}

		// CHK041/R005: if MFA is not enrolled, fail closed for sensitive operations.
		// Refund approvals and permission changes must not be silently allowed.
		if !mfaEnabled {
			if defaultDeny {
				response.Fail(c, 403, response.CodeForbidden, "MFA enrollment required: complete MFA setup before performing this operation")
				c.Abort()
				return
			}
			// INSECURE fallback: allows unenrolled users through. Only enabled
			// explicitly via mfa.default_deny=false for transitional deployments.
			c.Next()
			return
		}

		// Load the encrypted TOTP secret and decrypt it before verification.
		var encryptedSecret string
		err = db.Table("admin_user").
			Select("totp_secret").
			Where("id = ?", userID).
			Scan(&encryptedSecret).Error
		if err != nil {
			response.ServerError(c, "failed to load MFA secret")
			c.Abort()
			return
		}

		if encryptor == nil {
			response.ServerError(c, "MFA encryption not configured")
			c.Abort()
			return
		}

		totpSecret, err := encryptor.Decrypt(encryptedSecret)
		if err != nil || totpSecret == "" {
			response.ServerError(c, "failed to decrypt MFA secret")
			c.Abort()
			return
		}

		// Check TOTP code from header
		totpCode := c.GetHeader("X-TOTP-Code")
		if totpCode != "" {
			if totpService.VerifyCode(totpSecret, totpCode) {
				c.Next()
				return
			}
			response.BadRequest(c, "invalid TOTP code")
			c.Abort()
			return
		}

		// Check SMS fallback code
		smsCode := c.GetHeader("X-SMS-Code")
		if smsCode != "" {
			// Validate SMS code from Redis (implementation in user service)
			// For now, return error indicating SMS verification not yet implemented
			response.BadRequest(c, "SMS verification fallback not yet available")
			c.Abort()
			return
		}

		// No verification provided
		response.Fail(c, 403, response.CodeForbidden, "MFA verification required: provide X-TOTP-Code header")
		c.Abort()
	}
}

// MFAOptional returns middleware that checks MFA but doesn't block if not enrolled.
// It sets a context key indicating whether MFA was verified.
func MFAOptional(db *gorm.DB, encryptor *encryption.Encryptor, totpService *auth.TOTPService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := GetUserID(c)
		if userID == 0 {
			c.Next()
			return
		}

		var mfaEnabled bool
		err := db.Table("admin_user").
			Select("mfa_enabled").
			Where("id = ?", userID).
			Scan(&mfaEnabled).Error
		if err != nil || !mfaEnabled {
			c.Set("mfa_verified", false)
			c.Next()
			return
		}

		var encryptedSecret string
		err = db.Table("admin_user").
			Select("totp_secret").
			Where("id = ?", userID).
			Scan(&encryptedSecret).Error
		if err != nil || encryptor == nil {
			c.Set("mfa_verified", false)
			c.Next()
			return
		}

		totpSecret, err := encryptor.Decrypt(encryptedSecret)
		if err != nil || totpSecret == "" {
			c.Set("mfa_verified", false)
			c.Next()
			return
		}

		totpCode := c.GetHeader("X-TOTP-Code")
		if totpCode != "" && totpService.VerifyCode(totpSecret, totpCode) {
			c.Set("mfa_verified", true)
		} else {
			c.Set("mfa_verified", false)
		}

		c.Next()
	}
}
