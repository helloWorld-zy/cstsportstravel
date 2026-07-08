-- Down migration for 023_product_tenant_id.up.sql

BEGIN;

DROP POLICY IF EXISTS tenant_isolation ON product;
DROP POLICY IF EXISTS tenant_isolation ON category;
DROP POLICY IF EXISTS tenant_isolation ON destination;
DROP POLICY IF EXISTS tenant_isolation ON product_review;

ALTER TABLE product DISABLE ROW LEVEL SECURITY;
ALTER TABLE category DISABLE ROW LEVEL SECURITY;
ALTER TABLE destination DISABLE ROW LEVEL SECURITY;
ALTER TABLE product_review DISABLE ROW LEVEL SECURITY;

DROP INDEX IF EXISTS idx_product_tenant;
DROP INDEX IF EXISTS idx_category_tenant;
DROP INDEX IF EXISTS idx_destination_tenant;
DROP INDEX IF EXISTS idx_product_review_tenant;

ALTER TABLE product DROP COLUMN IF EXISTS tenant_id;
ALTER TABLE category DROP COLUMN IF EXISTS tenant_id;
ALTER TABLE destination DROP COLUMN IF EXISTS tenant_id;
ALTER TABLE product_review DROP COLUMN IF EXISTS tenant_id;

COMMIT;
