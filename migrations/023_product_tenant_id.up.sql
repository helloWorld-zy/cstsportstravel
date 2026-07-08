-- Migration 023: Add tenant_id to product domain tables + enable RLS
-- Fixes R009 (product domain has no tenant isolation column at all) and is a
-- prerequisite for R014 (034_rls_policies referenced a non-existent "products"
-- table name; the underlying product table never had a tenant_id column to
-- begin with). Must run before 034_rls_policies.up.sql.

BEGIN;

ALTER TABLE product ADD COLUMN IF NOT EXISTS tenant_id BIGINT NOT NULL DEFAULT 0;
ALTER TABLE category ADD COLUMN IF NOT EXISTS tenant_id BIGINT NOT NULL DEFAULT 0;
ALTER TABLE destination ADD COLUMN IF NOT EXISTS tenant_id BIGINT NOT NULL DEFAULT 0;
ALTER TABLE product_review ADD COLUMN IF NOT EXISTS tenant_id BIGINT NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_product_tenant ON product (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_category_tenant ON category (tenant_id);
CREATE INDEX IF NOT EXISTS idx_destination_tenant ON destination (tenant_id);
CREATE INDEX IF NOT EXISTS idx_product_review_tenant ON product_review (tenant_id);

-- Enable row-level tenant isolation (defense in depth alongside application-layer
-- tenant_id filtering; see internal/shared/middleware/rls_hook.go for session wiring).
ALTER TABLE product ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON product
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE product FORCE ROW LEVEL SECURITY;

ALTER TABLE category ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON category
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE category FORCE ROW LEVEL SECURITY;

ALTER TABLE destination ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON destination
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE destination FORCE ROW LEVEL SECURITY;

ALTER TABLE product_review ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON product_review
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE product_review FORCE ROW LEVEL SECURITY;

COMMIT;
