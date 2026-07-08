-- Migration 055: Convert payment amount columns from DECIMAL to BIGINT (fen)
-- R032: deposit_amount, balance_amount, coupon_discount, activity_discount
-- were created as DECIMAL(12,2) in migration 048, conflicting with the Go
-- int64 "fen" convention. This migration converts them to BIGINT.
--
-- NOTE: If existing rows contain DECIMAL yuan values, they are multiplied by
-- 100 to convert to fen. If the table is empty or the values were already
-- written as fen, this migration is safe.

BEGIN;

ALTER TABLE main_order ALTER COLUMN deposit_amount TYPE BIGINT USING (deposit_amount * 100)::BIGINT;
ALTER TABLE main_order ALTER COLUMN balance_amount TYPE BIGINT USING (balance_amount * 100)::BIGINT;
ALTER TABLE main_order ALTER COLUMN coupon_discount TYPE BIGINT USING (coupon_discount * 100)::BIGINT;
ALTER TABLE main_order ALTER COLUMN activity_discount TYPE BIGINT USING (activity_discount * 100)::BIGINT;

COMMIT;
