-- +goose Up
CREATE TABLE finance_repayment_links (
    transaction_id INTEGER NOT NULL PRIMARY KEY REFERENCES finance_transactions(id),
    statement_repayment_id INTEGER UNIQUE REFERENCES finance_statement_repayments(id),
    book_id INTEGER NOT NULL REFERENCES finance_books(id),
    created_at DATETIME NOT NULL
) WITHOUT ROWID;

-- +goose Down
-- SQLite only supports RAISE inside triggers. An existing link must abort the whole migration.
CREATE TEMP TABLE repayment_down_guard (n INTEGER CONSTRAINT finance_repayment_links_must_be_empty CHECK (n = 0));
INSERT INTO repayment_down_guard SELECT 1 FROM finance_repayment_links LIMIT 1;
DROP TABLE repayment_down_guard;
DROP TABLE finance_repayment_links;
