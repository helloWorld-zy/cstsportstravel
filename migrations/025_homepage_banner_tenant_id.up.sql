-- Migration 025: Add tenant_id to homepage_banner + enable RLS (R055)
-- The legacy internal/admin Banner system (homepage_banner) has no tenant
-- isolation at all: any tenant admin can create/edit/delete banners seen by
-- every tenant's storefront. This adds tenant_id as defense-in-depth while
-- the newer tenant-aware marketing Banner system (see R054) is rolled out.

BEGIN;

ALTER TABLE homepage_banner ADD COLUMN IF NOT EXISTS tenant_id BIGINT NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_homepage_banner_tenant ON homepage_banner (tenant_id, status, sort_order);

ALTER TABLE homepage_banner ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON homepage_banner
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE homepage_banner FORCE ROW LEVEL SECURITY;

COMMIT;
