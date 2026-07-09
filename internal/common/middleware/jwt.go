// Package middleware provides HTTP middleware for the Gin web framework.
package middleware

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/golang-jwt/jwt/v5"

	"github.com/travel-booking/server/internal/common/config"
)

// TokenType distinguishes access and refresh tokens.
type TokenType string

const (
	TokenTypeAccess  TokenType = "access"
	TokenTypeRefresh TokenType = "refresh"
)

// Claims extends jwt.RegisteredClaims with application-specific fields.
type Claims struct {
	jwt.RegisteredClaims
	UserID    int64    `json:"user_id"`
	UserType  string   `json:"user_type"` // "user" or "admin"
	TenantID  int64    `json:"tenant_id,omitempty"` // multi-tenant: tenant ID (0 for platform admins)
	BypassRLS bool     `json:"bypass_rls,omitempty"` // multi-tenant: super_admin bypasses RLS
	Roles     []string `json:"roles,omitempty"`
	Perms     []string `json:"perms,omitempty"`
	TokenType TokenType `json:"token_type"`
}

// TenantKeyProvider loads tenant-specific RSA key pairs by tenant ID.
// If GetKeys returns empty strings, the JWTManager falls back to its default key pair.
type TenantKeyProvider interface {
	GetKeys(tenantID int64) (privateKeyPEM, publicKeyPEM string, err error)
}

// JWTManager handles RS256 token generation and validation.
type JWTManager struct {
	privateKey    *rsa.PrivateKey
	publicKey     *rsa.PublicKey
	accessExpiry  time.Duration
	refreshExpiry time.Duration
	issuer        string
	revoker       TokenRevoker // CHK039: token blacklist support
	keyProvider   TenantKeyProvider
}

// TokenRevoker abstracts token revocation storage (e.g., Redis).
type TokenRevoker interface {
	IsRevoked(tokenID string) bool
	Revoke(tokenID string, ttl time.Duration)
}

// NewJWTManager creates a JWT manager from configuration.
// If key paths are empty, generates an in-memory key pair (development only).
func NewJWTManager(cfg config.JWTConfig, revoker ...TokenRevoker) (*JWTManager, error) {
	var privateKey *rsa.PrivateKey
	var publicKey *rsa.PublicKey
	var err error

	if cfg.PrivateKeyPath != "" && cfg.PublicKeyPath != "" {
		privateKey, err = loadPrivateKey(cfg.PrivateKeyPath)
		if err != nil {
			return nil, fmt.Errorf("load private key: %w", err)
		}
		publicKey, err = loadPublicKey(cfg.PublicKeyPath)
		if err != nil {
			return nil, fmt.Errorf("load public key: %w", err)
		}
	} else {
		// Generate ephemeral key pair for development
		privateKey, err = rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			return nil, fmt.Errorf("generate RSA key: %w", err)
		}
		publicKey = &privateKey.PublicKey
	}

	var r TokenRevoker
	if len(revoker) > 0 {
		r = revoker[0]
	}

	return &JWTManager{
		privateKey:    privateKey,
		publicKey:     publicKey,
		accessExpiry:  time.Duration(cfg.AccessExpiry) * time.Minute,
		refreshExpiry: time.Duration(cfg.RefreshExpiry) * time.Minute,
		issuer:        cfg.Issuer,
		revoker:       r,
	}, nil
}

// GenerateAccessToken creates a signed RS256 access token.
func (m *JWTManager) GenerateAccessToken(userID int64, userType string, roles, perms []string) (string, error) {
	return m.GenerateAccessTokenWithTenant(userID, userType, 0, false, roles, perms)
}

// GenerateAccessTokenWithTenant creates a signed RS256 access token with tenant context.
// tenantID=0 and bypassRLS=false for non-tenant (platform) users.
func (m *JWTManager) GenerateAccessTokenWithTenant(userID int64, userType string, tenantID int64, bypassRLS bool, roles, perms []string) (string, error) {
	now := time.Now()
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.New().String(), // CHK039: unique token ID for revocation
			Issuer:    m.issuer,
			Subject:   fmt.Sprintf("%d", userID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.accessExpiry)),
			NotBefore: jwt.NewNumericDate(now),
		},
		UserID:    userID,
		UserType:  userType,
		TenantID:  tenantID,
		BypassRLS: bypassRLS,
		Roles:     roles,
		Perms:     perms,
		TokenType: TokenTypeAccess,
	}

	privateKey, err := m.tenantPrivateKey(tenantID)
	if err != nil {
		return "", err
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(privateKey)
}

// GenerateRefreshToken creates a signed RS256 refresh token.
func (m *JWTManager) GenerateRefreshToken(userID int64, userType string) (string, error) {
	now := time.Now()
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.New().String(), // CHK039: unique token ID for revocation
			Issuer:    m.issuer,
			Subject:   fmt.Sprintf("%d", userID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.refreshExpiry)),
			NotBefore: jwt.NewNumericDate(now),
		},
		UserID:    userID,
		UserType:  userType,
		TokenType: TokenTypeRefresh,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(m.privateKey)
}

// GenerateTokenPair creates both access and refresh tokens.
func (m *JWTManager) GenerateTokenPair(userID int64, userType string, roles, perms []string) (accessToken, refreshToken string, err error) {
	accessToken, err = m.GenerateAccessToken(userID, userType, roles, perms)
	if err != nil {
		return "", "", fmt.Errorf("generate access token: %w", err)
	}

	refreshToken, err = m.GenerateRefreshToken(userID, userType)
	if err != nil {
		return "", "", fmt.Errorf("generate refresh token: %w", err)
	}

	return accessToken, refreshToken, nil
}

