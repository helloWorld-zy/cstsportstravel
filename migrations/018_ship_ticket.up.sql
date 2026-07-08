-- Migration: 018_ship_ticket
-- Description: Create ship_ticket table for passenger boarding tickets
-- Feature: 003-cruise-analytics-tenant (Phase 4 - T067)

CREATE TABLE IF NOT EXISTS ship_ticket (
    id              BIGSERIAL PRIMARY KEY,
    tenant_id       BIGINT NOT NULL,
    order_id        BIGINT NOT NULL,
    cabin_room_id   BIGINT,
    file_url        VARCHAR(500) NOT NULL,
    file_size_bytes BIGINT NOT NULL,
    version         INTEGER NOT NULL DEFAULT 1,
    is_current      BOOLEAN NOT NULL DEFAULT TRUE,
    download_time   TIMESTAMPTZ,
    uploaded_by     BIGINT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Composite index for efficient current-version lookups per order
CREATE INDEX idx_ship_ticket_tenant_order ON ship_ticket(tenant_id, order_id, is_current);

-- Enable RLS
ALTER TABLE ship_ticket ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON ship_ticket
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE ship_ticket FORCE ROW LEVEL SECURITY;
