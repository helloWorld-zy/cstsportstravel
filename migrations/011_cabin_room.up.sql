-- Migration: Create cabin_room table
-- Phase 1: 邮轮基础数据管理 (T004)

CREATE TABLE IF NOT EXISTS cabin_room (
    id              BIGSERIAL PRIMARY KEY,
    tenant_id       BIGINT NOT NULL,
    cruise_ship_id  BIGINT NOT NULL,
    cabin_category_id BIGINT NOT NULL,
    room_number     VARCHAR(20) NOT NULL,
    deck_level      INTEGER NOT NULL,
    position_fore_aft VARCHAR(10),
    position_port_starboard VARCHAR(10),
    special_attributes JSONB,
    order_id        BIGINT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT uk_cabin_room_number UNIQUE (tenant_id, cruise_ship_id, room_number),
    CONSTRAINT fk_cabin_room_ship FOREIGN KEY (cruise_ship_id) REFERENCES cruise_ship(id) ON DELETE CASCADE,
    CONSTRAINT fk_cabin_room_category FOREIGN KEY (cabin_category_id) REFERENCES cabin_category(id) ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_cabin_room_ship ON cabin_room(tenant_id, cruise_ship_id);
CREATE INDEX IF NOT EXISTS idx_cabin_room_category ON cabin_room(tenant_id, cabin_category_id);

COMMENT ON TABLE cabin_room IS '舱房房号表';
COMMENT ON COLUMN cabin_room.room_number IS '房号，如 8101, 1201A';
COMMENT ON COLUMN cabin_room.deck_level IS '甲板层';
COMMENT ON COLUMN cabin_room.position_fore_aft IS '前部/中部/后部: fore/mid/aft';
COMMENT ON COLUMN cabin_room.position_port_starboard IS '左舷/右舷: port/starboard';
COMMENT ON COLUMN cabin_room.order_id IS '分配的订单ID，NULL表示未分配';
