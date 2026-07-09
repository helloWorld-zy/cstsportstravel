BEGIN;

ALTER TABLE visa_order DROP COLUMN IF EXISTS occupation_type;
ALTER TABLE visa_order DROP COLUMN IF EXISTS visa_photo_url;
ALTER TABLE visa_material DROP COLUMN IF EXISTS is_required;
ALTER TABLE promotion_activity DROP COLUMN IF EXISTS used_stock;

COMMIT;
