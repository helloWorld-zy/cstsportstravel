-- Down migration for 025_homepage_banner_tenant_id.up.sql

BEGIN;

DROP POLICY IF EXISTS tenant_isolation ON homepage_banner;
ALTER TABLE homepage_banner DISABLE ROW LEVEL SECURITY;
DROP INDEX IF EXISTS idx_homepage_banner_tenant;
ALTER TABLE homepage_banner DROP COLUMN IF EXISTS tenant_id;

COMMIT;
