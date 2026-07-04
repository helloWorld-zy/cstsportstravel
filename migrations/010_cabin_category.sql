-- Migration: Create cabin_category table
-- Phase 1: 邮轮基础数据管理 (T003) + Sub-type fields (T026b)

CREATE TABLE IF NOT EXISTS cabin_category (
    id              BIGSERIAL PRIMARY KEY,
    tenant_id       BIGINT NOT NULL,
    cruise_ship_id  BIGINT NOT NULL,
    code            VARCHAR(3) NOT NULL,
    sub_type_code   VARCHAR(5),
    sub_type_name_cn VARCHAR(50),
    sub_type_name_en VARCHAR(50),
    name_cn         VARCHAR(50) NOT NULL,
    name_en         VARCHAR(50) NOT NULL,
    min_area_sqm    DECIMAL(5,1) NOT NULL,
    max_area_sqm    DECIMAL(5,1) NOT NULL,
    has_balcony     BOOLEAN NOT NULL DEFAULT false,
    balcony_area_sqm DECIMAL(5,1),
    has_obstruction BOOLEAN,
    obstruction_type VARCHAR(50),
    max_occupancy   INTEGER NOT NULL,
    bed_config      JSONB NOT NULL,
    facilities      JSONB NOT NULL,
    view_type       VARCHAR(20) NOT NULL,
    is_accessible   BOOLEAN,
    price_modifier  DECIMAL(4,3),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT uk_cabin_category_ship_code UNIQUE (tenant_id, cruise_ship_id, code, sub_type_code),
    CONSTRAINT fk_cabin_category_ship FOREIGN KEY (cruise_ship_id) REFERENCES cruise_ship(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_cabin_category_ship ON cabin_category(tenant_id, cruise_ship_id);

COMMENT ON TABLE cabin_category IS '舱房类型表，支持子类型（标准/高级等）';
COMMENT ON COLUMN cabin_category.code IS '主类型代码: INT(内舱房)/OCV(海景房)/BAL(阳台房)/SUI(套房)';
COMMENT ON COLUMN cabin_category.sub_type_code IS '子类型代码，如 IC/IP/EC/EP/BC/BP/MS/S/GS';
COMMENT ON COLUMN cabin_category.view_type IS '景观类型: none/window/balcony/panoramic';
COMMENT ON COLUMN cabin_category.price_modifier IS '景观质量价格修正系数，如0.85表示-15%';
COMMENT ON COLUMN cabin_category.bed_config IS '床型配置JSON: {"type":"king","count":1,"convertible":true}';
COMMENT ON COLUMN cabin_category.facilities IS '设施清单JSON数组';
