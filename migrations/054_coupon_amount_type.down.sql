BEGIN;

ALTER TABLE coupon
    ALTER COLUMN discount_amount TYPE DECIMAL(10,2) USING (discount_amount / 100.0)::DECIMAL(10,2),
    ALTER COLUMN discount_rate TYPE DECIMAL(5,2) USING (discount_rate / 100.0)::DECIMAL(5,2),
    ALTER COLUMN discount_cap TYPE DECIMAL(10,2) USING (discount_cap / 100.0)::DECIMAL(10,2),
    ALTER COLUMN min_consumption TYPE DECIMAL(10,2) USING (min_consumption / 100.0)::DECIMAL(10,2);

COMMIT;
