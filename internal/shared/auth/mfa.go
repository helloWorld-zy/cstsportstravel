// Package auth provides MFA (Multi-Factor Authentication) implementation.
// Supports password + SMS/TOTP with login failure lockout.
//
// Constitution Principle III: Sensitive administrative operations MUST require
// MFA verification.
// 等保三级 身份鉴别:
//   - 登录失败处理: 5次失败后锁定15分钟 (表9-1 #3)
//   - 双因素认证: 重要操作需双因素 (表9-1 #5)
//   - 口令更换周期: 90天强制更换 (表9-1 #6)
package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// ────────────────────────────────────────────────────────────────────────────
// Constants — 等保三级 mandatory security policies
// ────────────────────────────────────────────────────────────────────────────

const (
	// MaxLoginAttempts is the max failed login attempts before lockout
	// 等保三级 身份鉴别: 5次失败后锁定15分钟 (表9-1 #3)
	MaxLoginAttempts = 5

	// LockoutDuration is the account lockout duration
	// 等保三级 身份鉴别: 锁定15分钟 (表9-1 #3)
	LockoutDuration = 15 * time.Minute

	// PasswordExpireDays is the password expiration period
	// 等保三级 身份鉴别: 90天强制更换 (表9-1 #6)
	PasswordExpireDays = 90

	// PasswordMinLength is the minimum password length
	// 等保三级 身份鉴别: 密码>=8位 (表9-1 #2)
	PasswordMinLength = 8

	// SMSCodeLength is the SMS verification code length
	SMSCodeLength = 6

	// SMSCodeTTL is the SMS code expiration time
	SMSCodeTTL = 5 * time.Minute

	// TOTPPeriod is the TOTP time step in seconds
	TOTPPeriod = 30

	// TOTPDigits is the number of digits in TOTP code
	TOTPDigits = 6

	// Redis key prefixes
	lockoutKeyPrefix    = "auth:lockout:"
	smsCodeKeyPrefix    = "auth:sms:"
	totpSecretKeyPrefix = "auth:totp:"
	pwdChangeKeyPrefix  = "auth:pwd_changed:"
	loginAttemptPrefix  = "auth:login_attempts:"
)

// ────────────────────────────────────────────────────────────────────────────
// Errors
// ────────────────────────────────────────────────────────────────────────────

var (
	ErrAccountLocked      = errors.New("account is locked due to too many failed attempts")
	ErrInvalidSMSCode     = errors.New("invalid or expired SMS code")
	ErrInvalidTOTPCode    = errors.New("invalid TOTP code")
	ErrPasswordExpired    = errors.New("password has expired, must change")
	ErrPasswordTooShort   = fmt.Errorf("password must be at least %d characters", PasswordMinLength)
	ErrPasswordNoUpper    = errors.New("password must contain at least one uppercase letter")
	ErrPasswordNoLower    = errors.New("password must contain at least one lowercase letter")
	ErrPasswordNoDigit    = errors.New("password must contain at least one digit")
	ErrPasswordNoSpecial  = errors.New("password must contain at least one special character")
	ErrMFANotEnabled      = errors.New("MFA is not enabled for this user")
	ErrMFARequired        = errors.New("MFA verification required for this operation")
)

// ────────────────────────────────────────────────────────────────────────────
// MFA Method Types
// ────────────────────────────────────────────────────────────────────────────

// MFAMethod defines the type of MFA.
type MFAMethod string

const (
	MFAMethodSMS  MFAMethod = "sms"  // SMS verification code
	MFAMethodTOTP MFAMethod = "totp" // Time-based OTP (Google Authenticator)
	MFAMethodBoth MFAMethod = "both" // Both SMS and TOTP (admin high security)
)

// ────────────────────────────────────────────────────────────────────────────
// MFAManager
// ────────────────────────────────────────────────────────────────────────────

// MFAManager handles MFA operations: SMS codes, TOTP, login lockout.
type MFAManager struct {
	redis *redis.Client
}

