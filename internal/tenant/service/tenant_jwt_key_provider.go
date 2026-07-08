// Package service provides business logic for the multi-tenant management domain.
package service

import (
	"github.com/travel-booking/server/internal/shared/auth"
	"github.com/travel-booking/server/internal/shared/encryption"
	"github.com/travel-booking/server/internal/tenant/repository"
)

// TenantJWTKeyProvider loads tenant-specific JWT keys from the tenant table.
// It decrypts the private key using the shared AES-256-GCM encryptor.
type TenantJWTKeyProvider struct {
	tenantRepo *repository.TenantRepository
	encryptor  *encryption.Encryptor
}

// NewTenantJWTKeyProvider creates a new TenantJWTKeyProvider.
func NewTenantJWTKeyProvider(tenantRepo *repository.TenantRepository, encryptor *encryption.Encryptor) *TenantJWTKeyProvider {
	return &TenantJWTKeyProvider{
		tenantRepo: tenantRepo,
		encryptor:  encryptor,
	}
}

// compile-time interface check
var _ auth.TenantKeyProvider = (*TenantJWTKeyProvider)(nil)

// GetKeys returns PEM-encoded private and public keys for a tenant.
// The private key is decrypted before returning.
func (p *TenantJWTKeyProvider) GetKeys(tenantID int64) (privateKeyPEM, publicKeyPEM string, err error) {
	privateKeyPEM, publicKeyPEM, err = p.tenantRepo.GetJWTKeysByID(tenantID)
	if err != nil {
		return "", "", err
	}
	if p.encryptor != nil && privateKeyPEM != "" {
		decrypted, err := p.encryptor.Decrypt(privateKeyPEM)
		if err != nil {
			return "", "", err
		}
		privateKeyPEM = decrypted
	}
	return privateKeyPEM, publicKeyPEM, nil
}
