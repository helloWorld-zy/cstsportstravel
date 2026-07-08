-- Migration 024: Add tenant_id to order/payment domain tables + enable RLS
-- Fixes R016 (main_order/sub_order/order_status_log/order_traveller/
-- payment_transaction/refund_record have no tenant isolation column at all,
-- unlike the newer visa_order table). Must run before 034_rls_policies.up.sql.
--
-- Also adds the (supplier_id, created_at) composite index on sub_order
-- recommended by R127 while the table is already being altered.

BEGIN;

ALTER TABLE main_order ADD COLUMN IF NOT EXISTS tenant_id BIGINT NOT NULL DEFAULT 0;
ALTER TABLE sub_order ADD COLUMN IF NOT EXISTS tenant_id BIGINT NOT NULL DEFAULT 0;
ALTER TABLE order_status_log ADD COLUMN IF NOT EXISTS tenant_id BIGINT NOT NULL DEFAULT 0;
ALTER TABLE order_traveller ADD COLUMN IF NOT EXISTS tenant_id BIGINT NOT NULL DEFAULT 0;
ALTER TABLE payment_transaction ADD COLUMN IF NOT EXISTS tenant_id BIGINT NOT NULL DEFAULT 0;
ALTER TABLE refund_record ADD COLUMN IF NOT EXISTS tenant_id BIGINT NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_main_order_tenant ON main_order (tenant_id, order_status);
CREATE INDEX IF NOT EXISTS idx_sub_order_tenant ON sub_order (tenant_id);
CREATE INDEX IF NOT EXISTS idx_sub_order_supplier_created ON sub_order (supplier_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_order_status_log_tenant ON order_status_log (tenant_id);
CREATE INDEX IF NOT EXISTS idx_order_traveller_tenant ON order_traveller (tenant_id);
CREATE INDEX IF NOT EXISTS idx_payment_transaction_tenant ON payment_transaction (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_refund_record_tenant ON refund_record (tenant_id, status);

ALTER TABLE main_order ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON main_order
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE main_order FORCE ROW LEVEL SECURITY;

ALTER TABLE sub_order ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON sub_order
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE sub_order FORCE ROW LEVEL SECURITY;

ALTER TABLE order_status_log ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON order_status_log
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE order_status_log FORCE ROW LEVEL SECURITY;

ALTER TABLE order_traveller ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON order_traveller
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE order_traveller FORCE ROW LEVEL SECURITY;

ALTER TABLE payment_transaction ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON payment_transaction
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE payment_transaction FORCE ROW LEVEL SECURITY;

ALTER TABLE refund_record ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON refund_record
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE refund_record FORCE ROW LEVEL SECURITY;

COMMIT;
