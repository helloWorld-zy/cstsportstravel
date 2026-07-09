-- Migration 066: SECURITY DEFINER resolvers for public distribution lookups.
-- The application role (travel_booking_app) is RLS-restricted and cannot read
-- across tenants. Public endpoints that resolve a promotion link by short link
-- or a distributor by public code need a controlled, function-based bypass.
-- These functions are owned by the migration superuser, use SECURITY DEFINER,
-- and only expose lookups by the public identifier, preserving tenant isolation
-- for all other access patterns.

BEGIN;

CREATE OR REPLACE FUNCTION public.resolve_promotion_link(p_short_link TEXT)
RETURNS SETOF promotion_link
LANGUAGE sql
SECURITY DEFINER
SET row_security = off
AS $$
    SELECT * FROM promotion_link WHERE short_link = p_short_link;
$$;

CREATE OR REPLACE FUNCTION public.resolve_distributor_by_no(p_distributor_no TEXT)
RETURNS SETOF distributor
LANGUAGE sql
SECURITY DEFINER
SET row_security = off
AS $$
    SELECT * FROM distributor WHERE distributor_no = p_distributor_no;
$$;

-- Grant execute to the application role. The role can call the function but
-- cannot see the underlying rows outside of the function's narrow contract.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'travel_booking_app') THEN
        GRANT EXECUTE ON FUNCTION public.resolve_promotion_link(TEXT) TO travel_booking_app;
        GRANT EXECUTE ON FUNCTION public.resolve_distributor_by_no(TEXT) TO travel_booking_app;
    END IF;
END
$$;

COMMIT;
