-- 067: Add 'field' as a supported permission_type value for field-level RBAC (R007).
-- The permission.permission_type column is VARCHAR(20); this migration documents
-- the new valid value without modifying already-applied schema.

COMMENT ON COLUMN permission.permission_type IS 'menu/button/api/data/field';
