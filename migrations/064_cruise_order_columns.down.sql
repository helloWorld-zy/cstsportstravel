-- Migration 064 down: revert cruise-specific columns and restore original inland-only constraints.
-- Note: this will fail if any cruise order rows have NULL product_id/departure_id.

BEGIN;

DROP INDEX IF EXISTS idx_main_order_cruise_cabin_category;
DROP INDEX IF EXISTS idx_main_order_cruise_sailing;

ALTER TABLE main_order
    DROP CONSTRAINT IF EXISTS main_order_cruise_cabin_category_fkey,
    DROP CONSTRAINT IF EXISTS main_order_cruise_sailing_fkey,
    DROP CONSTRAINT IF EXISTS main_order_product_departure_check;

ALTER TABLE main_order
    DROP COLUMN IF EXISTS cruise_cabin_category_id,
    DROP COLUMN IF EXISTS cruise_sailing_id;

-- Restore NOT NULL and original foreign keys. Only safe if all rows have valid values.
ALTER TABLE main_order
    ALTER COLUMN product_id SET NOT NULL,
    ALTER COLUMN departure_id SET NOT NULL;

ALTER TABLE main_order
    ADD CONSTRAINT main_order_product_id_fkey FOREIGN KEY (product_id) REFERENCES product(id),
    ADD CONSTRAINT main_order_departure_id_fkey FOREIGN KEY (departure_id) REFERENCES departure_date(id);

COMMIT;
