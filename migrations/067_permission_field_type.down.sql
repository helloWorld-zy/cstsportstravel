-- 067 down: Revert permission_type documentation to the previous value set.

COMMENT ON COLUMN permission.permission_type IS 'menu/button/api/data';
