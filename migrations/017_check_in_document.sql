-- Migration: 017_check_in_document
-- Description: Create check_in_document table for cruise check-in process instruction documents
-- Feature: 003-cruise-analytics-tenant (Phase 4 - T066)

CREATE TABLE IF NOT EXISTS check_in_document (
    id              BIGSERIAL PRIMARY KEY,
    tenant_id       BIGINT NOT NULL,
    cruise_ship_id  BIGINT NOT NULL,
    file_url        VARCHAR(500) NOT NULL,
    file_size_bytes BIGINT NOT NULL,
    version         INTEGER NOT NULL DEFAULT 1,
    is_current      BOOLEAN NOT NULL DEFAULT TRUE,
    uploaded_by     BIGINT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Composite index for efficient current-version lookups per ship
CREATE INDEX idx_checkin_doc_tenant_ship ON check_in_document(tenant_id, cruise_ship_id, is_current);

-- Enable RLS
ALTER TABLE check_in_document ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON check_in_document
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE check_in_document FORCE ROW LEVEL SECURITY;
