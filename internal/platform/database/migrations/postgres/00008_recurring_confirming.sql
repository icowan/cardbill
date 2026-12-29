-- +goose Up
ALTER TABLE finance_recurring_occurrences
    DROP CONSTRAINT finance_recurring_occurrences_status_check;
ALTER TABLE finance_recurring_occurrences
    ADD CONSTRAINT finance_recurring_occurrences_status_check
    CHECK(status IN ('pending','confirming','confirmed','skipped'));

-- +goose Down
UPDATE finance_recurring_occurrences
SET status = 'pending', version = version + 1, updated_at = CURRENT_TIMESTAMP
WHERE status = 'confirming';
ALTER TABLE finance_recurring_occurrences
    DROP CONSTRAINT finance_recurring_occurrences_status_check;
ALTER TABLE finance_recurring_occurrences
    ADD CONSTRAINT finance_recurring_occurrences_status_check
    CHECK(status IN ('pending','confirmed','skipped'));
