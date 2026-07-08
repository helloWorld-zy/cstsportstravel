-- Migration: 019_check_in_reminder
-- Description: Create check_in_reminder table for check-in reminder notification records
-- Feature: 003-cruise-analytics-tenant (Phase 4 - T068)

CREATE TABLE IF NOT EXISTS check_in_reminder (
    id            BIGSERIAL PRIMARY KEY,
    tenant_id     BIGINT NOT NULL,
    order_id      BIGINT NOT NULL,
    reminder_type VARCHAR(20) NOT NULL,
    scheduled_at  TIMESTAMPTZ NOT NULL,
    sent_at       TIMESTAMPTZ,
    status        VARCHAR(20) NOT NULL DEFAULT 'pending',
    skip_reason   VARCHAR(50),
    channels      JSONB NOT NULL DEFAULT '["sms","in_app"]',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index for order-level queries
CREATE INDEX idx_checkin_reminder_tenant_order ON check_in_reminder(tenant_id, order_id);

-- Index for scheduled reminder batch processing (Asynq delayed tasks)
CREATE INDEX idx_checkin_reminder_scheduled ON check_in_reminder(tenant_id, status, scheduled_at)
    WHERE status = 'pending';

-- Enable RLS
ALTER TABLE check_in_reminder ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON check_in_reminder
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE check_in_reminder FORCE ROW LEVEL SECURITY;
