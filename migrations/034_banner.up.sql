-- Migration: Create banner table for marketing banner management
-- Supports multi-position (home_top/category/channel) with display time range and sort order.

CREATE TABLE IF NOT EXISTS banner (
    id          BIGSERIAL    PRIMARY KEY,
    tenant_id   BIGINT       NOT NULL,
    position    VARCHAR(20)  NOT NULL,
    title       VARCHAR(200),
    image_url   VARCHAR(500) NOT NULL,
    link_url    VARCHAR(500),
    start_time  TIMESTAMPTZ,
    end_time    TIMESTAMPTZ,
    sort_order  INTEGER      NOT NULL DEFAULT 0,
    status      VARCHAR(20)  NOT NULL DEFAULT 'active',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Index for listing banners by tenant and position, ordered by sort_order
CREATE INDEX idx_banner_tenant_position ON banner (tenant_id, position, sort_order);

-- Index for C-side query: active banners by position filtered by time range
-- Renamed from idx_banner_active to avoid collision with homepage_banner.idx_banner_active (N005).
CREATE INDEX idx_banner_active_window ON banner (tenant_id, position, status, start_time, end_time);

-- RLS policy
ALTER TABLE banner ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON banner
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE banner FORCE ROW LEVEL SECURITY;
