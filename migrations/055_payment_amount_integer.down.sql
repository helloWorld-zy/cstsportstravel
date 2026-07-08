BEGIN;

ALTER TABLE main_order
    ALTER COLUMN deposit_amount TYPE DECIMAL(12,2) USING COALESCE(deposit_amount, 0)::DECIMAL(12,2),
    ALTER COLUMN balance_amount TYPE DECIMAL(12,2) USING COALESCE(balance_amount, 0)::DECIMAL(12,2),
    ALTER COLUMN coupon_discount TYPE DECIMAL(10,2) USING COALESCE(coupon_discount, 0)::DECIMAL(10,2),
    ALTER COLUMN activity_discount TYPE DECIMAL(10,2) USING COALESCE(activity_discount, 0)::DECIMAL(10,2);

COMMIT;
