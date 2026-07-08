BEGIN;

ALTER TABLE category ADD COLUMN IF NOT EXISTS code VARCHAR(10) NOT NULL DEFAULT '';
CREATE UNIQUE INDEX IF NOT EXISTS uk_category_code ON category (code) WHERE code <> '';

COMMENT ON COLUMN category.code IS '业务品类编码，用于产品编号';

COMMIT;
