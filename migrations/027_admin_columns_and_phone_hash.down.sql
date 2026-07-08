-- Down migration for 027_admin_columns_and_phone_hash.up.sql

BEGIN;

DROP INDEX IF EXISTS idx_frequent_traveller_phone_hash;
ALTER TABLE frequent_traveller DROP COLUMN IF EXISTS phone_hash;

DROP INDEX IF EXISTS uk_user_account_phone_hash;
ALTER TABLE user_account DROP COLUMN IF EXISTS phone_hash;
CREATE INDEX IF NOT EXISTS idx_user_phone ON user_account(phone);
ALTER TABLE user_account ADD CONSTRAINT user_account_phone_key UNIQUE (phone);

DROP INDEX IF EXISTS idx_admin_user_phone_hash;
ALTER TABLE admin_user DROP COLUMN IF EXISTS phone_hash;
ALTER TABLE admin_user DROP COLUMN IF EXISTS locked_until;
ALTER TABLE admin_user DROP COLUMN IF EXISTS login_fail_count;
ALTER TABLE admin_user DROP COLUMN IF EXISTS password_changed_at;

COMMIT;
