-- Migration: Create sailing table
-- Phase 2: 航次管理 (T027)

CREATE TABLE IF NOT EXISTS sailing (
    id              BIGSERIAL PRIMARY KEY,
    tenant_id       BIGINT NOT NULL,
    cruise_ship_id  BIGINT NOT NULL,
    sailing_number  VARCHAR(20) NOT NULL,
    route_name      VARCHAR(200) NOT NULL,
    departure_date  DATE NOT NULL,
    return_date     DATE NOT NULL,
    duration_days   INTEGER NOT NULL,
    departure_port  VARCHAR(100) NOT NULL,
    arrival_port    VARCHAR(100) NOT NULL,
    route_map_url   VARCHAR(500),
    min_price_cents BIGINT NOT NULL DEFAULT 0,
    status          VARCHAR(20) NOT NULL DEFAULT 'planned',
    sales_status    VARCHAR(20) NOT NULL DEFAULT 'open',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT uk_sailing_number UNIQUE (tenant_id, sailing_number),
    CONSTRAINT fk_sailing_ship FOREIGN KEY (cruise_ship_id) REFERENCES cruise_ship(id) ON DELETE RESTRICT,
    CONSTRAINT chk_sailing_dates CHECK (return_date >= departure_date),
    CONSTRAINT chk_sailing_status CHECK (status IN ('planned', 'on_sale', 'boarding', 'completed', 'cancelled')),
    CONSTRAINT chk_sales_status CHECK (sales_status IN ('open', 'closed', 'waitlist'))
);

CREATE INDEX IF NOT EXISTS idx_sailing_ship_date ON sailing(tenant_id, cruise_ship_id, departure_date);
CREATE INDEX IF NOT EXISTS idx_sailing_status ON sailing(tenant_id, status);

COMMENT ON TABLE sailing IS '航次表，记录每个可售航次的完整信息';
COMMENT ON COLUMN sailing.sailing_number IS '航次号，唯一编号如DA20260301';
COMMENT ON COLUMN sailing.duration_days IS '航次天数（晚数）';
COMMENT ON COLUMN sailing.min_price_cents IS '最低起价（分），双人入住基准';
COMMENT ON COLUMN sailing.status IS '航次状态: planned/on_sale/boarding/completed/cancelled';
COMMENT ON COLUMN sailing.sales_status IS '销售状态: open/closed/waitlist';
