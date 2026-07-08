BEGIN;

-- R121: Partial index to speed up price range filters on open departures.
CREATE INDEX IF NOT EXISTS idx_departure_price_status ON departure_date(status, adult_price);

-- R122: Index for origin-city filtering.
CREATE INDEX IF NOT EXISTS idx_product_origin_city ON product(origin_city);

-- R154: GIN trigram indexes for keyword/ILIKE searches on product text fields.
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE INDEX IF NOT EXISTS idx_product_name_trgm ON product USING gin (product_name gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_product_summary_trgm ON product USING gin (summary gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_product_destination_cities_trgm ON product USING gin ((destination_cities::text) gin_trgm_ops);

-- R160: Enforce referential integrity for product.supplier_id.
ALTER TABLE product
    ADD CONSTRAINT fk_product_supplier
    FOREIGN KEY (supplier_id) REFERENCES supplier(id) ON DELETE SET NULL;

COMMIT;
