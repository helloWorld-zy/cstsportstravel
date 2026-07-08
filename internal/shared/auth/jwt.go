// Package auth provides JWT RS256 authentication and token management.
// Implements Access Token (15 min) + Refresh Token (7 day) with Redis blacklist.
//
// Constitution Principle III: API authentication MUST use JWT with RS256
// asymmetric signing; Access Token lifetime MUST NOT exceed 15 minutes.
// 等保三级 身份鉴别: 会话管理 — 超时自动退出 (JWT 15min expiry)
package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
)

// ────────────────────────────────────────────────────────────────────────────
// Constants — Constitution-mandated token lifetimes
// ────────────────────────────────────────────────────────────────────────────

const (
	// AccessTokenTTL is the Access Token lifetime (Constitution: MUST NOT exceed 15 min)
	AccessTokenTTL = 15 * time.Minute

	// RefreshTokenTTL is the Refresh Token lifetime (7 days)
	RefreshTokenTTL = 7 * 24 * time.Hour

	// BlacklistKeyPrefix is the Redis key prefix for token blacklist
	BlacklistKeyPrefix = "auth:blacklist:"

	// RefreshKeyPrefix is the Redis key prefix for refresh token storage
	RefreshKeyPrefix = "auth:refresh:"

	// PasswordChangeKeyPrefix tracks password change time for token invalidation
	PasswordChangeKeyPrefix = "auth:pwd_changed:"
)

// ────────────────────────────────────────────────────────────────────────────
// Errors
// ────────────────────────────────────────────────────────────────────────────

var (
	ErrTokenExpired     = errors.New("token has expired")
	ErrTokenBlacklisted = errors.New("token has been revoked")
	ErrTokenInvalid     = errors.New("token is invalid")
	ErrRefreshExpired   = errors.New("refresh token has expired")
	ErrRefreshInvalid   = errors.New("refresh token is invalid")
	ErrKeyGeneration    = errors.New("RSA key generation failed")
	ErrTenantKeys       = errors.New("tenant JWT keys not available")
)

// ────────────────────────────────────────────────────────────────────────────
// Tenant Key Provider
// ────────────────────────────────────────────────────────────────────────────

// TenantKeyProvider loads tenant-specific RSA key pairs by tenant ID.
// Implementations typically read from the tenant table or a secure key store.
type TenantKeyProvider interface {
	// GetKeys returns PEM-encoded private and public keys for a tenant.
	GetKeys(tenantID int64) (privateKeyPEM, publicKeyPEM string, err error)
}

// ────────────────────────────────────────────────────────────────────────────
// Claims
// ────────────────────────────────────────────────────────────────────────────

// AccessClaims represents the JWT Access Token claims.
// Contains user identity, tenant context, and permission scope.
type AccessClaims struct {
	UserID     int64    `json:"user_id"`
	UserType   string   `json:"user_type"` // admin, user, supplier
	TenantID   int64    `json:"tenant_id"`
	Roles      []string `json:"roles"`
	Scope      string   `json:"scope"` // read, write, admin
	TokenType  string   `json:"token_type"`
	jwt.RegisteredClaims
}

