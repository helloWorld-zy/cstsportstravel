BEGIN;

ALTER TABLE coupon
    ALTER COLUMN discount_amount TYPE BIGINT USING (discount_amount * 100)::BIGINT,
    ALTER COLUMN discount_rate TYPE BIGINT USING (discount_rate * 100)::BIGINT,
    ALTER COLUMN discount_cap TYPE BIGINT USING (discount_cap * 100)::BIGINT,
    ALTER COLUMN min_consumption TYPE BIGINT USING (min_consumption * 100)::BIGINT;

COMMENT ON COLUMN coupon.discount_amount IS '满减/现金券面额（分）';
COMMENT ON COLUMN coupon.discount_rate IS '折扣比例(%)，如 20 表示 20%';
COMMENT ON COLUMN coupon.discount_cap IS '折扣上限（分）';
COMMENT ON COLUMN coupon.min_consumption IS '最低消费门槛（分）';

COMMIT;
