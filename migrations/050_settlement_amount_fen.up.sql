-- Migration 053: Convert settlement_statement amounts to integer cents (fen) and add approved status.
BEGIN;

ALTER TABLE settlement_statement
    ALTER COLUMN order_total_amount TYPE BIGINT USING (order_total_amount * 100)::bigint,
    ALTER COLUMN refund_amount TYPE BIGINT USING (refund_amount * 100)::bigint,
    ALTER COLUMN platform_commission TYPE BIGINT USING (platform_commission * 100)::bigint,
    ALTER COLUMN refund_commission_deduct TYPE BIGINT USING (refund_commission_deduct * 100)::bigint,
    ALTER COLUMN payable_amount TYPE BIGINT USING (payable_amount * 100)::bigint;

ALTER TABLE settlement_statement DROP CONSTRAINT IF EXISTS settlement_statement_status_check;
ALTER TABLE settlement_statement ADD CONSTRAINT settlement_statement_status_check
    CHECK (status IN ('pending', 'confirmed', 'disputed', 'approved', 'paid', 'archived'));

COMMIT;