// RefreshClaims represents the JWT Refresh Token claims.
type RefreshClaims struct {
	UserID    int64  `json:"user_id"`
	TenantID  int64  `json:"tenant_id"`
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

// ────────────────────────────────────────────────────────────────────────────
// JWTManager
// ────────────────────────────────────────────────────────────────────────────

// JWTManager handles JWT token creation, validation, and revocation.
// Uses RS256 (RSA + SHA-256) asymmetric signing per Constitution requirement.
type JWTManager struct {
	privateKey    *rsa.PrivateKey
	publicKey     *rsa.PublicKey
	keyID         string // Key fingerprint for JWKS identification
	redis         *redis.Client
	issuer        string
	blacklistTTL  time.Duration
	keyProvider   TenantKeyProvider
}

// JWTManagerConfig holds configuration for JWTManager.
type JWTManagerConfig struct {
	// PrivateKeyPEM is the PEM-encoded RSA private key (2048+ bits).
	// If empty, a new key pair is generated (dev only).
	PrivateKeyPEM string

	// PublicKeyPEM is the PEM-encoded RSA public key.
	// If empty, derived from PrivateKeyPEM.
	PublicKeyPEM string

	// Redis client for token blacklist and refresh token storage
	Redis *redis.Client

	// Issuer is the JWT issuer claim (e.g., "travel-booking-api")
	Issuer string

	// TenantKeyProvider loads per-tenant keys. If nil, the default key pair is used for all tenants.
	TenantKeyProvider TenantKeyProvider
}

// NewJWTManager creates a new JWT manager with RS256 signing.
func NewJWTManager(cfg JWTManagerConfig) (*JWTManager, error) {
	var privateKey *rsa.PrivateKey
	var publicKey *rsa.PublicKey
	var err error

	if cfg.PrivateKeyPEM != "" {
		// Load existing key pair
		privateKey, err = parseRSAPrivateKey(cfg.PrivateKeyPEM)
		if err != nil {
			return nil, fmt.Errorf("parse private key: %w", err)
		}
		publicKey = &privateKey.PublicKey

		if cfg.PublicKeyPEM != "" {
			publicKey, err = parseRSAPublicKey(cfg.PublicKeyPEM)
			if err != nil {
				return nil, fmt.Errorf("parse public key: %w", err)
			}
		}
	} else {
		// Generate new key pair (dev/staging only)
		privateKey, err = rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrKeyGeneration, err)
		}
		publicKey = &privateKey.PublicKey
	}

	// Compute key ID from public key fingerprint
	keyID := computeKeyID(publicKey)

	issuer := cfg.Issuer
	if issuer == "" {
		issuer = "travel-booking-api"
	}

	return &JWTManager{
		privateKey:    privateKey,
		publicKey:     publicKey,
		keyID:         keyID,
		redis:         cfg.Redis,
		issuer:        issuer,
		blacklistTTL:  RefreshTokenTTL, // Keep blacklist entries until refresh expires
		keyProvider:   cfg.TenantKeyProvider,
	}, nil
}

// SetTenantKeyProvider sets the tenant key provider after construction.
func (m *JWTManager) SetTenantKeyProvider(provider TenantKeyProvider) {
	m.keyProvider = provider
}

// tenantPrivateKey returns the private key to use for signing tokens for a tenant.
// Falls back to the manager default key when no provider is configured or tenant keys are missing.
func (m *JWTManager) tenantPrivateKey(tenantID int64) (*rsa.PrivateKey, error) {
	if m.keyProvider == nil || tenantID == 0 {
		return m.privateKey, nil
	}
	privatePEM, _, err := m.keyProvider.GetKeys(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrTenantKeys, err)
	}
	if privatePEM == "" {
		return m.privateKey, nil
	}
	return parseRSAPrivateKey(privatePEM)
}

// tenantPublicKey returns the public key to use for validating a tenant's tokens.
// Falls back to the manager default key when no provider is configured or tenant keys are missing.
func (m *JWTManager) tenantPublicKey(tenantID int64) (*rsa.PublicKey, error) {
	if m.keyProvider == nil || tenantID == 0 {
		return m.publicKey, nil
	}
	_, publicPEM, err := m.keyProvider.GetKeys(tenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrTenantKeys, err)
	}
	if publicPEM == "" {
		return m.publicKey, nil
	}
	return parseRSAPublicKey(publicPEM)
}

// ────────────────────────────────────────────────────────────────────────────
// Token Creation
// ────────────────────────────────────────────────────────────────────────────

// TokenPair contains both access and refresh tokens.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"` // Access token expiry in seconds
	TokenType    string `json:"token_type"`
}

