-- Migration: Create cabin_price and cabin_price_age_range tables
-- Phase 2: 航次管理 (T029)

-- cabin_price: per-guest pricing for cabin categories on sailings
-- Stores 4 rows per (sailing, cabin_category) for guest_ordinal 1/2/3/4
-- All prices are manually set by operations staff
CREATE TABLE IF NOT EXISTS cabin_price (
    id                BIGSERIAL PRIMARY KEY,
    tenant_id         BIGINT NOT NULL,
    sailing_id        BIGINT NOT NULL,
    cabin_category_id BIGINT NOT NULL,
    guest_ordinal     SMALLINT NOT NULL,
    price_cents       BIGINT NOT NULL,
    tax_cents         BIGINT NOT NULL DEFAULT 0,
    service_fee_cents BIGINT NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT uk_cabin_price_sailing_cat_guest UNIQUE (tenant_id, sailing_id, cabin_category_id, guest_ordinal),
    CONSTRAINT fk_cabin_price_sailing FOREIGN KEY (sailing_id) REFERENCES sailing(id) ON DELETE CASCADE,
    CONSTRAINT fk_cabin_price_category FOREIGN KEY (cabin_category_id) REFERENCES cabin_category(id) ON DELETE RESTRICT,
    CONSTRAINT chk_guest_ordinal CHECK (guest_ordinal IN (1, 2, 3, 4))
);

CREATE INDEX IF NOT EXISTS idx_cabin_price_sailing ON cabin_price(tenant_id, sailing_id);

COMMENT ON TABLE cabin_price IS '舱房价格表（按人计价），每个航次×舱房类型×客人序位一条记录';
COMMENT ON COLUMN cabin_price.guest_ordinal IS '客人序位: 1=第1人, 2=第2人, 3=第3人, 4=第4人';
COMMENT ON COLUMN cabin_price.price_cents IS '人均价格（分），运营人员手动设置';
COMMENT ON COLUMN cabin_price.tax_cents IS '税费（分），运营人员手动设置';
COMMENT ON COLUMN cabin_price.service_fee_cents IS '服务费（分），运营人员手动设置';

-- cabin_price_age_range: optional age-based pricing overrides
-- Only used during cruise line promotions for guest ordinal 2/3/4
CREATE TABLE IF NOT EXISTS cabin_price_age_range (
    id                BIGSERIAL PRIMARY KEY,
    tenant_id         BIGINT NOT NULL,
    cabin_price_id    BIGINT NOT NULL,
    age_min           SMALLINT NOT NULL,
    age_max           SMALLINT NOT NULL,
    price_cents       BIGINT NOT NULL,
    tax_cents         BIGINT NOT NULL DEFAULT 0,
    service_fee_cents BIGINT NOT NULL DEFAULT 0,
    label             VARCHAR(50),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT fk_cabin_price_age_range_price FOREIGN KEY (cabin_price_id) REFERENCES cabin_price(id) ON DELETE CASCADE,
    CONSTRAINT chk_age_range CHECK (age_max >= age_min AND age_min >= 0)
);

CREATE INDEX IF NOT EXISTS idx_cabin_price_age_range ON cabin_price_age_range(tenant_id, cabin_price_id, age_min, age_max);

COMMENT ON TABLE cabin_price_age_range IS '舱房按年龄段差异化定价表（可选），仅在船方做促销活动时启用';
COMMENT ON COLUMN cabin_price_age_range.age_min IS '年龄下限（含）';
COMMENT ON COLUMN cabin_price_age_range.age_max IS '年龄上限（含）';
COMMENT ON COLUMN cabin_price_age_range.label IS '档位标签，如"成人""儿童""婴儿"';
