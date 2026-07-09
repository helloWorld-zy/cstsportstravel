-- Create a dedicated, non-superuser application role for the OTA platform.
--
-- This role is intentionally created with NOBYPASSRLS so that PostgreSQL Row Level
-- Security (RLS) policies enforce tenant isolation at the database layer
-- (Constitution Principle III, R001).
--
-- Run this script once as a superuser (e.g. postgres) against the target database:
--   psql -U postgres -d travel_booking -v ON_ERROR_STOP=1 -f deploy/scripts/create_app_role.sql
--
-- Then update configs/config.yaml:
--   database.user: travel_booking_app
--   database.password: <the password you set below>

-- Role configuration
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'travel_booking_app') THEN
        CREATE ROLE travel_booking_app WITH LOGIN PASSWORD 'ChangeMeInProduction!' NOBYPASSRLS;
    ELSE
        ALTER ROLE travel_booking_app WITH LOGIN PASSWORD 'ChangeMeInProduction!' NOBYPASSRLS;
    END IF;
END
$$;

-- Connect privilege on the current database (executed via dynamic SQL so this script
-- works regardless of the database name used by the caller).
DO $$
DECLARE
    db_name TEXT := current_database();
BEGIN
    EXECUTE format('GRANT CONNECT ON DATABASE %I TO travel_booking_app', db_name);
END
$$;

-- Schema usage
GRANT USAGE ON SCHEMA public TO travel_booking_app;

-- Table privileges (existing and future tables)
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO travel_booking_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO travel_booking_app;

-- Sequence privileges
GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO travel_booking_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE ON SEQUENCES TO travel_booking_app;

-- Function privileges
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA public TO travel_booking_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT EXECUTE ON FUNCTIONS TO travel_booking_app;

-- Verify the role does NOT have BYPASSRLS
SELECT rolname, rolbypassrls
FROM pg_roles
WHERE rolname = 'travel_booking_app';
