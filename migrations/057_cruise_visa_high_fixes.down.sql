-- Migration 057: Revert Cruise/Visa HIGH fixes

BEGIN;

ALTER TABLE main_order
    DROP COLUMN IF EXISTS check_in_completed_at;

ALTER TABLE visa_order
    DROP CONSTRAINT IF EXISTS visa_order_status_check;

ALTER TABLE visa_order
    ADD CONSTRAINT visa_order_status_check
        CHECK (status IN ('pending_submit', 'reviewing', 'submitted', 'approved', 'rejected'));

ALTER TABLE visa_order
    DROP COLUMN IF EXISTS materials_required_at;

COMMIT;
