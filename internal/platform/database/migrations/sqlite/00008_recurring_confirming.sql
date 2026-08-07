-- +goose Up
CREATE TABLE finance_recurring_occurrences_v2 (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id TEXT NOT NULL UNIQUE,
    book_id INTEGER NOT NULL REFERENCES finance_books(id),
    rule_id INTEGER NOT NULL REFERENCES finance_recurring_rules(id) ON DELETE CASCADE,
    scheduled_at DATETIME NOT NULL,
    idempotency_key TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL CHECK(status IN ('pending','confirming','confirmed','skipped')),
    version INTEGER NOT NULL DEFAULT 1,
    transaction_public_id TEXT,
    confirmed_by INTEGER REFERENCES finance_users(id),
    confirmed_at DATETIME,
    skipped_by INTEGER REFERENCES finance_users(id),
    skipped_at DATETIME,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    UNIQUE(rule_id, scheduled_at)
);
INSERT INTO finance_recurring_occurrences_v2
SELECT id, public_id, book_id, rule_id, scheduled_at, idempotency_key, status, version,
       transaction_public_id, confirmed_by, confirmed_at, skipped_by, skipped_at, created_at, updated_at
FROM finance_recurring_occurrences;
DROP TABLE finance_recurring_occurrences;
ALTER TABLE finance_recurring_occurrences_v2 RENAME TO finance_recurring_occurrences;
CREATE INDEX idx_finance_recurring_occurrences_list ON finance_recurring_occurrences(book_id, scheduled_at DESC, public_id DESC);
CREATE INDEX idx_finance_recurring_occurrences_status ON finance_recurring_occurrences(book_id, status, scheduled_at);

-- +goose Down
UPDATE finance_recurring_occurrences
SET status = 'pending', version = version + 1, updated_at = CURRENT_TIMESTAMP
WHERE status = 'confirming';
CREATE TABLE finance_recurring_occurrences_v1 (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id TEXT NOT NULL UNIQUE,
    book_id INTEGER NOT NULL REFERENCES finance_books(id),
    rule_id INTEGER NOT NULL REFERENCES finance_recurring_rules(id) ON DELETE CASCADE,
    scheduled_at DATETIME NOT NULL,
    idempotency_key TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL CHECK(status IN ('pending','confirmed','skipped')),
    version INTEGER NOT NULL DEFAULT 1,
    transaction_public_id TEXT,
    confirmed_by INTEGER REFERENCES finance_users(id),
    confirmed_at DATETIME,
    skipped_by INTEGER REFERENCES finance_users(id),
    skipped_at DATETIME,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    UNIQUE(rule_id, scheduled_at)
);
INSERT INTO finance_recurring_occurrences_v1
SELECT id, public_id, book_id, rule_id, scheduled_at, idempotency_key, status, version,
       transaction_public_id, confirmed_by, confirmed_at, skipped_by, skipped_at, created_at, updated_at
FROM finance_recurring_occurrences;
DROP TABLE finance_recurring_occurrences;
ALTER TABLE finance_recurring_occurrences_v1 RENAME TO finance_recurring_occurrences;
CREATE INDEX idx_finance_recurring_occurrences_list ON finance_recurring_occurrences(book_id, scheduled_at DESC, public_id DESC);
CREATE INDEX idx_finance_recurring_occurrences_status ON finance_recurring_occurrences(book_id, status, scheduled_at);
