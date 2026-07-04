-- Migration: Create cabin_inventory table
-- Phase 2: 航次管理 (T030)

-- cabin_inventory: inventory matrix for cabin categories on sailings
-- available_count is a generated column: total - sold - reserved - maintenance
CREATE TABLE IF NOT EXISTS cabin_inventory (
    id                BIGSERIAL PRIMARY KEY,
    tenant_id         BIGINT NOT NULL,
    sailing_id        BIGINT NOT NULL,
    cabin_category_id BIGINT NOT NULL,
    total_count       INTEGER NOT NULL,
    sold_count        INTEGER NOT NULL DEFAULT 0,
    reserved_count    INTEGER NOT NULL DEFAULT 0,
    maintenance_count INTEGER NOT NULL DEFAULT 0,
    available_count   INTEGER GENERATED ALWAYS AS (total_count - sold_count - reserved_count - maintenance_count) STORED,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT uk_cabin_inventory_sailing_cat UNIQUE (tenant_id, sailing_id, cabin_category_id),
    CONSTRAINT fk_cabin_inventory_sailing FOREIGN KEY (sailing_id) REFERENCES sailing(id) ON DELETE CASCADE,
    CONSTRAINT fk_cabin_inventory_category FOREIGN KEY (cabin_category_id) REFERENCES cabin_category(id) ON DELETE RESTRICT,
    CONSTRAINT chk_inventory_counts CHECK (
        total_count >= 0
        AND sold_count >= 0
        AND reserved_count >= 0
        AND maintenance_count >= 0
        AND sold_count + reserved_count + maintenance_count <= total_count
    )
);

CREATE INDEX IF NOT EXISTS idx_cabin_inventory_sailing ON cabin_inventory(tenant_id, sailing_id);

COMMENT ON TABLE cabin_inventory IS '舱房库存表（航次×舱房类型矩阵）';
COMMENT ON COLUMN cabin_inventory.total_count IS '总舱房数';
COMMENT ON COLUMN cabin_inventory.sold_count IS '已售舱房数';
COMMENT ON COLUMN cabin_inventory.reserved_count IS '预留舱房数（预扣）';
COMMENT ON COLUMN cabin_inventory.maintenance_count IS '维护舱房数';
COMMENT ON COLUMN cabin_inventory.available_count IS '可用数（自动生成列）= total - sold - reserved - maintenance';
