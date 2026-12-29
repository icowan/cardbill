-- +goose Up
CREATE TABLE finance_repayment_links (
    transaction_id BIGINT NOT NULL PRIMARY KEY REFERENCES finance_transactions(id),
    statement_repayment_id BIGINT UNIQUE REFERENCES finance_statement_repayments(id),
    book_id BIGINT NOT NULL REFERENCES finance_books(id),
    created_at TIMESTAMPTZ NOT NULL
);

-- +goose Down
LOCK TABLE finance_repayment_links IN ACCESS EXCLUSIVE MODE;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM finance_repayment_links) THEN
        RAISE EXCEPTION 'cannot drop non-empty finance_repayment_links';
    END IF;
END $$;
-- +goose StatementEnd
DROP TABLE finance_repayment_links;
