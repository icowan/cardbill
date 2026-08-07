-- +goose Up
CREATE TABLE finance_import_job_states (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    account_id INTEGER NOT NULL REFERENCES finance_users(id),
    book_id INTEGER NOT NULL REFERENCES finance_books(id),
    job_public_id TEXT NOT NULL REFERENCES finance_ingestion_jobs(public_id) ON DELETE CASCADE,
    payload_json TEXT NOT NULL CHECK(length(CAST(payload_json AS BLOB)) > 0 AND length(CAST(payload_json AS BLOB)) <= 8388608),
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    UNIQUE(account_id, book_id, job_public_id)
);
CREATE INDEX idx_finance_import_job_states_job ON finance_import_job_states(account_id, book_id, job_public_id);

-- +goose Down
DROP TABLE finance_import_job_states;
