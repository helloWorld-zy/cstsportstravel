-- 050: Refund constraints for concurrency-safe partial refunds.
BEGIN;

-- Track the order status that existed before a refund request so rejection
-- can restore the real previous state instead of hard-coding paid_full.
ALTER TABLE refund_record ADD COLUMN IF NOT EXISTS previous_order_status VARCHAR(30);

-- Enforce only one pending refund per order to eliminate a TOCTOU window
-- where two simultaneous requests could both pass the cumulative-amount check.
CREATE UNIQUE INDEX IF NOT EXISTS idx_refund_pending_order
    ON refund_record(order_id)
    WHERE status = 'pending';

COMMIT;
