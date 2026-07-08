-- Migration 053: Supplier balance and withdrawal tables
-- Adds supplier_balance and supplier_withdrawal tables for supplier workspace finance.

BEGIN;

-- ═══════════════════════════════════════════════════════════════════════════
-- Supplier Balance Table
-- ═══════════════════════════════════════════════════════════════════════════

CREATE TABLE IF NOT EXISTS supplier_balance (
    id                  BIGSERIAL PRIMARY KEY,
    tenant_id           BIGINT NOT NULL,
    supplier_id         BIGINT NOT NULL REFERENCES supplier(id),
    available_amount    BIGINT NOT NULL DEFAULT 0,  -- cents
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, supplier_id)
);

CREATE INDEX IF NOT EXISTS idx_balance_supplier ON supplier_balance (tenant_id, supplier_id);

-- ═══════════════════════════════════════════════════════════════════════════
-- Supplier Withdrawal Table
-- ═══════════════════════════════════════════════════════════════════════════

CREATE TABLE IF NOT EXISTS supplier_withdrawal (
    id                  BIGSERIAL PRIMARY KEY,
    tenant_id           BIGINT NOT NULL,
    supplier_id         BIGINT NOT NULL REFERENCES supplier(id),
    withdrawal_no       VARCHAR(32) NOT NULL UNIQUE,
    amount              BIGINT NOT NULL,  -- cents
    bank_account_id     BIGINT NOT NULL,
    status              VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected', 'paid')),
    applied_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    approved_at         TIMESTAMPTZ,
    paid_at             TIMESTAMPTZ,
    reject_reason       VARCHAR(500),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_withdrawal_supplier ON supplier_withdrawal (tenant_id, supplier_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_withdrawal_status ON supplier_withdrawal (tenant_id, status);

-- ═══════════════════════════════════════════════════════════════════════════
-- RLS Policies
-- ═══════════════════════════════════════════════════════════════════════════

ALTER TABLE supplier_balance ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON supplier_balance
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE supplier_balance FORCE ROW LEVEL SECURITY;

ALTER TABLE supplier_withdrawal ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON supplier_withdrawal
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE supplier_withdrawal FORCE ROW LEVEL SECURITY;

COMMIT;
