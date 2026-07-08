-- Migration 053 (down): Revert settlement_statement amounts to DECIMAL(15,2) yuan and remove approved status.
BEGIN;

ALTER TABLE settlement_statement
    ALTER COLUMN order_total_amount TYPE DECIMAL(15,2) USING (order_total_amount / 100.0)::numeric(15,2),
    ALTER COLUMN refund_amount TYPE DECIMAL(15,2) USING (refund_amount / 100.0)::numeric(15,2),
    ALTER COLUMN platform_commission TYPE DECIMAL(15,2) USING (platform_commission / 100.0)::numeric(15,2),
    ALTER COLUMN refund_commission_deduct TYPE DECIMAL(15,2) USING (refund_commission_deduct / 100.0)::numeric(15,2),
    ALTER COLUMN payable_amount TYPE DECIMAL(15,2) USING (payable_amount / 100.0)::numeric(15,2);

ALTER TABLE settlement_statement DROP CONSTRAINT IF EXISTS settlement_statement_status_check;
ALTER TABLE settlement_statement ADD CONSTRAINT settlement_statement_status_check
    CHECK (status IN ('pending', 'confirmed', 'disputed', 'paid'));

COMMIT;
