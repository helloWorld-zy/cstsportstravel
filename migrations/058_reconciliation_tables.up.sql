-- Migration 056: Create reconciliation result tables
-- Stores daily reconciliation summaries and per-order differences.

BEGIN;

CREATE TABLE IF NOT EXISTS reconciliation_record (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    recon_date DATE NOT NULL,
    channel VARCHAR(20) NOT NULL,
    total_orders INTEGER NOT NULL DEFAULT 0,
    matched_count INTEGER NOT NULL DEFAULT 0,
    mismatched_count INTEGER NOT NULL DEFAULT 0,
    channel_only_count INTEGER NOT NULL DEFAULT 0,
    local_only_count INTEGER NOT NULL DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS reconciliation_difference (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    record_id BIGINT NOT NULL REFERENCES reconciliation_record(id) ON DELETE CASCADE,
    order_no VARCHAR(30) NOT NULL,
    channel VARCHAR(20) NOT NULL,
    diff_type VARCHAR(30) NOT NULL,
    local_amount BIGINT NOT NULL DEFAULT 0,
    channel_amount BIGINT NOT NULL DEFAULT 0,
    local_status VARCHAR(20) NOT NULL DEFAULT '',
    channel_status VARCHAR(20) NOT NULL DEFAULT '',
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    resolution TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_reconciliation_record_tenant_date ON reconciliation_record (tenant_id, recon_date, channel);
CREATE INDEX IF NOT EXISTS idx_reconciliation_difference_record_id ON reconciliation_difference (record_id);
CREATE INDEX IF NOT EXISTS idx_reconciliation_difference_order_no ON reconciliation_difference (order_no);

COMMIT;
