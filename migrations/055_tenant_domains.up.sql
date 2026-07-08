-- Migration 055: Add tenant_domains table for multiple-domain support per tenant.
CREATE TABLE IF NOT EXISTS tenant_domain (
    id          BIGSERIAL PRIMARY KEY,
    tenant_id   BIGINT       NOT NULL REFERENCES tenant(id) ON DELETE CASCADE,
    domain      VARCHAR(200) NOT NULL,
    is_primary  BOOLEAN      NOT NULL DEFAULT false,
    ssl_enabled BOOLEAN      NOT NULL DEFAULT false,
    status      VARCHAR(20)  NOT NULL DEFAULT 'active',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS uk_tenant_domain_domain ON tenant_domain (domain) WHERE status = 'active';
CREATE UNIQUE INDEX IF NOT EXISTS uk_tenant_domain_primary ON tenant_domain (tenant_id) WHERE is_primary = true;
CREATE INDEX IF NOT EXISTS idx_tenant_domain_tenant_id ON tenant_domain (tenant_id);

COMMENT ON TABLE tenant_domain IS '租户自定义域名表，支持一个租户绑定多个域名';
