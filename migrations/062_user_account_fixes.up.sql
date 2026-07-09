-- Migration 062: Fix missing columns and widen encrypted phone columns (N006)
--
-- user_account.id_card_hash and user_account.last_login_at are referenced by the
-- Go model but were never created in any migration, causing real INSERT/UPDATE
-- operations to fail on a fresh PostgreSQL database.
--
-- Phone numbers are stored as AES-256-GCM ciphertext (~52 characters), so the
-- original VARCHAR(20) columns are too narrow. This migration widens the phone
-- column to TEXT on all tables that store encrypted phone numbers.

BEGIN;

-- Missing user_account columns
ALTER TABLE user_account ADD COLUMN IF NOT EXISTS id_card_hash VARCHAR(64);
CREATE INDEX IF NOT EXISTS idx_user_account_id_card_hash ON user_account (id_card_hash);

ALTER TABLE user_account ADD COLUMN IF NOT EXISTS last_login_at TIMESTAMPTZ;

-- Widen encrypted phone columns from VARCHAR(20) to TEXT
ALTER TABLE user_account ALTER COLUMN phone TYPE TEXT;
ALTER TABLE admin_user ALTER COLUMN phone TYPE TEXT;
ALTER TABLE distributor ALTER COLUMN phone TYPE TEXT;
ALTER TABLE frequent_traveller ALTER COLUMN phone TYPE TEXT;
ALTER TABLE order_traveller ALTER COLUMN phone TYPE TEXT;

COMMIT;
