BEGIN;

ALTER TABLE product DROP CONSTRAINT IF EXISTS fk_product_supplier;

DROP INDEX IF EXISTS idx_product_destination_cities_trgm;
DROP INDEX IF EXISTS idx_product_summary_trgm;
DROP INDEX IF EXISTS idx_product_name_trgm;
DROP INDEX IF EXISTS idx_product_origin_city;
DROP INDEX IF EXISTS idx_departure_price_status;

COMMIT;
