-- Migration: Create recommendation table for recommendation slot management.
-- Supports four types: product, category, activity, smart.

CREATE TABLE IF NOT EXISTS recommendation (
    id          BIGSERIAL    PRIMARY KEY,
    tenant_id   BIGINT       NOT NULL,
    type        VARCHAR(20)  NOT NULL,
    name        VARCHAR(200) NOT NULL,
    target_ids  JSONB        NOT NULL DEFAULT '[]',
    max_items   INTEGER      NOT NULL DEFAULT 6,
    sort_order  INTEGER      NOT NULL DEFAULT 0,
    status      VARCHAR(20)  NOT NULL DEFAULT 'active',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Index for listing recommendations by tenant and type
CREATE INDEX idx_recommendation_tenant ON recommendation (tenant_id, type, sort_order);

-- RLS policy
ALTER TABLE recommendation ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON recommendation
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE recommendation FORCE ROW LEVEL SECURITY;
