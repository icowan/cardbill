-- +goose Up
ALTER TABLE finance_ingestion_drafts
    ADD COLUMN kind VARCHAR(16) NOT NULL DEFAULT 'expense'
        CHECK(kind IN ('expense','income','transfer','repayment','refund')),
    ADD COLUMN destination_account_public_id VARCHAR(36) NOT NULL DEFAULT '',
    ADD COLUMN statement_public_id VARCHAR(36) NOT NULL DEFAULT '';

ALTER TABLE finance_ingestion_jobs
    ADD COLUMN next_attempt_at TIMESTAMPTZ;

ALTER TABLE finance_transactions
    DROP CONSTRAINT finance_transactions_kind_check;
ALTER TABLE finance_transactions
    ADD CONSTRAINT finance_transactions_kind_check
        CHECK(kind IN ('expense','income','transfer','repayment','refund'));

DROP INDEX idx_finance_ingestion_jobs_queue;
CREATE INDEX idx_finance_ingestion_jobs_queue
    ON finance_ingestion_jobs(status,next_attempt_at,lease_expires_at,created_at);

UPDATE finance_ingestion_jobs AS jobs
SET status = 'failed',
    progress = 100,
    error_code = 'no_transaction_candidates',
    error_message = '没有识别到可入账交易',
    lease_owner = '',
    lease_expires_at = NULL,
    next_attempt_at = NULL,
    updated_at = CURRENT_TIMESTAMP
WHERE jobs.kind = 'recognition'
  AND jobs.status = 'needs_review'
  AND NOT EXISTS (
      SELECT 1
      FROM finance_ingestion_drafts AS drafts
      WHERE drafts.job_id = jobs.id
  );

COMMENT ON COLUMN finance_ingestion_drafts.kind IS '交易类型:expense-支出,income-收入,transfer-转账,repayment-还款,refund-退款';
COMMENT ON COLUMN finance_ingestion_drafts.destination_account_public_id IS '转账或还款目标账户公开ID';
COMMENT ON COLUMN finance_ingestion_drafts.statement_public_id IS '还款关联账单公开ID，可为空';
COMMENT ON COLUMN finance_ingestion_jobs.next_attempt_at IS '任务下次允许重试时间';

-- +goose Down
UPDATE finance_transactions
SET kind = 'income'
WHERE kind = 'refund';
ALTER TABLE finance_transactions
    DROP CONSTRAINT finance_transactions_kind_check;
ALTER TABLE finance_transactions
    ADD CONSTRAINT finance_transactions_kind_check
        CHECK(kind IN ('expense','income','transfer','repayment'));
DROP INDEX idx_finance_ingestion_jobs_queue;
CREATE INDEX idx_finance_ingestion_jobs_queue
    ON finance_ingestion_jobs(status,lease_expires_at,created_at);
ALTER TABLE finance_ingestion_jobs DROP COLUMN next_attempt_at;
ALTER TABLE finance_ingestion_drafts
    DROP COLUMN statement_public_id,
    DROP COLUMN destination_account_public_id,
    DROP COLUMN kind;