// NewMFAManager creates a new MFA manager.
func NewMFAManager(redisClient *redis.Client) *MFAManager {
	return &MFAManager{redis: redisClient}
}

// ────────────────────────────────────────────────────────────────────────────
// Login Lockout (等保三级: 5次失败锁定15分钟)
// ────────────────────────────────────────────────────────────────────────────

// LoginAttempt records a login attempt and checks lockout status.
// Returns (remainingAttempts, locked, error).
func (m *MFAManager) LoginAttempt(ctx context.Context, identifier string, success bool) (int, bool, error) {
	if m.redis == nil {
		return MaxLoginAttempts, false, nil
	}

	lockKey := lockoutKeyPrefix + identifier
	attemptKey := loginAttemptPrefix + identifier

	// Check if account is currently locked
	locked, err := m.redis.Exists(ctx, lockKey).Result()
	if err != nil {
		return 0, false, fmt.Errorf("check lockout: %w", err)
	}
	if locked > 0 {
		return 0, true, ErrAccountLocked
	}

	if success {
		// Reset attempt counter on successful login
		m.redis.Del(ctx, attemptKey)
		return MaxLoginAttempts, false, nil
	}

	// Increment failed attempt counter
	count, err := m.redis.Incr(ctx, attemptKey).Result()
	if err != nil {
		return 0, false, fmt.Errorf("increment attempts: %w", err)
	}

	// Set TTL on attempt counter (auto-reset after lockout period)
	m.redis.Expire(ctx, attemptKey, LockoutDuration)

	remaining := MaxLoginAttempts - int(count)
	if remaining <= 0 {
		// Lock the account
		m.redis.Set(ctx, lockKey, "1", LockoutDuration)
		return 0, true, ErrAccountLocked
	}

	return remaining, false, nil
}

// IsLocked checks if an account is currently locked.
func (m *MFAManager) IsLocked(ctx context.Context, identifier string) (bool, error) {
	if m.redis == nil {
		return false, nil
	}

	locked, err := m.redis.Exists(ctx, lockoutKeyPrefix+identifier).Result()
	if err != nil {
		return false, err
	}
	return locked > 0, nil
}

// Unlock manually unlocks an account (admin action).
func (m *MFAManager) Unlock(ctx context.Context, identifier string) error {
	if m.redis == nil {
		return nil
	}

	pipe := m.redis.Pipeline()
	pipe.Del(ctx, lockoutKeyPrefix+identifier)
	pipe.Del(ctx, loginAttemptPrefix+identifier)
	_, err := pipe.Exec(ctx)
	return err
}

// GetRemainingAttempts returns the remaining login attempts before lockout.
func (m *MFAManager) GetRemainingAttempts(ctx context.Context, identifier string) (int, error) {
	if m.redis == nil {
		return MaxLoginAttempts, nil
	}

	count, err := m.redis.Get(ctx, loginAttemptPrefix+identifier).Int()
	if err == redis.Nil {
		return MaxLoginAttempts, nil
	}
	if err != nil {
		return 0, err
	}

	remaining := MaxLoginAttempts - count
	if remaining < 0 {
		remaining = 0
	}
	return remaining, nil
}

// ────────────────────────────────────────────────────────────────────────────
// SMS Verification Code
// ────────────────────────────────────────────────────────────────────────────

