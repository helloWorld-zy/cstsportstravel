BEGIN;

-- R032: Convert payment-related amount columns from DECIMAL to BIGINT (integer cents/fen)
-- to match the Go-side int64 convention and prevent 100x amount errors.

ALTER TABLE main_order
    ALTER COLUMN deposit_amount TYPE BIGINT USING COALESCE(deposit_amount, 0)::BIGINT,
    ALTER COLUMN balance_amount TYPE BIGINT USING COALESCE(balance_amount, 0)::BIGINT,
    ALTER COLUMN coupon_discount TYPE BIGINT USING COALESCE(coupon_discount, 0)::BIGINT,
    ALTER COLUMN activity_discount TYPE BIGINT USING COALESCE(activity_discount, 0)::BIGINT;

COMMIT;
