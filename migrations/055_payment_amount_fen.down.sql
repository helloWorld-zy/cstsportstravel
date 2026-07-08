-- Migration 055 (down): Revert payment amount columns from BIGINT to DECIMAL(12,2)

BEGIN;

ALTER TABLE main_order ALTER COLUMN deposit_amount TYPE DECIMAL(12,2) USING (deposit_amount / 100.0)::DECIMAL(12,2);
ALTER TABLE main_order ALTER COLUMN balance_amount TYPE DECIMAL(12,2) USING (balance_amount / 100.0)::DECIMAL(12,2);
ALTER TABLE main_order ALTER COLUMN coupon_discount TYPE DECIMAL(10,2) USING (coupon_discount / 100.0)::DECIMAL(10,2);
ALTER TABLE main_order ALTER COLUMN activity_discount TYPE DECIMAL(10,2) USING (activity_discount / 100.0)::DECIMAL(10,2);

COMMIT;