// GenerateSMSCode generates a random 6-digit SMS verification code.
func (m *MFAManager) GenerateSMSCode() (string, error) {
	max := big.NewInt(1000000) // 000000 to 999999
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", fmt.Errorf("generate SMS code: %w", err)
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// StoreSMSCode stores an SMS code in Redis with TTL.
func (m *MFAManager) StoreSMSCode(ctx context.Context, phone, code string) error {
	if m.redis == nil {
		return nil
	}
	key := smsCodeKeyPrefix + phone
	return m.redis.Set(ctx, key, code, SMSCodeTTL).Err()
}

// VerifySMSCode verifies an SMS code. Returns true if valid.
// The code is consumed (deleted) after successful verification.
func (m *MFAManager) VerifySMSCode(ctx context.Context, phone, code string) (bool, error) {
	if m.redis == nil {
		return false, fmt.Errorf("SMS verification unavailable: no Redis")
	}

	key := smsCodeKeyPrefix + phone
	stored, err := m.redis.Get(ctx, key).Result()
	if err == redis.Nil {
		return false, ErrInvalidSMSCode
	}
	if err != nil {
		return false, fmt.Errorf("get SMS code: %w", err)
	}

	if !hmac.Equal([]byte(stored), []byte(code)) {
		return false, ErrInvalidSMSCode
	}

	// Consume the code (one-time use)
	m.redis.Del(ctx, key)
	return true, nil
}

// ────────────────────────────────────────────────────────────────────────────
// TOTP (Time-based One-Time Password)
// ────────────────────────────────────────────────────────────────────────────

// TOTPSecret contains the TOTP secret and related info.
type TOTPSecret struct {
	Secret    string `json:"secret"`     // Base32-encoded secret
	OTPAuth   string `json:"otpauth"`    // otpauth:// URI for QR code
	Issuer    string `json:"issuer"`     // Application name
	Account   string `json:"account"`    // User account (email/phone)
}

// GenerateTOTPSecret generates a new TOTP secret for a user.
// The secret should be shown as QR code for the user to scan with an authenticator app.
func (m *MFAManager) GenerateTOTPSecret(issuer, account string) (*TOTPSecret, error) {
	// Generate 20-byte random secret
	secretBytes := make([]byte, 20)
	if _, err := rand.Read(secretBytes); err != nil {
		return nil, fmt.Errorf("generate TOTP secret: %w", err)
	}

	secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(secretBytes)

	// Build otpauth URI for QR code
	otpauth := fmt.Sprintf("otpauth://totp/%s:%s?secret=%s&issuer=%s&digits=%d&period=%d",
		issuer, account, secret, issuer, TOTPDigits, TOTPPeriod)

	return &TOTPSecret{
		Secret:  secret,
		OTPAuth: otpauth,
		Issuer:  issuer,
		Account: account,
	}, nil
}

// StoreTOTPSecret stores the TOTP secret for a user in Redis.
func (m *MFAManager) StoreTOTPSecret(ctx context.Context, userID int64, secret string) error {
	if m.redis == nil {
		return nil
	}
	key := fmt.Sprintf("%s%d", totpSecretKeyPrefix, userID)
	// Store permanently until user disables MFA
	return m.redis.Set(ctx, key, secret, 0).Err()
}

// VerifyTOTP verifies a TOTP code against the user's stored secret.
func (m *MFAManager) VerifyTOTP(ctx context.Context, userID int64, code string) (bool, error) {
	if m.redis == nil {
		return false, fmt.Errorf("TOTP verification unavailable: no Redis")
	}

	key := fmt.Sprintf("%s%d", totpSecretKeyPrefix, userID)
	secret, err := m.redis.Get(ctx, key).Result()
	if err == redis.Nil {
		return false, ErrMFANotEnabled
	}
	if err != nil {
		return false, fmt.Errorf("get TOTP secret: %w", err)
	}

	// Validate with ±1 time step tolerance (RFC 6238)
	now := time.Now().Unix()
	for _, offset := range []int64{-TOTPPeriod, 0, TOTPPeriod} {
		expected := generateTOTP(secret, now+offset)
		if hmac.Equal([]byte(expected), []byte(code)) {
			return true, nil
		}
	}

	return false, ErrInvalidTOTPCode
}

// generateTOTP generates a TOTP code for the given time.
func generateTOTP(secret string, unixTime int64) string {
	// Decode base32 secret
	secretBytes, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(secret))
	if err != nil {
		return ""
	}

	// Compute time counter
	counter := uint64(unixTime) / uint64(TOTPPeriod)

	// Convert counter to big-endian bytes
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, counter)

	// HMAC-SHA1
	mac := hmac.New(sha1.New, secretBytes)
	mac.Write(buf)
	sum := mac.Sum(nil)

	// Dynamic truncation (RFC 4226)
	offset := sum[len(sum)-1] & 0x0f
	code := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff

	// Format to N digits
	d := code % pow10(TOTPDigits)
	return fmt.Sprintf("%0*d", TOTPDigits, d)
}

