-- Migration: Create cruise_ship table
-- Phase 1: 邮轮基础数据管理 (T002) + Profile display fields (T026a)

CREATE TABLE IF NOT EXISTS cruise_ship (
    id              BIGSERIAL PRIMARY KEY,
    tenant_id       BIGINT NOT NULL,
    cruise_line_id  BIGINT NOT NULL,
    name_cn         VARCHAR(100) NOT NULL,
    name_en         VARCHAR(100) NOT NULL,
    gross_tonnage   INTEGER NOT NULL,
    passenger_capacity INTEGER NOT NULL,
    crew_count      INTEGER NOT NULL,
    cabin_count     INTEGER NOT NULL,
    maiden_year     INTEGER NOT NULL,
    deck_count      INTEGER NOT NULL,
    length_meters   DECIMAL(6,1),
    speed_knots     DECIMAL(4,1),
    port_of_registry VARCHAR(50),
    status          VARCHAR(20) NOT NULL DEFAULT 'active',
    need_online_checkin BOOLEAN NOT NULL DEFAULT false,
    need_manual_ticket  BOOLEAN NOT NULL DEFAULT false,

    -- Profile display fields (T026a)
    hero_media          JSONB,
    company_background  TEXT,
    highlights          JSONB,
    promo_headline      VARCHAR(100),
    promo_subheadline   VARCHAR(200),
    deck_plan_url       VARCHAR(500),

    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT fk_cruise_ship_line FOREIGN KEY (cruise_line_id) REFERENCES cruise_line(id) ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_cruise_ship_tenant_line ON cruise_ship(tenant_id, cruise_line_id);
CREATE INDEX IF NOT EXISTS idx_cruise_ship_status ON cruise_ship(tenant_id, status);

COMMENT ON TABLE cruise_ship IS '邮轮船只表';
COMMENT ON COLUMN cruise_ship.status IS '状态: active/dry_dock/decommissioned/building';
COMMENT ON COLUMN cruise_ship.need_online_checkin IS '是否需要在线值船';
COMMENT ON COLUMN cruise_ship.need_manual_ticket IS '是否需要手动上传船票';
COMMENT ON COLUMN cruise_ship.hero_media IS '首页媒体资源：图片URL数组+视频URL';
COMMENT ON COLUMN cruise_ship.company_background IS '邮轮公司/品牌故事背景（富文本HTML）';
COMMENT ON COLUMN cruise_ship.highlights IS '船舶亮点卡片数组';
COMMENT ON COLUMN cruise_ship.promo_headline IS '宣传主标题';
COMMENT ON COLUMN cruise_ship.promo_subheadline IS '宣传副标题';
COMMENT ON COLUMN cruise_ship.deck_plan_url IS '甲板平面图URL';
