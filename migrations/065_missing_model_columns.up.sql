-- Migration 065: Add columns that exist in GORM models but were missing from migrations.
-- These were discovered by the GORM-vs-migration consistency check script.

BEGIN;

-- Visa order fields added in the model but never migrated.
ALTER TABLE visa_order ADD COLUMN IF NOT EXISTS occupation_type VARCHAR(20);
ALTER TABLE visa_order ADD COLUMN IF NOT EXISTS visa_photo_url VARCHAR(500);

-- Visa material required-flag field added in the model but never migrated.
ALTER TABLE visa_material ADD COLUMN IF NOT EXISTS is_required BOOLEAN NOT NULL DEFAULT true;

-- Promotion activity used-stock counter added in the model but never migrated.
ALTER TABLE promotion_activity ADD COLUMN IF NOT EXISTS used_stock INT NOT NULL DEFAULT 0;

COMMIT;
