-- Migration 064: Add cruise-specific columns to main_order and relax inland-only constraints.
-- Fixes R039: cruise orders must not be forced into product/departure_date foreign keys.

BEGIN;

-- Remove inland-only foreign keys so cruise orders (which use sailing/cabin_category)
-- can be inserted. The columns remain for regular tour orders.
ALTER TABLE main_order
    DROP CONSTRAINT IF EXISTS main_order_product_id_fkey,
    DROP CONSTRAINT IF EXISTS main_order_departure_id_fkey;

-- Allow NULL for cruise orders that do not reference a regular product/departure.
ALTER TABLE main_order
    ALTER COLUMN product_id DROP NOT NULL,
    ALTER COLUMN departure_id DROP NOT NULL;

-- Ensure regular tour orders still reference real products/departures at the application level;
-- keep a lightweight check that prevents accidentally storing zeros for non-cruise orders.
ALTER TABLE main_order
    DROP CONSTRAINT IF EXISTS main_order_product_departure_check;
ALTER TABLE main_order
    ADD CONSTRAINT main_order_product_departure_check
        CHECK (channel = 'cruise' OR (product_id IS NOT NULL AND departure_id IS NOT NULL));

-- Cruise-specific references.
ALTER TABLE main_order
    ADD COLUMN IF NOT EXISTS cruise_sailing_id BIGINT,
    ADD COLUMN IF NOT EXISTS cruise_cabin_category_id BIGINT;

ALTER TABLE main_order
    ADD CONSTRAINT main_order_cruise_sailing_fkey
        FOREIGN KEY (cruise_sailing_id) REFERENCES sailing(id) ON DELETE SET NULL,
    ADD CONSTRAINT main_order_cruise_cabin_category_fkey
        FOREIGN KEY (cruise_cabin_category_id) REFERENCES cabin_category(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_main_order_cruise_sailing ON main_order(cruise_sailing_id);
CREATE INDEX IF NOT EXISTS idx_main_order_cruise_cabin_category ON main_order(cruise_cabin_category_id);

COMMIT;
