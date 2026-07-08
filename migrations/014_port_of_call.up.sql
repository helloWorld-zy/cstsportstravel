-- Migration: Create port_of_call table
-- Phase 2: 航次管理 (T028)

CREATE TABLE IF NOT EXISTS port_of_call (
    id              BIGSERIAL PRIMARY KEY,
    tenant_id       BIGINT NOT NULL,
    sailing_id      BIGINT NOT NULL,
    port_order      INTEGER NOT NULL,
    port_name       VARCHAR(100) NOT NULL,
    port_code       VARCHAR(10),
    country         VARCHAR(50) NOT NULL,
    arrival_time    TIMESTAMPTZ NOT NULL,
    departure_time  TIMESTAMPTZ NOT NULL,
    stay_hours      DECIMAL(4,1),
    stop_type       VARCHAR(20) NOT NULL,
    timezone        VARCHAR(50),

    CONSTRAINT fk_port_of_call_sailing FOREIGN KEY (sailing_id) REFERENCES sailing(id) ON DELETE CASCADE,
    CONSTRAINT chk_stop_type CHECK (stop_type IN ('sea_day', 'port_day', 'half_day')),
    CONSTRAINT chk_port_times CHECK (departure_time >= arrival_time)
);

CREATE INDEX IF NOT EXISTS idx_port_of_call_sailing ON port_of_call(tenant_id, sailing_id, port_order);

COMMENT ON TABLE port_of_call IS '停靠港口表，记录航次的每日行程';
COMMENT ON COLUMN port_of_call.port_order IS '停靠顺序(Day 1, Day 2...)';
COMMENT ON COLUMN port_of_call.arrival_time IS '到港时间（当地时间+时区）';
COMMENT ON COLUMN port_of_call.departure_time IS '离港时间（当地时间+时区）';
COMMENT ON COLUMN port_of_call.stop_type IS '停靠类型: sea_day/port_day/half_day';
COMMENT ON COLUMN port_of_call.timezone IS '港口时区，如 Asia/Shanghai';
