-- Migration 062 down: revert N006 fixes
--
-- NOTE: Reverting the phone column type to VARCHAR(20) will fail if any stored
-- ciphertext exceeds 20 characters. This down migration is provided for
-- development rollback only and should not be run against production data that
-- has already stored encrypted phone numbers.

BEGIN;

ALTER TABLE order_traveller ALTER COLUMN phone TYPE VARCHAR(20);
ALTER TABLE frequent_traveller ALTER COLUMN phone TYPE VARCHAR(20);
ALTER TABLE distributor ALTER COLUMN phone TYPE VARCHAR(20);
ALTER TABLE admin_user ALTER COLUMN phone TYPE VARCHAR(20);
ALTER TABLE user_account ALTER COLUMN phone TYPE VARCHAR(20);

ALTER TABLE user_account DROP COLUMN IF EXISTS last_login_at;
ALTER TABLE user_account DROP COLUMN IF EXISTS id_card_hash;

COMMIT;