func pow10(n int) uint32 {
	result := uint32(1)
	for i := 0; i < n; i++ {
		result *= 10
	}
	return result
}

// ────────────────────────────────────────────────────────────────────────────
// Password Policy (等保三级: 8位+复杂度+90天有效期)
// ────────────────────────────────────────────────────────────────────────────

// ValidatePassword checks password against 等保三级 requirements:
// - Minimum 8 characters (表9-1 #2)
// - At least one uppercase letter
// - At least one lowercase letter
// - At least one digit
// - At least one special character
func ValidatePassword(password string) error {
	if len(password) < PasswordMinLength {
		return ErrPasswordTooShort
	}

	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, c := range password {
		switch {
		case c >= 'A' && c <= 'Z':
			hasUpper = true
		case c >= 'a' && c <= 'z':
			hasLower = true
		case c >= '0' && c <= '9':
			hasDigit = true
		default:
			hasSpecial = true
		}
	}

	if !hasUpper {
		return ErrPasswordNoUpper
	}
	if !hasLower {
		return ErrPasswordNoLower
	}
	if !hasDigit {
		return ErrPasswordNoDigit
	}
	if !hasSpecial {
		return ErrPasswordNoSpecial
	}

	return nil
}

// IsPasswordExpired checks if the password has expired (90-day policy).
// lastChanged should be the timestamp of the last password change.
func IsPasswordExpired(lastChanged time.Time) bool {
	return time.Since(lastChanged) > PasswordExpireDays*24*time.Hour
}

// RecordPasswordChange records the password change timestamp.
func (m *MFAManager) RecordPasswordChange(ctx context.Context, userID int64) error {
	if m.redis == nil {
		return nil
	}
	key := fmt.Sprintf("%s%d", pwdChangeKeyPrefix, userID)
	return m.redis.Set(ctx, key, time.Now().Unix(), 0).Err()
}

// GetPasswordChangeTime returns the last password change time.
func (m *MFAManager) GetPasswordChangeTime(ctx context.Context, userID int64) (time.Time, error) {
	if m.redis == nil {
		return time.Time{}, nil
	}
	key := fmt.Sprintf("%s%d", pwdChangeKeyPrefix, userID)
	ts, err := m.redis.Get(ctx, key).Int64()
	if err == redis.Nil {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	return time.Unix(ts, 0), nil
}

// ────────────────────────────────────────────────────────────────────────────
// MFA Requirement Check (等保三级: 敏感操作需二次确认)
// ────────────────────────────────────────────────────────────────────────────

// SensitiveOperations lists operations that require MFA verification.
// 等保三级 访问控制: 敏感操作二次授权 (表9-1 #9)
var SensitiveOperations = []string{
	"refund_approve",       // 退款审批
	"permission_change",    // 权限变更
	"data_export",          // 数据导出
	"password_change",      // 密码修改
	"tenant_status_change", // 租户状态变更
	"payment_config",       // 支付配置修改
	"bulk_delete",          // 批量删除
	"system_config",        // 系统配置修改
}

// RequiresMFA checks if an operation requires MFA verification.
func RequiresMFA(operation string) bool {
	for _, op := range SensitiveOperations {
		if op == operation {
			return true
		}
	}
	return false
}

// MFARequiredForRole checks if a role requires MFA for all admin operations.
// 等保三级: 企业管理员采用"密码 + TOTP + 短信"三因素认证
func MFARequiredForRole(roleName string) bool {
	switch roleName {
	case "super_admin", "tenant_admin":
		return true // Admin roles always require MFA
	default:
		return false
	}
}

// HashForStorage computes SHA-256 hash for storing verification codes.
// Avoids storing plaintext codes in Redis.
func HashForStorage(code string) string {
	h := sha256.Sum256([]byte(code))
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(h[:])
}
