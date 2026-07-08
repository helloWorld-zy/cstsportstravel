BEGIN;

DROP INDEX IF EXISTS idx_refund_pending_order;
ALTER TABLE refund_record DROP COLUMN IF EXISTS previous_order_status;

COMMIT;
