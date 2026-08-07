-- +goose Up
ALTER TABLE finance_wechat_identities ADD COLUMN openid_ciphertext TEXT NOT NULL DEFAULT '';
ALTER TABLE finance_wechat_identities ADD COLUMN openid_key_version TEXT NOT NULL DEFAULT '';
CREATE TABLE finance_user_profiles (id INTEGER PRIMARY KEY AUTOINCREMENT, account_id INTEGER NOT NULL UNIQUE REFERENCES finance_users(id), privacy_policy_version TEXT NOT NULL DEFAULT '', privacy_consented_at DATETIME, primary_goal TEXT, onboarding_completed_at DATETIME, onboarding_path TEXT NOT NULL DEFAULT 'organizer', created_at DATETIME NOT NULL, updated_at DATETIME NOT NULL);
CREATE TABLE finance_book_members (id INTEGER PRIMARY KEY AUTOINCREMENT, public_id TEXT NOT NULL UNIQUE, book_id INTEGER NOT NULL REFERENCES finance_books(id), account_id INTEGER NOT NULL REFERENCES finance_users(id), role TEXT NOT NULL CHECK(role IN ('owner','editor','viewer')), created_at DATETIME NOT NULL, updated_at DATETIME NOT NULL, UNIQUE(book_id,account_id));
CREATE UNIQUE INDEX idx_finance_book_owner ON finance_book_members(book_id) WHERE role='owner';
INSERT INTO finance_book_members(public_id,book_id,account_id,role,created_at,updated_at) SELECT lower(hex(randomblob(16))),b.id,b.owner_account_id,'owner',b.created_at,b.updated_at FROM finance_books b WHERE NOT EXISTS (SELECT 1 FROM finance_book_members m WHERE m.book_id=b.id AND m.account_id=b.owner_account_id);
CREATE TABLE finance_book_invitations (id INTEGER PRIMARY KEY AUTOINCREMENT, public_id TEXT NOT NULL UNIQUE, book_id INTEGER NOT NULL REFERENCES finance_books(id), token_hash TEXT NOT NULL UNIQUE, role TEXT NOT NULL CHECK(role IN ('editor','viewer')), status TEXT NOT NULL CHECK(status IN ('active','accepted','expired','revoked')), expires_at DATETIME NOT NULL, accepted_by INTEGER REFERENCES finance_users(id), accepted_at DATETIME, created_at DATETIME NOT NULL);
CREATE INDEX idx_finance_book_inv_active ON finance_book_invitations(book_id,status,expires_at);
CREATE TABLE finance_notification_preferences (id INTEGER PRIMARY KEY AUTOINCREMENT, book_id INTEGER NOT NULL REFERENCES finance_books(id), account_id INTEGER NOT NULL REFERENCES finance_users(id), weekly_report_reminder BOOLEAN NOT NULL DEFAULT FALSE, card_due_reminder BOOLEAN NOT NULL DEFAULT FALSE, created_at DATETIME NOT NULL, updated_at DATETIME NOT NULL, UNIQUE(book_id,account_id));
CREATE TABLE finance_notification_subscriptions (id INTEGER PRIMARY KEY AUTOINCREMENT, account_id INTEGER NOT NULL REFERENCES finance_users(id), template_code TEXT NOT NULL, mode TEXT NOT NULL CHECK(mode IN ('one_time','long_term')), state TEXT NOT NULL, available_grants INTEGER NOT NULL DEFAULT 0 CHECK(available_grants >= 0), last_authorized_at DATETIME, last_sent_at DATETIME, requires_authorization BOOLEAN NOT NULL DEFAULT TRUE, created_at DATETIME NOT NULL, updated_at DATETIME NOT NULL, UNIQUE(account_id,template_code));
CREATE TABLE finance_notification_deliveries (id INTEGER PRIMARY KEY AUTOINCREMENT, book_id INTEGER NOT NULL REFERENCES finance_books(id), account_id INTEGER NOT NULL REFERENCES finance_users(id), template_code TEXT NOT NULL, kind TEXT NOT NULL, subject_key TEXT NOT NULL, scheduled_at DATETIME NOT NULL, status TEXT NOT NULL CHECK(status IN ('pending','leased','sent','failed','skipped','unknown')), lease_owner TEXT NOT NULL DEFAULT '', lease_until DATETIME, attempts INTEGER NOT NULL DEFAULT 0, next_attempt_at DATETIME, last_error TEXT NOT NULL DEFAULT '', created_at DATETIME NOT NULL, updated_at DATETIME NOT NULL, UNIQUE(account_id,kind,subject_key));
CREATE INDEX idx_finance_notification_delivery_queue ON finance_notification_deliveries(status,scheduled_at,next_attempt_at);

-- +goose Down
DROP TABLE finance_notification_deliveries;
DROP TABLE finance_notification_subscriptions;
DROP TABLE finance_notification_preferences;
DROP TABLE finance_book_invitations;
DROP INDEX idx_finance_book_owner;
DROP TABLE finance_book_members;
DROP TABLE finance_user_profiles;
ALTER TABLE finance_wechat_identities DROP COLUMN openid_key_version;
ALTER TABLE finance_wechat_identities DROP COLUMN openid_ciphertext;
