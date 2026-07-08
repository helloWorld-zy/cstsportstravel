-- Migration 035: Create tenant_audit_log table for audit trail
-- Records all tenant status changes and critical configuration changes

CREATE TABLE IF NOT EXISTS tenant_audit_log (
    id              BIGSERIAL PRIMARY KEY,
    tenant_id       BIGINT      NOT NULL,
    action_type     VARCHAR(50) NOT NULL,
    resource_type   VARCHAR(50) NOT NULL,
    resource_id     BIGINT,
    before_state    TEXT,
    after_state     TEXT,
    operator_id     BIGINT      NOT NULL,
    operator_name   VARCHAR(100),
    reason          TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Indexes for common queries
CREATE INDEX IF NOT EXISTS idx_audit_log_tenant ON tenant_audit_log (tenant_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_log_action ON tenant_audit_log (action_type);

-- Comments
COMMENT ON TABLE tenant_audit_log IS '租户操作审计日志，保留≥6个月';
COMMENT ON COLUMN tenant_audit_log.action_type IS 'create/update/status_change/quota_change/brand_update/payment_update/domain_update/review';
COMMENT ON COLUMN tenant_audit_log.before_state IS '变更前状态JSON';
COMMENT ON COLUMN tenant_audit_log.after_state IS '变更后状态JSON';

-- R151: defense-in-depth RLS in addition to application-layer tenant_id filtering.
ALTER TABLE tenant_audit_log ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tenant_audit_log
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE tenant_audit_log FORCE ROW LEVEL SECURITY;
