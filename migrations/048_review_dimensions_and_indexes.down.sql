-- Migration 052: rollback review dimension ratings and indexes

BEGIN;

DROP INDEX IF EXISTS idx_product_origin_city;
DROP INDEX IF EXISTS idx_departure_price_status;
DROP INDEX IF EXISTS idx_departure_date_status;

ALTER TABLE product_review DROP COLUMN IF EXISTS guide_rating;
ALTER TABLE product_review DROP COLUMN IF EXISTS transport_rating;
ALTER TABLE product_review DROP COLUMN IF EXISTS accommodation_rating;
ALTER TABLE product_review DROP COLUMN IF EXISTS itinerary_rating;
ALTER TABLE product_review DROP COLUMN IF EXISTS service_rating;

COMMIT;
