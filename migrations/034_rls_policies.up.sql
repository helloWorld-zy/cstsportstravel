-- Migration 034: Enable PostgreSQL Row Level Security (RLS) on all business tables
-- Uses app.current_tenant as the session variable for tenant isolation
-- Super管理员通过 bypass_rls 属性绕过RLS

-- ============================================================
-- Helper: Enable RLS and create tenant isolation policy on a table
-- ============================================================

-- Cruise domain tables
ALTER TABLE cruise_line ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON cruise_line
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);

ALTER TABLE cruise_ship ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON cruise_ship
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);

ALTER TABLE cabin_category ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON cabin_category
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);

ALTER TABLE cabin_room ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON cabin_room
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);

ALTER TABLE cruise_facility ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON cruise_facility
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);

ALTER TABLE sailing ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON sailing
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);

ALTER TABLE port_of_call ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON port_of_call
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);

ALTER TABLE cabin_price ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON cabin_price
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);

ALTER TABLE cabin_inventory ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON cabin_inventory
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);

-- NOTE: check_in_document, ship_ticket, check_in_reminder, and cruise_refund_rule
-- already had ENABLE ROW LEVEL SECURITY + a tenant_isolation policy created by
-- migrations 017/018/019/020 respectively. PostgreSQL's CREATE POLICY has no
-- IF NOT EXISTS clause, so repeating those statements here (as this migration
-- originally did) fails with "policy already exists", which aborted this
-- entire migration's transaction and silently rolled back RLS enablement for
-- every table below (R034). We only FORCE RLS for those four tables further
-- down; their ENABLE/POLICY setup is intentionally not repeated here.

-- Analytics domain tables
ALTER TABLE analytics_daily_sales ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON analytics_daily_sales
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);

ALTER TABLE user_rfm ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON user_rfm
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);

-- Order + Product domain tables (tenant_id backfilled by migrations 023/024;
-- see R009/R016/R014 — the previous version of this block used a reflective
-- DO $$ ... $$ EXECUTE that checked for table names "products"/"orders", but
-- the real tables are named "product"/"main_order", so the condition never
-- matched and RLS was silently never enabled here even after tenant_id existed).
ALTER TABLE product ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON product
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);

ALTER TABLE main_order ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON main_order
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);

-- Force RLS for table owners (superuser bypass is controlled by bypass_rls attribute)
ALTER TABLE cruise_line FORCE ROW LEVEL SECURITY;
ALTER TABLE cruise_ship FORCE ROW LEVEL SECURITY;
ALTER TABLE cabin_category FORCE ROW LEVEL SECURITY;
ALTER TABLE cabin_room FORCE ROW LEVEL SECURITY;
ALTER TABLE cruise_facility FORCE ROW LEVEL SECURITY;
ALTER TABLE sailing FORCE ROW LEVEL SECURITY;
ALTER TABLE port_of_call FORCE ROW LEVEL SECURITY;
ALTER TABLE cabin_price FORCE ROW LEVEL SECURITY;
ALTER TABLE cabin_inventory FORCE ROW LEVEL SECURITY;
ALTER TABLE check_in_document FORCE ROW LEVEL SECURITY;
ALTER TABLE ship_ticket FORCE ROW LEVEL SECURITY;
ALTER TABLE check_in_reminder FORCE ROW LEVEL SECURITY;
ALTER TABLE cruise_refund_rule FORCE ROW LEVEL SECURITY;
ALTER TABLE analytics_daily_sales FORCE ROW LEVEL SECURITY;
ALTER TABLE user_rfm FORCE ROW LEVEL SECURITY;
ALTER TABLE product FORCE ROW LEVEL SECURITY;
ALTER TABLE main_order FORCE ROW LEVEL SECURITY;

-- Note: tenant table itself does NOT have RLS (it's platform-level, not tenant-scoped)
-- Note: tenant_quota, tenant_brand, tenant_payment_config are managed at platform level
--       and use explicit tenant_id filtering in application code, not RLS