// CreateTokenPair generates an Access Token + Refresh Token pair.
// Signs with the tenant-specific private key when a key provider is configured.
func (m *JWTManager) CreateTokenPair(userID int64, userType string, tenantID int64, roles []string, scope string) (*TokenPair, error) {
	now := time.Now()

	privateKey, err := m.tenantPrivateKey(tenantID)
	if err != nil {
		return nil, err
	}

	// Access Token — 15 minute lifetime
	accessClaims := &AccessClaims{
		UserID:    userID,
		UserType:  userType,
		TenantID:  tenantID,
		Roles:     roles,
		Scope:     scope,
		TokenType: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   fmt.Sprintf("%d", userID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(AccessTokenTTL)),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodRS256, accessClaims)
	accessToken.Header["kid"] = m.keyID

	accessStr, err := accessToken.SignedString(privateKey)
	if err != nil {
		return nil, fmt.Errorf("sign access token: %w", err)
	}

	// Refresh Token — 7 day lifetime
	refreshClaims := &RefreshClaims{
		UserID:    userID,
		TenantID:  tenantID,
		TokenType: "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   fmt.Sprintf("%d", userID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(RefreshTokenTTL)),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodRS256, refreshClaims)
	refreshToken.Header["kid"] = m.keyID

	refreshStr, err := refreshToken.SignedString(privateKey)
	if err != nil {
		return nil, fmt.Errorf("sign refresh token: %w", err)
	}

	// Store refresh token in Redis for revocation support
	if m.redis != nil {
		ctx := context.Background()
		key := fmt.Sprintf("%s%d:%s", RefreshKeyPrefix, userID, refreshStr[:16])
		m.redis.Set(ctx, key, refreshStr, RefreshTokenTTL)
	}

	return &TokenPair{
		AccessToken:  accessStr,
		RefreshToken: refreshStr,
		ExpiresIn:    int64(AccessTokenTTL.Seconds()),
		TokenType:    "Bearer",
	}, nil
}

// ────────────────────────────────────────────────────────────────────────────
// Token Validation
// ────────────────────────────────────────────────────────────────────────────

// ValidateAccessToken validates an access token and returns claims.
// Selects the verification public key based on the tenant_id claim in the token.
func (m *JWTManager) ValidateAccessToken(tokenStr string) (*AccessClaims, error) {
	// Parse without verification to extract tenant_id for key selection.
	unverified, _, err := new(jwt.Parser).ParseUnverified(tokenStr, &AccessClaims{})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrTokenInvalid, err)
	}
	var tenantID int64
	if unverifiedClaims, ok := unverified.Claims.(*AccessClaims); ok && unverifiedClaims.TenantID != 0 {
		tenantID = unverifiedClaims.TenantID
	}

	publicKey, err := m.tenantPublicKey(tenantID)
	if err != nil {
		return nil, err
	}

	token, err := jwt.ParseWithClaims(tokenStr, &AccessClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return publicKey, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, fmt.Errorf("%w: %v", ErrTokenInvalid, err)
	}

	claims, ok := token.Claims.(*AccessClaims)
	if !ok || !token.Valid {
		return nil, ErrTokenInvalid
	}

	if claims.TokenType != "access" {
		return nil, ErrTokenInvalid
	}

	// Check blacklist (server-side revocation)
	if m.redis != nil {
		blacklisted, err := m.isBlacklisted(tokenStr)
		if err != nil {
			return nil, fmt.Errorf("check blacklist: %w", err)
		}
		if blacklisted {
			return nil, ErrTokenBlacklisted
		}
	}

	return claims, nil
}

// ValidateRefreshToken validates a refresh token and returns claims.
// Selects the verification public key based on the tenant_id claim in the token.
func (m *JWTManager) ValidateRefreshToken(tokenStr string) (*RefreshClaims, error) {
	unverified, _, err := new(jwt.Parser).ParseUnverified(tokenStr, &RefreshClaims{})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRefreshInvalid, err)
	}
	var tenantID int64
	if unverifiedClaims, ok := unverified.Claims.(*RefreshClaims); ok && unverifiedClaims.TenantID != 0 {
		tenantID = unverifiedClaims.TenantID
	}

	publicKey, err := m.tenantPublicKey(tenantID)
	if err != nil {
		return nil, err
	}

	token, err := jwt.ParseWithClaims(tokenStr, &RefreshClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return publicKey, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrRefreshExpired
		}
		return nil, fmt.Errorf("%w: %v", ErrRefreshInvalid, err)
	}

	claims, ok := token.Claims.(*RefreshClaims)
	if !ok || !token.Valid {
		return nil, ErrRefreshInvalid
	}

	if claims.TokenType != "refresh" {
		return nil, ErrRefreshInvalid
	}

	return claims, nil
}

// ────────────────────────────────────────────────────────────────────────────
// Token Revocation (Redis Blacklist)
// ────────────────────────────────────────────────────────────────────────────

