-- +goose Up
ALTER TABLE finance_ingestion_jobs
    ADD COLUMN source TEXT NOT NULL DEFAULT ''
        CHECK(source IN ('','screenshot','camera','clipboard'));
UPDATE finance_ingestion_jobs SET source = 'screenshot' WHERE kind = 'recognition';
ALTER TABLE finance_ingestion_drafts
    ADD COLUMN suggested_category_name TEXT NOT NULL DEFAULT '';
ALTER TABLE finance_accounts
    ADD COLUMN last_four TEXT NOT NULL DEFAULT ''
        CHECK(last_four = '' OR (length(last_four) = 4 AND last_four NOT GLOB '*[^0-9]*'));
ALTER TABLE finance_accounts
    ADD COLUMN recognition_aliases TEXT NOT NULL DEFAULT '[]';

-- +goose Down
ALTER TABLE finance_accounts DROP COLUMN recognition_aliases;
ALTER TABLE finance_accounts DROP COLUMN last_four;
ALTER TABLE finance_ingestion_drafts DROP COLUMN suggested_category_name;
ALTER TABLE finance_ingestion_jobs DROP COLUMN source;
