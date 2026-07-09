-- Migration 057: Cruise/Visa HIGH fixes
-- Adds visa materials_required state and main_order check_in_completed_at marker.

BEGIN;

-- Visa order materials_required state and timestamp
ALTER TABLE visa_order
    ADD COLUMN IF NOT EXISTS materials_required_at TIMESTAMPTZ;

-- Update CHECK constraint to include materials_required
ALTER TABLE visa_order
    DROP CONSTRAINT IF EXISTS visa_order_status_check;

ALTER TABLE visa_order
    ADD CONSTRAINT visa_order_status_check
        CHECK (status IN ('pending_submit', 'reviewing', 'materials_required', 'submitted', 'approved', 'rejected'));

-- Main order check-in completion marker for reminder skip logic
ALTER TABLE main_order
    ADD COLUMN IF NOT EXISTS check_in_completed_at TIMESTAMP;

COMMIT;
