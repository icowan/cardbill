-- +goose NO TRANSACTION
-- +goose Up
-- Recognition drafts now carry the transaction kind and optional destination/statement references.
ALTER TABLE finance_ingestion_drafts
    ADD COLUMN kind TEXT NOT NULL DEFAULT 'expense'
        CHECK(kind IN ('expense','income','transfer','repayment','refund'));
ALTER TABLE finance_ingestion_drafts
    ADD COLUMN destination_account_public_id TEXT NOT NULL DEFAULT '';
ALTER TABLE finance_ingestion_drafts
    ADD COLUMN statement_public_id TEXT NOT NULL DEFAULT '';
ALTER TABLE finance_ingestion_jobs
    ADD COLUMN next_attempt_at DATETIME;

-- +goose StatementBegin
PRAGMA foreign_keys = OFF;
DROP VIEW finance_current_postings;
CREATE TABLE finance_transactions_v2 (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id TEXT NOT NULL UNIQUE,
    book_id INTEGER NOT NULL REFERENCES finance_books(id),
    merchant TEXT NOT NULL,
    note TEXT NOT NULL DEFAULT '',
    kind TEXT NOT NULL CHECK(kind IN ('expense','income','transfer','repayment','refund')),
    status TEXT NOT NULL,
    amount_fen INTEGER NOT NULL CHECK(amount_fen > 0),
    source_account_id INTEGER NOT NULL REFERENCES finance_accounts(id),
    destination_account_id INTEGER REFERENCES finance_accounts(id),
    category_id INTEGER REFERENCES finance_categories(id),
    current_journal_entry_id INTEGER,
    version INTEGER NOT NULL DEFAULT 1,
    occurred_at DATETIME NOT NULL,
    deleted_at DATETIME,
    created_by INTEGER NOT NULL REFERENCES finance_users(id),
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);
INSERT INTO finance_transactions_v2
SELECT id, public_id, book_id, merchant, note, kind, status, amount_fen,
       source_account_id, destination_account_id, category_id, current_journal_entry_id,
       version, occurred_at, deleted_at, created_by, created_at, updated_at
FROM finance_transactions;
DROP TABLE finance_transactions;
ALTER TABLE finance_transactions_v2 RENAME TO finance_transactions;
CREATE INDEX idx_finance_tx_list ON finance_transactions(book_id, occurred_at DESC, public_id DESC);
CREATE INDEX idx_finance_tx_current ON finance_transactions(book_id, deleted_at, current_journal_entry_id);
CREATE VIEW finance_current_postings AS
SELECT t.book_id,t.id AS transaction_id,t.public_id AS transaction_public_id,t.kind,t.occurred_at,
       l.entry_id,l.id AS line_id,l.account_id,l.category_id,l.side,l.amount_fen
FROM finance_transactions t
JOIN finance_journal_entries e ON e.id=t.current_journal_entry_id AND e.status='posted'
JOIN finance_journal_lines l ON l.entry_id=e.id
WHERE t.deleted_at IS NULL;
PRAGMA foreign_keys = ON;
-- +goose StatementEnd

DROP INDEX idx_finance_ingestion_jobs_queue;
CREATE INDEX idx_finance_ingestion_jobs_queue
    ON finance_ingestion_jobs(status,next_attempt_at,lease_expires_at,created_at);

UPDATE finance_ingestion_jobs
SET status = 'failed',
    progress = 100,
    error_code = 'no_transaction_candidates',
    error_message = '没有识别到可入账交易',
    lease_owner = '',
    lease_expires_at = NULL,
    next_attempt_at = NULL,
    updated_at = CURRENT_TIMESTAMP
WHERE kind = 'recognition'
  AND status = 'needs_review'
  AND NOT EXISTS (
      SELECT 1
      FROM finance_ingestion_drafts
      WHERE finance_ingestion_drafts.job_id = finance_ingestion_jobs.id
  );

-- +goose Down
-- +goose StatementBegin
PRAGMA foreign_keys = OFF;
UPDATE finance_transactions SET kind = 'income' WHERE kind = 'refund';
DROP VIEW finance_current_postings;
CREATE TABLE finance_transactions_v1 (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id TEXT NOT NULL UNIQUE,
    book_id INTEGER NOT NULL REFERENCES finance_books(id),
    merchant TEXT NOT NULL,
    note TEXT NOT NULL DEFAULT '',
    kind TEXT NOT NULL CHECK(kind IN ('expense','income','transfer','repayment')),
    status TEXT NOT NULL,
    amount_fen INTEGER NOT NULL CHECK(amount_fen > 0),
    source_account_id INTEGER NOT NULL REFERENCES finance_accounts(id),
    destination_account_id INTEGER REFERENCES finance_accounts(id),
    category_id INTEGER REFERENCES finance_categories(id),
    current_journal_entry_id INTEGER,
    version INTEGER NOT NULL DEFAULT 1,
    occurred_at DATETIME NOT NULL,
    deleted_at DATETIME,
    created_by INTEGER NOT NULL REFERENCES finance_users(id),
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);
INSERT INTO finance_transactions_v1
SELECT id, public_id, book_id, merchant, note, kind, status, amount_fen,
       source_account_id, destination_account_id, category_id, current_journal_entry_id,
       version, occurred_at, deleted_at, created_by, created_at, updated_at
FROM finance_transactions;
DROP TABLE finance_transactions;
ALTER TABLE finance_transactions_v1 RENAME TO finance_transactions;
CREATE INDEX idx_finance_tx_list ON finance_transactions(book_id, occurred_at DESC, public_id DESC);
CREATE INDEX idx_finance_tx_current ON finance_transactions(book_id, deleted_at, current_journal_entry_id);
CREATE VIEW finance_current_postings AS
SELECT t.book_id,t.id AS transaction_id,t.public_id AS transaction_public_id,t.kind,t.occurred_at,
       l.entry_id,l.id AS line_id,l.account_id,l.category_id,l.side,l.amount_fen
FROM finance_transactions t
JOIN finance_journal_entries e ON e.id=t.current_journal_entry_id AND e.status='posted'
JOIN finance_journal_lines l ON l.entry_id=e.id
WHERE t.deleted_at IS NULL;
PRAGMA foreign_keys = ON;
-- +goose StatementEnd
DROP INDEX idx_finance_ingestion_jobs_queue;
CREATE INDEX idx_finance_ingestion_jobs_queue
    ON finance_ingestion_jobs(status,lease_expires_at,created_at);
ALTER TABLE finance_ingestion_jobs DROP COLUMN next_attempt_at;
ALTER TABLE finance_ingestion_drafts DROP COLUMN statement_public_id;
ALTER TABLE finance_ingestion_drafts DROP COLUMN destination_account_public_id;
ALTER TABLE finance_ingestion_drafts DROP COLUMN kind;
