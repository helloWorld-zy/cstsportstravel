-- Migration: Create analytics_daily_sales table for daily sales aggregation
-- Phase 6: Data Analytics & Reporting (T092)
-- Strategy: Normal table + scheduled batch processing (Asynq daily at midnight)
-- Real-time indicators (5min delay) use Redis Hash independently

CREATE TABLE IF NOT EXISTS analytics_daily_sales (
    id              BIGSERIAL PRIMARY KEY,
    tenant_id       BIGINT NOT NULL,
    stat_date       DATE NOT NULL,
    product_type    VARCHAR(20),
    destination_id  BIGINT,
    supplier_id     BIGINT,
    order_count     INTEGER NOT NULL DEFAULT 0,
    gmv_cents       BIGINT NOT NULL DEFAULT 0,
    paid_gmv_cents  BIGINT NOT NULL DEFAULT 0,
    refund_amount_cents BIGINT NOT NULL DEFAULT 0,
    refund_rate     DECIMAL(5,4),
    avg_order_cents BIGINT NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index for tenant + date + product_type queries (most common dashboard query)
CREATE INDEX IF NOT EXISTS idx_daily_sales_tenant_date
    ON analytics_daily_sales (tenant_id, stat_date, product_type);

-- Index for destination-based queries
CREATE INDEX IF NOT EXISTS idx_daily_sales_dest
    ON analytics_daily_sales (tenant_id, destination_id)
    WHERE destination_id IS NOT NULL;

-- Index for supplier-based queries
CREATE INDEX IF NOT EXISTS idx_daily_sales_supplier
    ON analytics_daily_sales (tenant_id, supplier_id)
    WHERE supplier_id IS NOT NULL;

-- Unique constraint to prevent duplicate aggregation for same date+type+dest+supplier
CREATE UNIQUE INDEX IF NOT EXISTS uk_daily_sales_unique
    ON analytics_daily_sales (tenant_id, stat_date, product_type, COALESCE(destination_id, 0), COALESCE(supplier_id, 0));

-- RLS policy
ALTER TABLE analytics_daily_sales ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON analytics_daily_sales
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE analytics_daily_sales FORCE ROW LEVEL SECURITY;
