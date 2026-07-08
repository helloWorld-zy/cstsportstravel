-- Migration 026: Create passport_info table (R027)
-- Backs internal/order/model.PassportInfo. This table never existed in any
-- prior migration even though the Go model and repository expected it,
-- meaning passport management (CreatePassport/GetPassportList) could never
-- persist data on a real database.

BEGIN;

CREATE TABLE IF NOT EXISTS passport_info (
    id                  BIGSERIAL PRIMARY KEY,
    tenant_id           BIGINT NOT NULL DEFAULT 0,
    user_id             BIGINT NOT NULL,
    name_cn             TEXT NOT NULL,          -- AES-256-GCM encrypted
    name_pinyin         TEXT NOT NULL,          -- AES-256-GCM encrypted
    passport_number     TEXT NOT NULL,          -- AES-256-GCM encrypted
    passport_expiry     DATE NOT NULL,
    issue_place         VARCHAR(100),
    nationality         VARCHAR(50) NOT NULL DEFAULT '中国',
    gender              VARCHAR(10),
    birth_date          DATE,
    birth_place         VARCHAR(100),
    passport_photo_url  VARCHAR(500),
    is_default          BOOLEAN NOT NULL DEFAULT false,
    status              VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_passport_user ON passport_info (tenant_id, user_id);

COMMENT ON TABLE passport_info IS '用户护照信息表（出境游）';
COMMENT ON COLUMN passport_info.name_cn IS '中文姓名 (AES-256-GCM 加密)';
COMMENT ON COLUMN passport_info.name_pinyin IS '拼音姓名 (AES-256-GCM 加密)';
COMMENT ON COLUMN passport_info.passport_number IS '护照号 (AES-256-GCM 加密)';

ALTER TABLE passport_info ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON passport_info
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
ALTER TABLE passport_info FORCE ROW LEVEL SECURITY;

COMMIT;
