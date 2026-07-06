-- Migration: Create campaign_page table for marketing campaign pages.
-- Components are stored as a JSONB array of {type, props, order}.
-- Supports scheduled publish/offline via Asynq delayed tasks.

CREATE TABLE IF NOT EXISTS campaign_page (
    id           BIGSERIAL    PRIMARY KEY,
    tenant_id    BIGINT       NOT NULL,
    name         VARCHAR(200) NOT NULL,
    slug         VARCHAR(100) UNIQUE,
    components   JSONB        NOT NULL DEFAULT '[]',
    h5_url       VARCHAR(500),
    qr_code_url  VARCHAR(500),
    status       VARCHAR(20)  NOT NULL DEFAULT 'draft',
    publish_at   TIMESTAMPTZ,
    offline_at   TIMESTAMPTZ,
    published_at TIMESTAMPTZ,
    created_by   BIGINT       NOT NULL,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Index for listing campaign pages by tenant and status
CREATE INDEX idx_campaign_page_tenant_status ON campaign_page (tenant_id, status);

-- Index for C-side lookup by slug
CREATE INDEX idx_campaign_page_slug ON campaign_page (slug) WHERE slug IS NOT NULL;

-- Index for scheduled publish task lookup
CREATE INDEX idx_campaign_page_publish_at ON campaign_page (status, publish_at)
    WHERE status = 'draft' AND publish_at IS NOT NULL;

-- Index for scheduled offline task lookup
CREATE INDEX idx_campaign_page_offline_at ON campaign_page (status, offline_at)
    WHERE status = 'published' AND offline_at IS NOT NULL;

-- RLS policy
ALTER TABLE campaign_page ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON campaign_page
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE campaign_page FORCE ROW LEVEL SECURITY;
