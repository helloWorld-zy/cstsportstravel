-- Migration 051: MFA enrollment status columns (R005)
--
-- R005: MFA setup/verify endpoints were stubs and the middleware silently
-- allowed all sensitive operations when MFA was not enrolled. Add explicit
-- enrollment flags so the middleware can distinguish "secret stored" from
-- "MFA verified and active".

BEGIN;

ALTER TABLE admin_user ADD COLUMN IF NOT EXISTS mfa_enabled BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE admin_user ADD COLUMN IF NOT EXISTS mfa_verified_at TIMESTAMPTZ;

COMMENT ON COLUMN admin_user.mfa_enabled IS 'TOTP MFA verified and active';
COMMENT ON COLUMN admin_user.mfa_verified_at IS 'Timestamp when MFA verification completed';

COMMIT;
