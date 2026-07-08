-- Down migration for 026_passport_info.up.sql

BEGIN;

DROP TABLE IF EXISTS passport_info CASCADE;

COMMIT;
