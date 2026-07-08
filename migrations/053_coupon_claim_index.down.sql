-- Migration 053 down: restore the unique index that was removed in the up migration.
BEGIN;

DROP INDEX IF EXISTS idx_coupon_claim_coupon_user;
CREATE UNIQUE INDEX IF NOT EXISTS idx_coupon_claim_coupon ON coupon_claim (coupon_id, user_id);

COMMIT;
