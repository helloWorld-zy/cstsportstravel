-- Migration 053: Rollback supplier balance and withdrawal tables

BEGIN;

ALTER TABLE supplier_withdrawal DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON supplier_withdrawal;
ALTER TABLE supplier_balance DISABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON supplier_balance;

DROP TABLE IF EXISTS supplier_withdrawal;
DROP TABLE IF EXISTS supplier_balance;

COMMIT;