// ValidateToken parses and validates a JWT token, returning the claims.
func (m *JWTManager) ValidateToken(tokenStr string) (*Claims, error) {
	tenantID, err := parseTenantIDUnverified(tokenStr)
	if err != nil {
		return nil, fmt.Errorf("extract tenant id: %w", err)
	}
	publicKey, err := m.tenantPublicKey(tenantID)
	if err != nil {
		return nil, err
	}

	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return publicKey, nil
	})
	if err != nil {
		return nil, fmt.Errorf("parse token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	// CHK039: Check token blacklist (server-side revocation)
	if m.revoker != nil && m.revoker.IsRevoked(claims.ID) {
		return nil, fmt.Errorf("token has been revoked")
	}

	return claims, nil
}

// RevokeToken adds a token ID to the blacklist, effectively logging out the user.
// The token remains revoked until its original expiry time.
func (m *JWTManager) RevokeToken(tokenStr string) error {
	tenantID, err := parseTenantIDUnverified(tokenStr)
	if err != nil {
		return fmt.Errorf("extract tenant id: %w", err)
	}
	publicKey, err := m.tenantPublicKey(tenantID)
	if err != nil {
		return err
	}

	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return publicKey, nil
	})
	if err != nil {
		return fmt.Errorf("parse token for revocation: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return fmt.Errorf("invalid token claims")
	}

	if m.revoker != nil {
		// Revoke until the token's original expiry
		ttl := time.Until(claims.ExpiresAt.Time)
		if ttl > 0 {
			m.revoker.Revoke(claims.ID, ttl)
		}
	}

	return nil
}

// PublicKey returns the RSA public key for external verification.
func (m *JWTManager) PublicKey() *rsa.PublicKey {
	return m.publicKey
}

// SetTenantKeyProvider wires a per-tenant key provider. When configured,
// GenerateAccessTokenWithTenant signs tenant tokens with the tenant's own private
// key and ValidateToken selects the tenant's public key based on the tenant_id claim.
func (m *JWTManager) SetTenantKeyProvider(p TenantKeyProvider) {
	m.keyProvider = p
}

// tenantPrivateKey returns the private key to use for signing a token for tenantID.
func (m *JWTManager) tenantPrivateKey(tenantID int64) (*rsa.PrivateKey, error) {
	if tenantID == 0 || m.keyProvider == nil {
		return m.privateKey, nil
	}
	privatePEM, _, err := m.keyProvider.GetKeys(tenantID)
	if err != nil {
		return nil, fmt.Errorf("load tenant private key: %w", err)
	}
	if privatePEM == "" {
		return m.privateKey, nil
	}
	key, err := parsePrivateKeyPEM([]byte(privatePEM))
	if err != nil {
		return nil, fmt.Errorf("parse tenant private key: %w", err)
	}
	return key, nil
}

// tenantPublicKey returns the public key to use for validating a token for tenantID.
func (m *JWTManager) tenantPublicKey(tenantID int64) (*rsa.PublicKey, error) {
	if tenantID == 0 || m.keyProvider == nil {
		return m.publicKey, nil
	}
	_, publicPEM, err := m.keyProvider.GetKeys(tenantID)
	if err != nil {
		return nil, fmt.Errorf("load tenant public key: %w", err)
	}
	if publicPEM == "" {
		return m.publicKey, nil
	}
	pub, err := parsePublicKeyPEM([]byte(publicPEM))
	if err != nil {
		return nil, fmt.Errorf("parse tenant public key: %w", err)
	}
	return pub, nil
}

// parseTenantIDUnverified extracts the tenant_id claim without verifying the signature.
func parseTenantIDUnverified(tokenStr string) (int64, error) {
	token, _, err := jwt.NewParser(jwt.WithoutClaimsValidation()).ParseUnverified(tokenStr, &Claims{})
	if err != nil {
		return 0, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok {
		return 0, fmt.Errorf("invalid claims")
	}
	return claims.TenantID, nil
}

// parsePrivateKeyPEM parses an RSA private key from PEM bytes.
func parsePrivateKeyPEM(data []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("no PEM block found")
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		key, err = x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("parse private key: %w", err)
		}
	}
	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("not an RSA private key")
	}
	return rsaKey, nil
}

// parsePublicKeyPEM parses an RSA public key from PEM bytes.
func parsePublicKeyPEM(data []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("no PEM block found")
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse public key: %w", err)
	}
	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("not an RSA public key")
	}
	return rsaPub, nil
}

// loadPrivateKey reads an RSA private key from a PEM file.
func loadPrivateKey(path string) (*rsa.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("no PEM block found in %s", path)
	}

	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		// Try PKCS1 format
		key, err = x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("parse private key: %w", err)
		}
	}

	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("not an RSA private key")
	}

	return rsaKey, nil
}

// loadPublicKey reads an RSA public key from a PEM file.
func loadPublicKey(path string) (*rsa.PublicKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("no PEM block found in %s", path)
	}

	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse public key: %w", err)
	}

	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("not an RSA public key")
	}

	return rsaPub, nil
}

// GenerateKeyPairPEM generates an RSA-2048 key pair and returns PEM-encoded bytes.
// This is a utility for development setup; production keys should be generated externally.
func GenerateKeyPairPEM() (privateKeyPEM, publicKeyPEM []byte, err error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, nil, fmt.Errorf("generate key: %w", err)
	}

	privBytes, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal private key: %w", err)
	}

	privBlock := &pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: privBytes,
	}
	privateKeyPEM = pem.EncodeToMemory(privBlock)

	pubBytes, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal public key: %w", err)
	}

	pubBlock := &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubBytes,
	}
	publicKeyPEM = pem.EncodeToMemory(pubBlock)

	return privateKeyPEM, publicKeyPEM, nil
}
