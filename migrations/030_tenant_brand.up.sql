-- Migration 032: Create tenant_brand table for brand customization
-- Stores logo, colors, banner, recommendation, footer, miniprogram theme

CREATE TABLE IF NOT EXISTS tenant_brand (
    id                      BIGSERIAL PRIMARY KEY,
    tenant_id               BIGINT      NOT NULL,
    logo_url                VARCHAR(500),
    favicon_url             VARCHAR(500),
    primary_color           VARCHAR(7),
    secondary_color         VARCHAR(7),
    button_border_radius    INTEGER,
    font_family             VARCHAR(100),
    banner_config           JSONB,
    recommendation_config   JSONB,
    footer_config           JSONB,
    miniprogram_theme       JSONB,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Unique constraint: one brand config per tenant
CREATE UNIQUE INDEX IF NOT EXISTS uk_tenant_brand_tenant ON tenant_brand (tenant_id);

-- Comments
COMMENT ON TABLE tenant_brand IS '租户品牌配置表，支持全局样式/头部/首页/页脚/小程序主题定制';
COMMENT ON COLUMN tenant_brand.banner_config IS 'Banner配置JSON数组';
COMMENT ON COLUMN tenant_brand.recommendation_config IS '推荐位配置JSON';
COMMENT ON COLUMN tenant_brand.footer_config IS '页脚信息配置JSON';
COMMENT ON COLUMN tenant_brand.miniprogram_theme IS '小程序端主题配置JSON';

-- R151: defense-in-depth RLS in addition to application-layer tenant_id filtering.
ALTER TABLE tenant_brand ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON tenant_brand
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE tenant_brand FORCE ROW LEVEL SECURITY;
