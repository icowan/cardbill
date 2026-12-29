-- +goose Up
ALTER TABLE finance_ingestion_jobs
    ADD COLUMN source VARCHAR(16) NOT NULL DEFAULT ''
        CHECK(source IN ('','screenshot','camera','clipboard'));
UPDATE finance_ingestion_jobs SET source = 'screenshot' WHERE kind = 'recognition';
ALTER TABLE finance_ingestion_drafts
    ADD COLUMN suggested_category_name VARCHAR(64) NOT NULL DEFAULT '';
ALTER TABLE finance_accounts
    ADD COLUMN last_four VARCHAR(4) NOT NULL DEFAULT ''
        CHECK(last_four = '' OR last_four ~ '^[0-9]{4}$');
ALTER TABLE finance_accounts
    ADD COLUMN recognition_aliases JSONB NOT NULL DEFAULT '[]'::jsonb
        CHECK(jsonb_typeof(recognition_aliases) = 'array');

COMMENT ON COLUMN finance_ingestion_jobs.source IS
    '识别录入来源:screenshot-相册截图,camera-相机,clipboard-剪贴板;导入任务为空';
COMMENT ON COLUMN finance_ingestion_drafts.suggested_category_name IS
    '模型建议的新支出分类名称，需用户确认后创建';
COMMENT ON COLUMN finance_accounts.last_four IS
    '支付账户末四位，可为空';
COMMENT ON COLUMN finance_accounts.recognition_aliases IS
    '识别支付账户使用的别名JSON数组';

-- +goose Down
ALTER TABLE finance_accounts
    DROP COLUMN recognition_aliases,
    DROP COLUMN last_four;
ALTER TABLE finance_ingestion_drafts DROP COLUMN suggested_category_name;
ALTER TABLE finance_ingestion_jobs DROP COLUMN source;
