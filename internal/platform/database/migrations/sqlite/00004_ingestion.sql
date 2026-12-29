-- +goose Up
-- SQLite has no persistent column-comment catalog; the matching GORM COMMENT tags and these
-- table/column descriptions keep the SQLite schema documentation aligned with PostgreSQL.
-- finance_ingestion_objects: upload metadata, random storage key, MIME, size, digest, expiry, deletion time.
CREATE TABLE finance_ingestion_objects (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id TEXT NOT NULL UNIQUE,
    account_id INTEGER NOT NULL REFERENCES finance_users(id),
    book_id INTEGER NOT NULL REFERENCES finance_books(id),
    storage_key TEXT NOT NULL UNIQUE,
    mime_type TEXT NOT NULL,
    size_bytes INTEGER NOT NULL CHECK(size_bytes > 0 AND size_bytes <= 10485760),
    sha256 TEXT NOT NULL CHECK(length(sha256) = 64 AND sha256 NOT GLOB '*[^0-9A-Fa-f]*'),
    expires_at DATETIME,
    deleted_at DATETIME,
    created_at DATETIME NOT NULL
);
CREATE INDEX idx_finance_ingestion_objects_namespace ON finance_ingestion_objects(account_id,book_id,created_at);
CREATE INDEX idx_finance_ingestion_objects_expiry ON finance_ingestion_objects(expires_at) WHERE deleted_at IS NULL;

-- finance_ingestion_jobs: recognition/import state, progress, source, errors, attempts, and lease.
CREATE TABLE finance_ingestion_jobs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id TEXT NOT NULL UNIQUE,
    account_id INTEGER NOT NULL REFERENCES finance_users(id),
    book_id INTEGER NOT NULL REFERENCES finance_books(id),
    kind TEXT NOT NULL CHECK(kind IN ('recognition','import')),
    status TEXT NOT NULL CHECK(status IN ('queued','processing','needs_review','completed','failed','cancelled')),
    progress INTEGER NOT NULL DEFAULT 0 CHECK(progress >= 0 AND progress <= 100),
    storage_key TEXT NOT NULL DEFAULT '',
    sha256 TEXT NOT NULL DEFAULT '' CHECK(sha256 = '' OR (length(sha256) = 64 AND sha256 NOT GLOB '*[^0-9A-Fa-f]*')),
    error_code TEXT NOT NULL DEFAULT '',
    error_message TEXT NOT NULL DEFAULT '',
    attempt INTEGER NOT NULL DEFAULT 0 CHECK(attempt >= 0),
    lease_owner TEXT NOT NULL DEFAULT '',
    lease_expires_at DATETIME,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);
CREATE INDEX idx_finance_ingestion_jobs_namespace ON finance_ingestion_jobs(account_id,book_id,created_at DESC);
CREATE INDEX idx_finance_ingestion_jobs_queue ON finance_ingestion_jobs(status,lease_expires_at,created_at);

-- finance_ingestion_drafts: candidate transaction fields and optimistic version.
CREATE TABLE finance_ingestion_drafts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id TEXT NOT NULL UNIQUE,
    job_id INTEGER NOT NULL REFERENCES finance_ingestion_jobs(id),
    account_id INTEGER NOT NULL REFERENCES finance_users(id),
    book_id INTEGER NOT NULL REFERENCES finance_books(id),
    merchant TEXT NOT NULL,
    note TEXT NOT NULL DEFAULT '',
    amount_fen INTEGER NOT NULL DEFAULT 0 CHECK(amount_fen >= 0),
    occurred_at DATETIME,
    account_public_id TEXT NOT NULL DEFAULT '',
    category_public_id TEXT NOT NULL DEFAULT '',
    confidence_bps INTEGER NOT NULL DEFAULT 0 CHECK(confidence_bps >= 0 AND confidence_bps <= 10000),
    duplicate_of TEXT,
    selected BOOLEAN NOT NULL DEFAULT 1,
    version INTEGER NOT NULL DEFAULT 1 CHECK(version > 0),
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);
CREATE INDEX idx_finance_ingestion_drafts_job ON finance_ingestion_drafts(job_id,id);
CREATE INDEX idx_finance_ingestion_drafts_namespace ON finance_ingestion_drafts(account_id,book_id,created_at);

-- +goose Down
DROP TABLE finance_ingestion_drafts;
DROP TABLE finance_ingestion_jobs;
DROP TABLE finance_ingestion_objects;
