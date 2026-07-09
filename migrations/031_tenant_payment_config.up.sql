-- Migration 033: Create tenant_payment_config table for payment channel configuration
-- API keys are encrypted using AES-256-GCM before storage

CREATE TABLE IF NOT EXISTS tenant_payment_config (
    id                   BIGSERIAL PRIMARY KEY,
    tenant_id            BIGINT      NOT NULL,
    channel              VARCHAR(20) NOT NULL,
    is_enabled           BOOLEAN     NOT NULL DEFAULT FALSE,
    merchant_id          VARCHAR(100),
    api_key_encrypted    TEXT,
    app_id               VARCHAR(100),
    certificate_url      VARCHAR(500),
    settlement_account   VARCHAR(100),
    review_status        VARCHAR(20) NOT NULL DEFAULT 'pending',
    reviewed_by          BIGINT,
    reviewed_at          TIMESTAMPTZ,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Unique constraint: one config per channel per tenant
CREATE UNIQUE INDEX IF NOT EXISTS uk_tenant_payment_channel ON tenant_payment_config (tenant_id, channel);

-- Comments
COMMENT ON TABLE tenant_payment_config IS '租户支付渠道配置表，支持alipay/wechat/unionpay';
COMMENT ON COLUMN tenant_payment_config.api_key_encrypted IS 'API密钥，AES-256-GCM加密存储';
COMMENT ON COLUMN tenant_payment_config.review_status IS 'pending/approved/rejected，配置变更需审核';

-- R151: defense-in-depth RLS in addition to application-layer tenant_id filtering.
ALTER TABLE tenant_payment_config ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tenant_payment_config
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE tenant_payment_config FORCE ROW LEVEL SECURITY;
