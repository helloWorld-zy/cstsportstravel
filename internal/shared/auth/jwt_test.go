// Package auth provides JWT RS256 authentication and token management.
package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func generateTestKeyPair(t *testing.T) (privatePEM, publicPEM string) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	privBytes, err := x509.MarshalPKCS8PrivateKey(key)
	require.NoError(t, err)
	privBlock := &pem.Block{Type: "PRIVATE KEY", Bytes: privBytes}
	privatePEM = string(pem.EncodeToMemory(privBlock))

	pubBytes, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	require.NoError(t, err)
	pubBlock := &pem.Block{Type: "PUBLIC KEY", Bytes: pubBytes}
	publicPEM = string(pem.EncodeToMemory(pubBlock))
	return
}

// staticKeyProvider returns a fixed key pair for testing.
type staticKeyProvider struct {
	privatePEM string
	publicPEM  string
}

func (p *staticKeyProvider) GetKeys(tenantID int64) (string, string, error) {
	return p.privatePEM, p.publicPEM, nil
}

func TestJWTManager_TenantKeySelection(t *testing.T) {
	privatePEM, publicPEM := generateTestKeyPair(t)

	defaultManager, err := NewJWTManager(JWTManagerConfig{})
	require.NoError(t, err)

	tenantManager, err := NewJWTManager(JWTManagerConfig{
		TenantKeyProvider: &staticKeyProvider{
			privatePEM: privatePEM,
			publicPEM:  publicPEM,
		},
	})
	require.NoError(t, err)

	// Create token pair with a tenant ID.
	pair, err := tenantManager.CreateTokenPair(1, "user", 42, []string{"user"}, "read")
	require.NoError(t, err)
	assert.NotEmpty(t, pair.AccessToken)
	assert.NotEmpty(t, pair.RefreshToken)

	// Validate access token using the tenant key provider.
	claims, err := tenantManager.ValidateAccessToken(pair.AccessToken)
	require.NoError(t, err)
	assert.Equal(t, int64(1), claims.UserID)
	assert.Equal(t, int64(42), claims.TenantID)
	assert.Equal(t, "access", claims.TokenType)

	// Default manager should fail to validate tenant-signed token.
	_, err = defaultManager.ValidateAccessToken(pair.AccessToken)
	assert.Error(t, err)
}

func TestJWTManager_DefaultKeyFallback(t *testing.T) {
	manager, err := NewJWTManager(JWTManagerConfig{})
	require.NoError(t, err)

	pair, err := manager.CreateTokenPair(1, "user", 0, []string{"user"}, "read")
	require.NoError(t, err)

	claims, err := manager.ValidateAccessToken(pair.AccessToken)
	require.NoError(t, err)
	assert.Equal(t, int64(1), claims.UserID)
	assert.Equal(t, int64(0), claims.TenantID)
}
