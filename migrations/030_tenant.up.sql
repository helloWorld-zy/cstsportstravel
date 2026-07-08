-- Migration 030: Create tenant table for multi-tenant management
-- Supports lifecycle: initializing → active → expired → suspended → cancelled

CREATE TABLE IF NOT EXISTS tenant (
    id                  BIGSERIAL PRIMARY KEY,
    name                VARCHAR(100) NOT NULL,
    code                VARCHAR(50)  NOT NULL,
    industry            VARCHAR(50),
    contact_name        VARCHAR(50)  NOT NULL,
    contact_phone       VARCHAR(20)  NOT NULL,
    contact_email       VARCHAR(100),
    plan_type           VARCHAR(20)  NOT NULL,
    domain              VARCHAR(200),
    effective_from      DATE         NOT NULL,
    effective_until     DATE,
    status              VARCHAR(20)  NOT NULL DEFAULT 'initializing',
    db_mode             VARCHAR(20)  NOT NULL DEFAULT 'shared',
    db_connection_string TEXT,
    cancelled_at        TIMESTAMPTZ,
    freeze_until        TIMESTAMPTZ,
    created_at          TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ  NOT NULL DEFAULT now()
);

-- Unique constraints
CREATE UNIQUE INDEX IF NOT EXISTS uk_tenant_code ON tenant (code);
CREATE UNIQUE INDEX IF NOT EXISTS uk_tenant_domain ON tenant (domain) WHERE domain IS NOT NULL;

-- Query indexes
CREATE INDEX IF NOT EXISTS idx_tenant_status ON tenant (status);
CREATE INDEX IF NOT EXISTS idx_tenant_plan_type ON tenant (plan_type);

-- Comments
COMMENT ON TABLE tenant IS '多租户管理表，支持五种生命周期状态';
COMMENT ON COLUMN tenant.status IS 'initializing/active/expired/suspended/cancelled';
COMMENT ON COLUMN tenant.plan_type IS 'basic/standard/enterprise';
COMMENT ON COLUMN tenant.db_mode IS 'shared/dedicated';
COMMENT ON COLUMN tenant.cancelled_at IS '注销时间，注销后数据进入90天冷冻期';
COMMENT ON COLUMN tenant.freeze_until IS '冷冻期截止时间，到期后可彻底删除';
