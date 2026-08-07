-- +goose Up
ALTER TABLE finance_accounts
    ADD COLUMN include_in_net_worth BOOLEAN NOT NULL DEFAULT TRUE;

COMMENT ON COLUMN finance_accounts.include_in_net_worth IS '是否计入账本净资产';

-- +goose Down
ALTER TABLE finance_accounts
    DROP COLUMN include_in_net_worth;
