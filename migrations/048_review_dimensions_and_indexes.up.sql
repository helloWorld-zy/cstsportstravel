-- Migration 052: Add review dimension ratings, optimize product/departure indexes

BEGIN;

-- R117: dimension rating columns for product_review
ALTER TABLE product_review ADD COLUMN IF NOT EXISTS service_rating INTEGER;
ALTER TABLE product_review ADD COLUMN IF NOT EXISTS itinerary_rating INTEGER;
ALTER TABLE product_review ADD COLUMN IF NOT EXISTS accommodation_rating INTEGER;
ALTER TABLE product_review ADD COLUMN IF NOT EXISTS transport_rating INTEGER;
ALTER TABLE product_review ADD COLUMN IF NOT EXISTS guide_rating INTEGER;

COMMENT ON COLUMN product_review.service_rating IS '服务评分 1-5';
COMMENT ON COLUMN product_review.itinerary_rating IS '行程评分 1-5';
COMMENT ON COLUMN product_review.accommodation_rating IS '住宿评分 1-5';
COMMENT ON COLUMN product_review.transport_rating IS '交通评分 1-5';
COMMENT ON COLUMN product_review.guide_rating IS '导游评分 1-5';

-- R121: indexes for departure_date subqueries used in price/departure filters
CREATE INDEX IF NOT EXISTS idx_departure_date_status ON departure_date (status, departure_date);
CREATE INDEX IF NOT EXISTS idx_departure_price_status ON departure_date (status, adult_price);

-- R122: index for origin_city filter
CREATE INDEX IF NOT EXISTS idx_product_origin_city ON product (origin_city);

COMMIT;
