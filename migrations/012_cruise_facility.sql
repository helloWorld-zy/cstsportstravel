-- Migration: Create cruise_facility table
-- Phase 1: 邮轮基础数据管理 (T005)

CREATE TABLE IF NOT EXISTS cruise_facility (
    id              BIGSERIAL PRIMARY KEY,
    tenant_id       BIGINT NOT NULL,
    cruise_ship_id  BIGINT NOT NULL,
    category_code   VARCHAR(3) NOT NULL,
    name_cn         VARCHAR(100) NOT NULL,
    name_en         VARCHAR(100) NOT NULL,
    deck_location   VARCHAR(50),
    max_capacity    INTEGER,
    operating_hours JSONB,
    charge_type     VARCHAR(20) NOT NULL,
    reservation_required BOOLEAN,
    age_restriction VARCHAR(20),
    is_accessible   BOOLEAN,
    description_cn  TEXT,
    description_en  TEXT,
    images          JSONB,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT fk_cruise_facility_ship FOREIGN KEY (cruise_ship_id) REFERENCES cruise_ship(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_cruise_facility_ship ON cruise_facility(tenant_id, cruise_ship_id);
CREATE INDEX IF NOT EXISTS idx_cruise_facility_category ON cruise_facility(tenant_id, category_code);

COMMENT ON TABLE cruise_facility IS '邮轮设施表，覆盖11大类';
COMMENT ON COLUMN cruise_facility.category_code IS '设施分类: DIN(餐饮)/BAR(酒吧)/ENT(娱乐)/WEL(健身)/POL(泳池)/SHO(购物)/KID(儿童)/OUT(户外)/PUB(公共)/MED(医疗)/SVC(服务)';
COMMENT ON COLUMN cruise_facility.charge_type IS '收费类型: free/paid/included/members_only';
COMMENT ON COLUMN cruise_facility.age_restriction IS '年龄限制: all/adult_18+/children_only';
COMMENT ON COLUMN cruise_facility.operating_hours IS '开放时段JSON';
COMMENT ON COLUMN cruise_facility.images IS '图片URL数组JSON';
