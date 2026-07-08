-- Migration 051 rollback: remove MFA enrollment status columns

BEGIN;

ALTER TABLE admin_user DROP COLUMN IF EXISTS mfa_enabled;
ALTER TABLE admin_user DROP COLUMN IF EXISTS mfa_verified_at;

COMMIT;
