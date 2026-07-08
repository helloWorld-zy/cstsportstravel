BEGIN;

CREATE TABLE IF NOT EXISTS distributor_violation_record (
    id              BIGSERIAL PRIMARY KEY,
    tenant_id       BIGINT NOT NULL,
    distributor_id  BIGINT NOT NULL REFERENCES distributor(id),
    violation_type  VARCHAR(50) NOT NULL,
    punishment      VARCHAR(50) NOT NULL,
    evidence        TEXT,
    punished_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_violation_distributor ON distributor_violation_record (distributor_id, created_at DESC);

ALTER TABLE distributor_violation_record ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON distributor_violation_record
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE distributor_violation_record FORCE ROW LEVEL SECURITY;

COMMIT;
