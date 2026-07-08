-- Migration 056 (down): Drop reconciliation result tables

BEGIN;

DROP TABLE IF EXISTS reconciliation_difference;
DROP TABLE IF EXISTS reconciliation_record;

COMMIT;
