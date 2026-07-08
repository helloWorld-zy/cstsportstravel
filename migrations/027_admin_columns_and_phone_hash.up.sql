-- Migration 027: Admin user missing columns (R002) + phone blind-index columns (R008)
--
-- R002: AdminUser model references password_changed_at/login_fail_count/
-- locked_until, none of which existed in admin_user, so real INSERT/UPDATE
-- statements would fail with "column does not exist".
--
-- R008: phone numbers are a constitution-mandated encrypted-at-rest field.
-- Since AES-256-GCM uses a random IV, the ciphertext is different every time
-- even for the same phone number, so a UNIQUE/lookup index cannot be built on
-- the encrypted column directly. phone_hash stores a deterministic HMAC-SHA256
-- blind index used for uniqueness + exact-match lookup instead.

BEGIN;

ALTER TABLE admin_user ADD COLUMN IF NOT EXISTS password_changed_at TIMESTAMPTZ;
ALTER TABLE admin_user ADD COLUMN IF NOT EXISTS login_fail_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE admin_user ADD COLUMN IF NOT EXISTS locked_until TIMESTAMPTZ;

ALTER TABLE admin_user ADD COLUMN IF NOT EXISTS phone_hash VARCHAR(64);
CREATE INDEX IF NOT EXISTS idx_admin_user_phone_hash ON admin_user (phone_hash);

ALTER TABLE user_account ADD COLUMN IF NOT EXISTS phone_hash VARCHAR(64);
-- Replace the plaintext-phone unique index with one on the blind index; the
-- application now stores an AES-256-GCM ciphertext in "phone" (non-unique by
-- construction), so uniqueness must be enforced on phone_hash instead.
DROP INDEX IF EXISTS idx_user_phone;
ALTER TABLE user_account DROP CONSTRAINT IF EXISTS user_account_phone_key;
CREATE UNIQUE INDEX IF NOT EXISTS uk_user_account_phone_hash ON user_account (phone_hash);

ALTER TABLE frequent_traveller ADD COLUMN IF NOT EXISTS phone_hash VARCHAR(64);
CREATE INDEX IF NOT EXISTS idx_frequent_traveller_phone_hash ON frequent_traveller (phone_hash);

COMMIT;
