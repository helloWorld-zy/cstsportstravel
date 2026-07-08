-- 020_cruise_refund_rule.sql
-- Creates the cruise_refund_rule table for tiered refund policies per sailing.
-- Each sailing has independent refund rules with tiered time windows.

CREATE TABLE IF NOT EXISTS cruise_refund_rule (
    id                      BIGSERIAL PRIMARY KEY,
    tenant_id               BIGINT NOT NULL,
    sailing_id              BIGINT NOT NULL,
    days_before_departure_min INTEGER NOT NULL,
    days_before_departure_max INTEGER NOT NULL,
    refund_percentage       DECIMAL(5,2) NOT NULL,
    description             VARCHAR(200),
    sort_order              INTEGER NOT NULL DEFAULT 0,
    status                  VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now(),

    -- Constraints
    CONSTRAINT chk_refund_rule_days CHECK (days_before_departure_min >= 0 AND days_before_departure_max > days_before_departure_min),
    CONSTRAINT chk_refund_rule_pct CHECK (refund_percentage >= 0 AND refund_percentage <= 100),
    CONSTRAINT chk_refund_rule_status CHECK (status IN ('active', 'inactive'))
);

-- Index for tenant + sailing queries (most common access pattern)
CREATE INDEX idx_refund_rule_tenant_sailing ON cruise_refund_rule (tenant_id, sailing_id);

-- Unique index: prevent overlapping time windows for the same sailing
CREATE UNIQUE INDEX uk_refund_rule_sailing_days ON cruise_refund_rule (tenant_id, sailing_id, days_before_departure_min, days_before_departure_max);

-- RLS policy
ALTER TABLE cruise_refund_rule ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON cruise_refund_rule
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE cruise_refund_rule FORCE ROW LEVEL SECURITY;

-- Comments
COMMENT ON TABLE cruise_refund_rule IS '邮轮退改规则表：按航次独立配置阶梯式时间窗口退改政策';
COMMENT ON COLUMN cruise_refund_rule.days_before_departure_min IS '距出发日期最小天数（含）';
COMMENT ON COLUMN cruise_refund_rule.days_before_departure_max IS '距出发日期最大天数（含），91+天用9999表示';
COMMENT ON COLUMN cruise_refund_rule.refund_percentage IS '退款比例（0-100），100表示全额退款';

-- cruise_refund_request: stores refund applications for cruise orders
CREATE TABLE IF NOT EXISTS cruise_refund_request (
    id                      BIGSERIAL PRIMARY KEY,
    tenant_id               BIGINT NOT NULL,
    order_id                BIGINT NOT NULL,
    sailing_id              BIGINT NOT NULL,
    rule_id                 BIGINT NOT NULL,
    original_amount_cents   BIGINT NOT NULL,
    refund_amount_cents     BIGINT NOT NULL,
    deducted_amount_cents   BIGINT NOT NULL,
    refund_percentage       DECIMAL(5,2) NOT NULL,
    reason                  VARCHAR(500),
    status                  VARCHAR(20) NOT NULL DEFAULT 'pending',
    reviewed_by             BIGINT,
    reviewed_at             TIMESTAMPTZ,
    review_comment          VARCHAR(500),
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_refund_req_status CHECK (status IN ('pending', 'approved', 'rejected', 'paid'))
);

CREATE INDEX idx_cruise_refund_req_tenant ON cruise_refund_request (tenant_id, sailing_id);
CREATE INDEX idx_cruise_refund_req_order ON cruise_refund_request (tenant_id, order_id);
CREATE INDEX idx_cruise_refund_req_status ON cruise_refund_request (tenant_id, status);

-- RLS policy for cruise_refund_request
ALTER TABLE cruise_refund_request ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON cruise_refund_request
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE cruise_refund_request FORCE ROW LEVEL SECURITY;

COMMENT ON TABLE cruise_refund_request IS '邮轮退改申请表：记录退改申请及审核状态';
COMMENT ON COLUMN cruise_refund_request.rule_id IS '匹配的退改规则ID';
COMMENT ON COLUMN cruise_refund_request.refund_amount_cents IS '退款金额（分）';
COMMENT ON COLUMN cruise_refund_request.deducted_amount_cents IS '扣除金额（分）';
