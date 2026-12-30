package financecore

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/icowan/cardbill/internal/platform/config"
	"github.com/icowan/cardbill/internal/platform/database"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func BenchmarkReport100KPostgres(b *testing.B) {
	dsn := os.Getenv("BENCH_POSTGRES_URL")
	if dsn == "" {
		b.Skip("BENCH_POSTGRES_URL is not configured")
	}
	ctx := context.Background()
	db, err := database.Open(ctx, config.Database{Driver: "postgres", URL: dsn, MaxOpenConnections: 8, MaxIdleConnections: 4, ConnectionLifetime: time.Minute, StatementTimeout: 5 * time.Second})
	require.NoError(b, err)
	defer db.SQLCloser()
	require.NoError(b, db.Migrate(ctx, "up"))
	require.NoError(b, db.Gorm.Exec("TRUNCATE finance_idempotency_records,finance_user_tasks,finance_report_actions,finance_liabilities,finance_statement_repayments,finance_credit_card_statements,finance_savings_goals,finance_budgets,finance_cashflow_baselines,finance_transaction_versions,finance_journal_lines,finance_transactions,finance_journal_entries,finance_categories,finance_accounts,finance_books,finance_refresh_tokens,finance_wechat_identities,finance_users RESTART IDENTITY CASCADE").Error)
	repo := New(db.Gorm)
	user, err := repo.FindOrCreateDevUser(ctx, "benchmark-user", "Benchmark")
	require.NoError(b, err)
	books, err := repo.ListBooks(ctx, user.ID)
	require.NoError(b, err)
	book := books[0]
	account, err := repo.CreateAccount(ctx, user.ID, book.PublicID, AccountInput{Name: "测试账户", Type: "debit"})
	require.NoError(b, err)
	categories, err := repo.ListCategories(ctx, user.ID, book.PublicID)
	require.NoError(b, err)
	raw := repo.(*repository).db
	var accountID uint
	require.NoError(b, raw.Raw("SELECT id FROM finance_accounts WHERE public_id=?", account.ID).Scan(&accountID).Error)
	categoryID := categories[0].ID
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	require.NoError(b, raw.Exec("ALTER TABLE finance_journal_lines DISABLE TRIGGER finance_journal_balance").Error)
	seedErr := raw.Transaction(func(tx *gorm.DB) error {
		// Bulk fixture writes may exceed the query timeout on shared CI runners.
		if err := tx.Exec("SET LOCAL statement_timeout = '60s'").Error; err != nil {
			return err
		}
		if err := tx.Exec(`INSERT INTO finance_transactions(public_id,book_id,merchant,note,kind,status,amount_fen,source_account_id,category_id,version,occurred_at,created_by,created_at,updated_at) SELECT md5('tx'||g)::uuid,?,'基准交易','','expense','confirmed',100,?,?,1,?::timestamptz + ((g % 365)||' days')::interval,?,NOW(),NOW() FROM generate_series(1,100000) g`, book.ID, accountID, categoryID, start, user.ID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`INSERT INTO finance_journal_entries(public_id,book_id,transaction_id,status,entry_type,created_at) SELECT md5('je'||id)::uuid,book_id,id,'draft','original',NOW() FROM finance_transactions WHERE book_id=?`, book.ID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`INSERT INTO finance_journal_lines(entry_id,category_id,side,amount_fen,created_at) SELECT id,?,'debit',100,NOW() FROM finance_journal_entries WHERE book_id=?`, categoryID, book.ID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`INSERT INTO finance_journal_lines(entry_id,account_id,side,amount_fen,created_at) SELECT id,?,'credit',100,NOW() FROM finance_journal_entries WHERE book_id=?`, accountID, book.ID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE finance_journal_entries SET status='posted' WHERE book_id=?`, book.ID).Error; err != nil {
			return err
		}
		return tx.Exec(`UPDATE finance_transactions t SET current_journal_entry_id=e.id FROM finance_journal_entries e WHERE e.transaction_id=t.id AND t.book_id=?`, book.ID).Error
	})
	enableErr := raw.Exec("ALTER TABLE finance_journal_lines ENABLE TRIGGER finance_journal_balance").Error
	require.NoError(b, seedErr)
	require.NoError(b, enableErr)
	// Each benchmark round replaces all rows. Plan against this round's book and postings.
	require.NoError(b, raw.Exec("ANALYZE finance_transactions, finance_journal_entries, finance_journal_lines, finance_categories").Error)
	var unbalanced int64
	require.NoError(b, raw.Raw("SELECT COUNT(*) FROM (SELECT entry_id FROM finance_journal_lines GROUP BY entry_id HAVING SUM(CASE WHEN side='debit' THEN amount_fen ELSE 0 END) <> SUM(CASE WHEN side='credit' THEN amount_fen ELSE 0 END)) entries").Scan(&unbalanced).Error)
	require.Zero(b, unbalanced)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		begin := time.Now()
		_, err := repo.Report(ctx, user.ID, book.PublicID, start, start.AddDate(1, 0, 0))
		require.NoError(b, err)
		if elapsed := time.Since(begin); elapsed > 2*time.Second {
			b.Fatalf("100k report exceeded 2s: %s", elapsed)
		}
	}
}
