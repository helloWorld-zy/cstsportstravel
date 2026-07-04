-- Migration: Create cruise_line table
-- Phase 1: 邮轮基础数据管理 (T001)

CREATE TABLE IF NOT EXISTS cruise_line (
    id              BIGSERIAL PRIMARY KEY,
    tenant_id       BIGINT NOT NULL,
    name_cn         VARCHAR(100) NOT NULL,
    name_en         VARCHAR(100) NOT NULL,
    brand_color     VARCHAR(7),
    logo_url        VARCHAR(500),
    parent_id       BIGINT,
    imo_number      VARCHAR(20),
    customer_service_phone VARCHAR(20),
    customer_service_email VARCHAR(100),
    status          VARCHAR(20) NOT NULL DEFAULT 'enabled',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT uk_cruise_line_tenant_name UNIQUE (tenant_id, name_cn),
    CONSTRAINT fk_cruise_line_parent FOREIGN KEY (parent_id) REFERENCES cruise_line(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_cruise_line_parent ON cruise_line(parent_id);
CREATE INDEX IF NOT EXISTS idx_cruise_line_status ON cruise_line(tenant_id, status);

COMMENT ON TABLE cruise_line IS '邮轮公司表，支持集团-品牌-子品牌层级结构';
COMMENT ON COLUMN cruise_line.parent_id IS '母公司ID，自关联实现集团-品牌-子品牌层级';
COMMENT ON COLUMN cruise_line.brand_color IS '品牌色HEX值，如 #0055A4';
COMMENT ON COLUMN cruise_line.status IS '状态: enabled/disabled';
