-- +goose Up
ALTER TABLE finance_notification_subscriptions
    ALTER COLUMN state TYPE VARCHAR(32);

COMMENT ON COLUMN finance_notification_subscriptions.state IS
    '授权状态:authorized/reject/ban/filter/requires_authorization';

-- +goose Down
UPDATE finance_notification_subscriptions
SET state = 'reject'
WHERE length(state) > 16;

ALTER TABLE finance_notification_subscriptions
    ALTER COLUMN state TYPE VARCHAR(16);

COMMENT ON COLUMN finance_notification_subscriptions.state IS
    '授权状态:authorized/reject/ban/filter';
