-- +goose Up
CREATE TABLE finance_merchant_rules (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id TEXT NOT NULL UNIQUE,
    book_id INTEGER NOT NULL REFERENCES finance_books(id),
    normalized_merchant TEXT NOT NULL,
    category_id INTEGER NOT NULL REFERENCES finance_categories(id),
    priority INTEGER NOT NULL DEFAULT 0,
    enabled INTEGER NOT NULL DEFAULT 1 CHECK(enabled IN (0, 1)),
    created_by INTEGER NOT NULL REFERENCES finance_users(id),
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);
CREATE INDEX idx_finance_merchant_rules_match ON finance_merchant_rules(book_id, enabled, priority, created_at);

CREATE TABLE finance_recurring_rules (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id TEXT NOT NULL UNIQUE,
    book_id INTEGER NOT NULL REFERENCES finance_books(id),
    kind TEXT NOT NULL CHECK(kind IN ('expense','income')),
    frequency TEXT NOT NULL CHECK(frequency IN ('daily','weekly','monthly')),
    interval_count INTEGER NOT NULL DEFAULT 1 CHECK(interval_count > 0),
    local_time TEXT NOT NULL,
    weekday INTEGER,
    monthday INTEGER,
    timezone TEXT NOT NULL,
    merchant TEXT NOT NULL,
    amount_fen INTEGER NOT NULL CHECK(amount_fen > 0),
    account_id INTEGER NOT NULL REFERENCES finance_accounts(id),
    category_id INTEGER NOT NULL REFERENCES finance_categories(id),
    start_date DATE NOT NULL,
    end_date DATE,
    enabled INTEGER NOT NULL DEFAULT 1 CHECK(enabled IN (0, 1)),
    next_occurrence_at DATETIME,
    lease_owner TEXT,
    lease_until DATETIME,
    created_by INTEGER NOT NULL REFERENCES finance_users(id),
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    CHECK((frequency = 'daily' AND weekday IS NULL AND monthday IS NULL)
       OR (frequency = 'weekly' AND weekday BETWEEN 0 AND 6 AND monthday IS NULL)
       OR (frequency = 'monthly' AND weekday IS NULL AND monthday BETWEEN 1 AND 31))
);
CREATE INDEX idx_finance_recurring_rules_due ON finance_recurring_rules(enabled, next_occurrence_at, lease_until);
CREATE INDEX idx_finance_recurring_rules_book ON finance_recurring_rules(book_id, created_at);

CREATE TABLE finance_recurring_occurrences (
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
CREATE INDEX idx_finance_recurring_occurrences_list ON finance_recurring_occurrences(book_id, scheduled_at DESC, public_id DESC);
CREATE INDEX idx_finance_recurring_occurrences_status ON finance_recurring_occurrences(book_id, status, scheduled_at);

-- +goose Down
DROP TABLE finance_recurring_occurrences;
DROP TABLE finance_recurring_rules;
DROP TABLE finance_merchant_rules;
