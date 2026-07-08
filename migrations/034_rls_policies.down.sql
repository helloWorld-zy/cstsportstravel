-- Down migration for 034_rls_policies.up.sql
-- Only reverses what 034 itself enabled (cruise domain tables owned by 008-016,
-- analytics tables owned by 021-022, and product/main_order owned by 023/024).
-- check_in_document/ship_ticket/check_in_reminder/cruise_refund_rule RLS is
-- owned by migrations 017/018/019/020 respectively and reversed by their own
-- down migrations, not here (see the note in 034_rls_policies.up.sql).

BEGIN;

ALTER TABLE product DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON product;

ALTER TABLE main_order DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON main_order;

ALTER TABLE analytics_daily_sales DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON analytics_daily_sales;

ALTER TABLE user_rfm DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON user_rfm;

ALTER TABLE cruise_line DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON cruise_line;

ALTER TABLE cruise_ship DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON cruise_ship;

ALTER TABLE cabin_category DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON cabin_category;

ALTER TABLE cabin_room DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON cabin_room;

ALTER TABLE cruise_facility DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON cruise_facility;

ALTER TABLE sailing DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON sailing;

ALTER TABLE port_of_call DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON port_of_call;

ALTER TABLE cabin_price DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON cabin_price;

ALTER TABLE cabin_inventory DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON cabin_inventory;

COMMIT;
