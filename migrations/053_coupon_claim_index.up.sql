-- Migration 053: R144 - replace the overly-restrictive unique index on coupon_claim
-- with a non-unique composite index so per_user_limit > 1 can actually be honored.
BEGIN;

DROP INDEX IF EXISTS idx_coupon_claim_coupon;
CREATE INDEX IF NOT EXISTS idx_coupon_claim_coupon_user ON coupon_claim (coupon_id, user_id);

COMMIT;
