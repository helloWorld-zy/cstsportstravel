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

ALTER TABLE check_in_document ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON check_in_document
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);

ALTER TABLE ship_ticket ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON ship_ticket
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);

ALTER TABLE check_in_reminder ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON check_in_reminder
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);

ALTER TABLE cruise_refund_rule ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON cruise_refund_rule
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);

-- Analytics domain tables
ALTER TABLE analytics_daily_sales ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON analytics_daily_sales
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);

ALTER TABLE user_rfm ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON user_rfm
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);

-- Order domain (existing tables, add RLS if tenant_id exists)
-- These tables may already have tenant_id from Phase 1
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='orders' AND column_name='tenant_id') THEN
        EXECUTE 'ALTER TABLE orders ENABLE ROW LEVEL SECURITY';
        EXECUTE 'CREATE POLICY tenant_isolation ON orders USING (tenant_id = current_setting(''app.current_tenant'')::BIGINT)';
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='products' AND column_name='tenant_id') THEN
        EXECUTE 'ALTER TABLE products ENABLE ROW LEVEL SECURITY';
        EXECUTE 'CREATE POLICY tenant_isolation ON products USING (tenant_id = current_setting(''app.current_tenant'')::BIGINT)';
    END IF;
END $$;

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

-- Note: tenant table itself does NOT have RLS (it's platform-level, not tenant-scoped)
-- Note: tenant_quota, tenant_brand, tenant_payment_config are managed at platform level
--       and use explicit tenant_id filtering in application code, not RLS
