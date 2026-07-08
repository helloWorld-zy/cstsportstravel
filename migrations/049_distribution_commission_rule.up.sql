-- Migration 049: Distribution commission rule configuration table (R046)
-- Backs the three-tier commission rate priority engine (product > category >
-- global) for the two-level distribution system. Previously
-- AdminRuleHandler.ListCommissionRules/CreateCommissionRule were TODO stubs
-- that never persisted anything, so CommissionService.CalculateCommission had
-- no way to resolve a real rate and callers had to pass raw literals.

BEGIN;

CREATE TABLE IF NOT EXISTS distribution_commission_rule (
    id              BIGSERIAL PRIMARY KEY,
    tenant_id       BIGINT NOT NULL,
    scope_type      VARCHAR(20) NOT NULL CHECK (scope_type IN ('global', 'category', 'product')),
    scope_id        BIGINT,
    level1_rate     DECIMAL(5,2) NOT NULL CHECK (level1_rate >= 0.1 AND level1_rate <= 50),
    level2_rate     DECIMAL(5,2) NOT NULL CHECK (level2_rate >= 0.1 AND level2_rate <= 30),
    effective_from  TIMESTAMPTZ NOT NULL,
    effective_to    TIMESTAMPTZ,
    status          VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    created_by      BIGINT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_distribution_commission_rate_order CHECK (level2_rate <= level1_rate)
);

CREATE INDEX IF NOT EXISTS idx_distribution_commission_rule_scope
    ON distribution_commission_rule (tenant_id, scope_type, scope_id, effective_from DESC);

COMMENT ON TABLE distribution_commission_rule IS '分销佣金比例三级配置表（global/category/product）';

ALTER TABLE distribution_commission_rule ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON distribution_commission_rule
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE distribution_commission_rule FORCE ROW LEVEL SECURITY;

COMMIT;
