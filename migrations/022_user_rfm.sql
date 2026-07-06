-- Migration: Create user_rfm table for RFM user segmentation
-- Phase 6: Data Analytics & Reporting (T093)
-- Strategy: Normal table + daily batch calculation (Asynq task at midnight)
-- RFM = Recency (last order days ago) / Frequency (90-day order count) / Monetary (90-day spend)

CREATE TABLE IF NOT EXISTS user_rfm (
    id                  BIGSERIAL PRIMARY KEY,
    tenant_id           BIGINT NOT NULL,
    user_id             BIGINT NOT NULL,
    recency_days        INTEGER NOT NULL,
    frequency_90d       INTEGER NOT NULL,
    monetary_cents_90d  BIGINT NOT NULL,
    r_score             SMALLINT NOT NULL,
    f_score             SMALLINT NOT NULL,
    m_score             SMALLINT NOT NULL,
    segment             VARCHAR(20) NOT NULL,
    calculated_at       TIMESTAMPTZ NOT NULL
);

-- Unique constraint: one RFM record per user per tenant
CREATE UNIQUE INDEX IF NOT EXISTS uk_rfm_user
    ON user_rfm (tenant_id, user_id);

-- Index for segment-based queries
CREATE INDEX IF NOT EXISTS idx_rfm_segment
    ON user_rfm (tenant_id, segment);

-- Index for score-based queries (matrix visualization)
CREATE INDEX IF NOT EXISTS idx_rfm_scores
    ON user_rfm (tenant_id, r_score, f_score, m_score);

-- RLS policy
ALTER TABLE user_rfm ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON user_rfm
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE user_rfm FORCE ROW LEVEL SECURITY;
