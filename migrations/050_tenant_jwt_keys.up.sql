-- Migration 050: Persist tenant-specific JWT signing keys.
-- Per-tenant RS256 keys allow key rotation and prevent cross-tenant token forgery.

ALTER TABLE tenant
    ADD COLUMN IF NOT EXISTS jwt_private_key TEXT,
    ADD COLUMN IF NOT EXISTS jwt_public_key  TEXT;

COMMENT ON COLUMN tenant.jwt_private_key IS '租户 RSA 私钥 (PEM), AES 加密后存储';
COMMENT ON COLUMN tenant.jwt_public_key IS '租户 RSA 公钥 (PEM)';
