-- +goose Up
ALTER TABLE finance_accounts
    ADD COLUMN include_in_net_worth INTEGER NOT NULL DEFAULT 1 CHECK(include_in_net_worth IN (0, 1));

-- +goose Down
ALTER TABLE finance_accounts
    DROP COLUMN include_in_net_worth;
