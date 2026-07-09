-- Migration 058: SLA deadline fields for supplier and distribution workflows
-- Adds review/audit/agreement/contract deadline columns to support R097 SLA alerts.

BEGIN;

-- Supplier settlement review deadline (Step 2: supplier confirmation).
ALTER TABLE settlement_statement ADD COLUMN IF NOT EXISTS review_deadline TIMESTAMPTZ;

-- Supplier withdrawal admin review deadline.
ALTER TABLE supplier_withdrawal ADD COLUMN IF NOT EXISTS review_deadline TIMESTAMPTZ;

-- Supplier application audit deadline (first/second review) and contract signing deadline.
ALTER TABLE supplier ADD COLUMN IF NOT EXISTS audit_deadline TIMESTAMPTZ;
ALTER TABLE supplier ADD COLUMN IF NOT EXISTS contract_deadline TIMESTAMPTZ;

-- Distribution withdrawal admin review deadline.
ALTER TABLE withdrawal_record ADD COLUMN IF NOT EXISTS review_deadline TIMESTAMPTZ;

-- Distributor application audit deadline and agreement signing deadline.
ALTER TABLE distributor ADD COLUMN IF NOT EXISTS audit_deadline TIMESTAMPTZ;
ALTER TABLE distributor ADD COLUMN IF NOT EXISTS agreement_deadline TIMESTAMPTZ;

COMMIT;
