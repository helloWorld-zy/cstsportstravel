BEGIN;

-- R032: Convert payment-related amount columns from DECIMAL to BIGINT (integer cents/fen)
-- to match the Go-side int64 convention and prevent 100x amount errors.
-- Existing DECIMAL values are assumed to be in yuan and are multiplied by 100 to
-- convert to fen. Empty/null values become 0.

ALTER TABLE main_order
    ALTER COLUMN deposit_amount TYPE BIGINT USING COALESCE(deposit_amount * 100, 0)::BIGINT,
    ALTER COLUMN balance_amount TYPE BIGINT USING COALESCE(balance_amount * 100, 0)::BIGINT,
    ALTER COLUMN coupon_discount TYPE BIGINT USING COALESCE(coupon_discount * 100, 0)::BIGINT,
    ALTER COLUMN activity_discount TYPE BIGINT USING COALESCE(activity_discount * 100, 0)::BIGINT;

COMMIT;
