BEGIN;

ALTER TABLE settlement_statement DROP COLUMN IF EXISTS review_deadline;
ALTER TABLE supplier_withdrawal DROP COLUMN IF EXISTS review_deadline;
ALTER TABLE supplier DROP COLUMN IF EXISTS audit_deadline;
ALTER TABLE supplier DROP COLUMN IF EXISTS contract_deadline;
ALTER TABLE withdrawal_record DROP COLUMN IF EXISTS review_deadline;
ALTER TABLE distributor DROP COLUMN IF EXISTS audit_deadline;
ALTER TABLE distributor DROP COLUMN IF EXISTS agreement_deadline;

COMMIT;
