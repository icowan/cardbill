-- +goose Up
CREATE TABLE finance_privacy_preferences (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    account_id INTEGER NOT NULL UNIQUE REFERENCES finance_users(id),
    original_image_retention TEXT NOT NULL DEFAULT 'delete_after_processing' CHECK(original_image_retention IN ('delete_after_processing','keep_30_days')),
    analytics_consent INTEGER NOT NULL DEFAULT 0 CHECK(analytics_consent IN (0,1)),
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);

CREATE TABLE finance_export_tasks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id TEXT NOT NULL UNIQUE,
    account_id INTEGER NOT NULL REFERENCES finance_users(id),
    scope TEXT NOT NULL CHECK(scope IN ('profile','book')),
    book_id INTEGER REFERENCES finance_books(id),
    status TEXT NOT NULL DEFAULT 'preparing' CHECK(status IN ('preparing','ready','failed','expired')),
    object_key TEXT NOT NULL DEFAULT '',
    download_token_hash TEXT NOT NULL DEFAULT '',
    download_token_consumed_at DATETIME,
    failure_message TEXT NOT NULL DEFAULT '',
    expires_at DATETIME NOT NULL,
    ready_at DATETIME,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    CHECK((scope = 'profile' AND book_id IS NULL) OR (scope = 'book' AND book_id IS NOT NULL))
);

CREATE INDEX idx_finance_export_tasks_account ON finance_export_tasks(account_id, created_at DESC);
CREATE INDEX idx_finance_export_tasks_status ON finance_export_tasks(status, expires_at);
CREATE INDEX idx_finance_export_tasks_token ON finance_export_tasks(download_token_hash);

-- +goose Down
DROP TABLE finance_export_tasks;
DROP TABLE finance_privacy_preferences;
