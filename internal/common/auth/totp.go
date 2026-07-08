// Package auth provides TOTP (Time-based One-Time Password) MFA functionality.
//
// Implements RFC 6238 TOTP with 6-digit codes and 30-second windows using
// the github.com/pquerna/otp library.
// Used for admin MFA enrollment and verification per FR-030.
package auth

import (
	"fmt"

	"github.com/pquerna/otp/totp"
)

const (
	// TOTPDigits is the number of digits in a TOTP code.
	TOTPDigits = 6
	// TOTPPeriod is the time step in seconds.
	TOTPPeriod = 30
	// TOTPSkew is the number of time steps to check before/after current.
	TOTPSkew = 1
)

// TOTPService handles TOTP secret generation, QR URL creation, and code verification.
type TOTPService struct {
	issuer string
}

// NewTOTPService creates a new TOTP service.
func NewTOTPService(issuer string) *TOTPService {
	return &TOTPService{issuer: issuer}
}

// GenerateSecret generates a random TOTP secret (160 bits, base32-encoded).
func (s *TOTPService) GenerateSecret() (string, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      s.issuer,
		AccountName: "default",
	})
	if err != nil {
		return "", fmt.Errorf("generate TOTP secret: %w", err)
	}
	return key.Secret(), nil
}

// GenerateQRCodeURL generates an otpauth:// URL for QR code scanning.
// The URL follows the Key URI Format specification.
func (s *TOTPService) GenerateQRCodeURL(secret, accountName string) string {
	return fmt.Sprintf(
		"otpauth://totp/%s:%s?secret=%s&issuer=%s&digits=%d&period=%d",
		s.issuer,
		accountName,
		secret,
		s.issuer,
		TOTPDigits,
		TOTPPeriod,
	)
}

// VerifyCode verifies a TOTP code against the secret.
// Checks the current time window and ±1 window for clock drift tolerance.
func (s *TOTPService) VerifyCode(secret, code string) bool {
	return totp.Validate(code, secret)
}
