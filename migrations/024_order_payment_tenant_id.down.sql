-- Down migration for 024_order_payment_tenant_id.up.sql

BEGIN;

DROP POLICY IF EXISTS tenant_isolation ON main_order;
DROP POLICY IF EXISTS tenant_isolation ON sub_order;
DROP POLICY IF EXISTS tenant_isolation ON order_status_log;
DROP POLICY IF EXISTS tenant_isolation ON order_traveller;
DROP POLICY IF EXISTS tenant_isolation ON payment_transaction;
DROP POLICY IF EXISTS tenant_isolation ON refund_record;

ALTER TABLE main_order DISABLE ROW LEVEL SECURITY;
ALTER TABLE sub_order DISABLE ROW LEVEL SECURITY;
ALTER TABLE order_status_log DISABLE ROW LEVEL SECURITY;
ALTER TABLE order_traveller DISABLE ROW LEVEL SECURITY;
ALTER TABLE payment_transaction DISABLE ROW LEVEL SECURITY;
ALTER TABLE refund_record DISABLE ROW LEVEL SECURITY;

DROP INDEX IF EXISTS idx_main_order_tenant;
DROP INDEX IF EXISTS idx_sub_order_tenant;
DROP INDEX IF EXISTS idx_sub_order_supplier_created;
DROP INDEX IF EXISTS idx_order_status_log_tenant;
DROP INDEX IF EXISTS idx_order_traveller_tenant;
DROP INDEX IF EXISTS idx_payment_transaction_tenant;
DROP INDEX IF EXISTS idx_refund_record_tenant;

ALTER TABLE main_order DROP COLUMN IF EXISTS tenant_id;
ALTER TABLE sub_order DROP COLUMN IF EXISTS tenant_id;
ALTER TABLE order_status_log DROP COLUMN IF EXISTS tenant_id;
ALTER TABLE order_traveller DROP COLUMN IF EXISTS tenant_id;
ALTER TABLE payment_transaction DROP COLUMN IF EXISTS tenant_id;
ALTER TABLE refund_record DROP COLUMN IF EXISTS tenant_id;

COMMIT;
