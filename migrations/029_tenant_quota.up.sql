-- Migration 031: Create tenant_quota table for resource quota management
-- Seven quota types per tenant: product_count, supplier_count, storage_mb,
-- admin_concurrent, monthly_orders, api_qps, domain_count

CREATE TABLE IF NOT EXISTS tenant_quota (
    id                  BIGSERIAL PRIMARY KEY,
    tenant_id           BIGINT      NOT NULL,
    quota_type          VARCHAR(50) NOT NULL,
    max_value           BIGINT      NOT NULL,
    current_value       BIGINT      NOT NULL DEFAULT 0,
    warn_threshold_pct  INTEGER     NOT NULL DEFAULT 80,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Unique constraint: one quota type per tenant
CREATE UNIQUE INDEX IF NOT EXISTS uk_tenant_quota_type ON tenant_quota (tenant_id, quota_type);

-- Comments
COMMENT ON TABLE tenant_quota IS '租户资源配额表，七项配额类型';
COMMENT ON COLUMN tenant_quota.quota_type IS 'product_count/supplier_count/storage_mb/admin_concurrent/monthly_orders/api_qps/domain_count';
COMMENT ON COLUMN tenant_quota.warn_threshold_pct IS '预警阈值百分比，默认80%';

-- R151: defense-in-depth RLS in addition to application-layer tenant_id filtering.
ALTER TABLE tenant_quota ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tenant_quota
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE tenant_quota FORCE ROW LEVEL SECURITY;