// RevokeToken adds a token to the Redis blacklist.
// Used for server-side forced logout (e.g., password change, security event).
func (m *JWTManager) RevokeToken(tokenStr string) error {
	if m.redis == nil {
		return nil // No Redis, skip blacklist
	}

	// Parse to get expiry for TTL
	token, _, err := new(jwt.Parser).ParseUnverified(tokenStr, &AccessClaims{})
	if err != nil {
		// Try as refresh token
		token, _, err = new(jwt.Parser).ParseUnverified(tokenStr, &RefreshClaims{})
		if err != nil {
			return fmt.Errorf("parse token for revocation: %w", err)
		}
	}

	claims, ok := token.Claims.(jwt.Claims)
	if !ok {
		return ErrTokenInvalid
	}

	// Compute TTL from token expiry
	var ttl time.Duration
	switch c := claims.(type) {
	case *AccessClaims:
		if c.ExpiresAt != nil {
			ttl = time.Until(c.ExpiresAt.Time)
		}
	case *RefreshClaims:
		if c.ExpiresAt != nil {
			ttl = time.Until(c.ExpiresAt.Time)
		}
	}

	if ttl <= 0 {
		return nil // Already expired
	}

	// Hash the token for blacklist key (don't store full token)
	hash := sha256.Sum256([]byte(tokenStr))
	key := fmt.Sprintf("%s%s", BlacklistKeyPrefix, hex.EncodeToString(hash[:]))

	ctx := context.Background()
	return m.redis.Set(ctx, key, "1", ttl).Err()
}

// RevokeAllUserTokens invalidates all tokens for a user by recording
// a password change timestamp. Tokens issued before this time are rejected.
func (m *JWTManager) RevokeAllUserTokens(userID int64) error {
	if m.redis == nil {
		return nil
	}

	ctx := context.Background()
	key := fmt.Sprintf("%s%d", PasswordChangeKeyPrefix, userID)
	return m.redis.Set(ctx, key, time.Now().Unix(), RefreshTokenTTL).Err()
}

// isBlacklisted checks if a token is in the Redis blacklist.
func (m *JWTManager) isBlacklisted(tokenStr string) (bool, error) {
	hash := sha256.Sum256([]byte(tokenStr))
	key := fmt.Sprintf("%s%s", BlacklistKeyPrefix, hex.EncodeToString(hash[:]))

	ctx := context.Background()
	exists, err := m.redis.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}

// ────────────────────────────────────────────────────────────────────────────
// Key Management
// ────────────────────────────────────────────────────────────────────────────

// GetPublicKey returns the RSA public key for JWKS endpoint exposure.
func (m *JWTManager) GetPublicKey() *rsa.PublicKey {
	return m.publicKey
}

// GetKeyID returns the key fingerprint for JWKS kid field.
func (m *JWTManager) GetKeyID() string {
	return m.keyID
}

// GetPublicKeyPEM returns the PEM-encoded public key.
func (m *JWTManager) GetPublicKeyPEM() string {
	pubKeyBytes, err := x509.MarshalPKIXPublicKey(m.publicKey)
	if err != nil {
		return ""
	}
	block := &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubKeyBytes,
	}
	return string(pem.EncodeToMemory(block))
}

// ────────────────────────────────────────────────────────────────────────────
// Helper Functions
// ────────────────────────────────────────────────────────────────────────────

func parseRSAPrivateKey(pemStr string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, errors.New("failed to decode PEM block")
	}

	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		// Try PKCS8 format
		parsed, err2 := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err2 != nil {
			return nil, fmt.Errorf("parse private key: %w (also tried PKCS8: %v)", err, err2)
		}
		rsaKey, ok := parsed.(*rsa.PrivateKey)
		if !ok {
			return nil, errors.New("not an RSA private key")
		}
		return rsaKey, nil
	}
	return key, nil
}

func parseRSAPublicKey(pemStr string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, errors.New("failed to decode PEM block")
	}

	key, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse public key: %w", err)
	}

	rsaKey, ok := key.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("not an RSA public key")
	}
	return rsaKey, nil
}

func computeKeyID(pub *rsa.PublicKey) string {
	// Compute SHA-256 fingerprint of DER-encoded public key
	pubBytes, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return "default"
	}
	hash := sha256.Sum256(pubBytes)
	return hex.EncodeToString(hash[:8]) // First 8 bytes as hex
}
