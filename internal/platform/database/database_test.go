package database

import (
	"context"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/icowan/cardbill/internal/platform/config"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
)

func openSQLiteTestDatabase(t *testing.T) *DB {
	return openSQLiteTestDatabaseWithConnections(t, 1)
}

func openSQLiteTestDatabaseWithConnections(t *testing.T, maxOpenConnections int) *DB {
	t.Helper()
	db, err := Open(context.Background(), config.Database{Driver: "sqlite", SQLitePath: filepath.Join(t.TempDir(), "finance.db"), MaxOpenConnections: maxOpenConnections, MaxIdleConnections: maxOpenConnections, ConnectionLifetime: time.Minute})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.SQLCloser()) })
	return db
}

func migrateSQLiteToVersion(t *testing.T, db *DB, version int64) {
	t.Helper()
	sqlDB, err := db.Gorm.DB()
	require.NoError(t, err)
	subFS, err := fs.Sub(migrationFS, "migrations/sqlite")
	require.NoError(t, err)
	provider, err := goose.NewProvider(
		goose.DialectSQLite3,
		sqlDB,
		subFS,
		goose.WithDisableGlobalRegistry(true),
		goose.WithTableName(coreMigrationTable),
	)
	require.NoError(t, err)
	_, err = provider.UpTo(context.Background(), version)
	require.NoError(t, err)
}

func openIsolatedPostgresTestDatabase(t *testing.T, dsn string) *DB {
	t.Helper()
	base, err := Open(context.Background(), config.Database{Driver: "postgres", URL: dsn, MaxOpenConnections: 2, MaxIdleConnections: 1, ConnectionLifetime: time.Minute, StatementTimeout: 5 * time.Second})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, base.SQLCloser()) })

	schema := fmt.Sprintf("mingzhang_migration_%d", time.Now().UnixNano())
	require.NoError(t, base.Gorm.Exec(fmt.Sprintf(`CREATE SCHEMA %q`, schema)).Error)
	t.Cleanup(func() {
		require.NoError(t, base.Gorm.Exec(fmt.Sprintf(`DROP SCHEMA IF EXISTS %q CASCADE`, schema)).Error)
	})

	databaseURL, err := url.Parse(dsn)
	require.NoError(t, err)
	require.NotEmpty(t, databaseURL.Scheme, "TEST_POSTGRES_URL must be a URL")
	query := databaseURL.Query()
	query.Set("search_path", schema)
	databaseURL.RawQuery = query.Encode()

	db, err := Open(context.Background(), config.Database{Driver: "postgres", URL: databaseURL.String(), MaxOpenConnections: 4, MaxIdleConnections: 2, ConnectionLifetime: time.Minute, StatementTimeout: 5 * time.Second})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.SQLCloser()) })
	return db
}

func migratePostgresToVersion(t *testing.T, db *DB, version int64) {
	t.Helper()
	sqlDB, err := db.Gorm.DB()
	require.NoError(t, err)
	subFS, err := fs.Sub(migrationFS, "migrations/postgres")
	require.NoError(t, err)
	provider, err := goose.NewProvider(
		goose.DialectPostgres,
		sqlDB,
		subFS,
		goose.WithDisableGlobalRegistry(true),
		goose.WithTableName(coreMigrationTable),
	)
	require.NoError(t, err)
	_, err = provider.UpTo(context.Background(), version)
	require.NoError(t, err)
}

func seedRecognitionMigrationV8(t *testing.T, db *DB, postgres bool) {
	t.Helper()
	now := time.Date(2026, 8, 12, 10, 0, 0, 0, time.UTC)
	userID := "user-migration-v8"
	bookID := "book-migration-v8"
	jobWithDraftID := "job-with-draft-v8"
	emptyJobID := "job-empty-review-v8"
	importJobID := "job-import-v8"
	draftID := "draft-v8"
	if postgres {
		userID = "00000000-0000-7000-8000-000000000001"
		bookID = "00000000-0000-7000-8000-000000000002"
		jobWithDraftID = "00000000-0000-7000-8000-000000000003"
		emptyJobID = "00000000-0000-7000-8000-000000000004"
		draftID = "00000000-0000-7000-8000-000000000005"
		importJobID = "00000000-0000-7000-8000-000000000006"
	}
	require.NoError(t, db.Gorm.Exec("INSERT INTO finance_users(public_id,display_name,status,created_at,updated_at) VALUES(?,?,?,?,?)", userID, "迁移用户", "active", now, now).Error)
	var accountID uint
	require.NoError(t, db.Gorm.Raw("SELECT id FROM finance_users WHERE public_id = ?", userID).Scan(&accountID).Error)
	require.NoError(t, db.Gorm.Exec("INSERT INTO finance_books(public_id,owner_account_id,name,kind,timezone,currency,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?)", bookID, accountID, "迁移账本", "personal", "Asia/Shanghai", "CNY", 1, now, now).Error)
	var internalBookID uint
	require.NoError(t, db.Gorm.Raw("SELECT id FROM finance_books WHERE public_id = ?", bookID).Scan(&internalBookID).Error)
	for _, jobID := range []string{jobWithDraftID, emptyJobID} {
		require.NoError(t, db.Gorm.Exec("INSERT INTO finance_ingestion_jobs(public_id,account_id,book_id,kind,status,progress,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?)", jobID, accountID, internalBookID, "recognition", "needs_review", 100, now, now).Error)
	}
	require.NoError(t, db.Gorm.Exec("INSERT INTO finance_ingestion_jobs(public_id,account_id,book_id,kind,status,progress,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?)", importJobID, accountID, internalBookID, "import", "completed", 100, now, now).Error)
	var internalJobID uint
	require.NoError(t, db.Gorm.Raw("SELECT id FROM finance_ingestion_jobs WHERE public_id = ?", jobWithDraftID).Scan(&internalJobID).Error)
	require.NoError(t, db.Gorm.Exec("INSERT INTO finance_ingestion_drafts(public_id,job_id,account_id,book_id,merchant,amount_fen,occurred_at,selected,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?)", draftID, internalJobID, accountID, internalBookID, "旧识别草稿", 1280, now, true, 1, now, now).Error)
	if !postgres {
		seedSQLiteTransactionBeforeRecognitionMigration(t, db, accountID, internalBookID, now)
	}
}

func seedSQLiteTransactionBeforeRecognitionMigration(t *testing.T, db *DB, accountID, bookID uint, now time.Time) {
	t.Helper()
	require.NoError(t, db.Gorm.Exec("INSERT INTO finance_accounts(public_id,book_id,name,type,institution,opening_balance_fen,include_in_net_worth,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?)", "account-migration-v8", bookID, "迁移账户", "debit", "", 10000, true, now, now).Error)
	var financeAccountID uint
	require.NoError(t, db.Gorm.Raw("SELECT id FROM finance_accounts WHERE public_id = ?", "account-migration-v8").Scan(&financeAccountID).Error)
	require.NoError(t, db.Gorm.Exec("INSERT INTO finance_categories(public_id,book_id,name,kind,created_at) VALUES(?,?,?,?,?)", "category-migration-v8", bookID, "迁移分类", "expense", now).Error)
	var categoryID uint
	require.NoError(t, db.Gorm.Raw("SELECT id FROM finance_categories WHERE public_id = ?", "category-migration-v8").Scan(&categoryID).Error)
	require.NoError(t, db.Gorm.Exec("INSERT INTO finance_transactions(public_id,book_id,merchant,note,kind,status,amount_fen,source_account_id,category_id,version,occurred_at,created_by,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)", "transaction-migration-v8", bookID, "迁移流水", "", "expense", "confirmed", 1280, financeAccountID, categoryID, 1, now, accountID, now, now).Error)
	var transactionID uint
	require.NoError(t, db.Gorm.Raw("SELECT id FROM finance_transactions WHERE public_id = ?", "transaction-migration-v8").Scan(&transactionID).Error)
	require.NoError(t, db.Gorm.Exec("INSERT INTO finance_journal_entries(public_id,book_id,transaction_id,status,entry_type,created_at) VALUES(?,?,?,?,?,?)", "entry-migration-v8", bookID, transactionID, "posted", "original", now).Error)
	var entryID uint
	require.NoError(t, db.Gorm.Raw("SELECT id FROM finance_journal_entries WHERE public_id = ?", "entry-migration-v8").Scan(&entryID).Error)
	require.NoError(t, db.Gorm.Exec("INSERT INTO finance_journal_lines(entry_id,category_id,side,amount_fen,created_at) VALUES(?,?,?,?,?),(?,?,?,?,?)", entryID, categoryID, "debit", 1280, now, entryID, financeAccountID, "credit", 1280, now).Error)
	require.NoError(t, db.Gorm.Exec("UPDATE finance_transactions SET current_journal_entry_id = ? WHERE id = ?", entryID, transactionID).Error)
	require.NoError(t, db.Gorm.Exec("INSERT INTO finance_transaction_versions(transaction_id,version,snapshot_json,actor_id,reason,created_at) VALUES(?,?,?,?,?,?)", transactionID, 1, `{}`, accountID, "create", now).Error)
}

func assertRecognitionMigrationV9(t *testing.T, db *DB) {
	t.Helper()
	var draft struct {
		Kind                       string
		DestinationAccountPublicID string
		StatementPublicID          string
	}
	require.NoError(t, db.Gorm.Table("finance_ingestion_drafts").Select("kind,destination_account_public_id,statement_public_id").Where("merchant = ?", "旧识别草稿").Scan(&draft).Error)
	require.Equal(t, "expense", draft.Kind)
	require.Empty(t, draft.DestinationAccountPublicID)
	require.Empty(t, draft.StatementPublicID)
	var emptyJob struct {
		Status       string
		ErrorCode    string
		ErrorMessage string
	}
	require.NoError(t, db.Gorm.Table("finance_ingestion_jobs").Select("status,error_code,error_message").Where("kind = 'recognition' AND progress = 100").Where("NOT EXISTS (SELECT 1 FROM finance_ingestion_drafts WHERE finance_ingestion_drafts.job_id = finance_ingestion_jobs.id)").First(&emptyJob).Error)
	require.Equal(t, "failed", emptyJob.Status)
	require.Equal(t, "no_transaction_candidates", emptyJob.ErrorCode)
	require.Equal(t, "没有识别到可入账交易", emptyJob.ErrorMessage)
	var draftJobStatus string
	require.NoError(t, db.Gorm.Table("finance_ingestion_jobs AS jobs").Select("jobs.status").Joins("JOIN finance_ingestion_drafts AS drafts ON drafts.job_id = jobs.id").Where("drafts.merchant = ?", "旧识别草稿").Scan(&draftJobStatus).Error)
	require.Equal(t, "needs_review", draftJobStatus)
}

func assertSQLiteTransactionSurvivesRecognitionMigration(t *testing.T, db *DB) {
	t.Helper()
	var transaction struct {
		Kind                  string
		CurrentJournalEntryID uint
	}
	require.NoError(t, db.Gorm.Table("finance_transactions").Select("kind,current_journal_entry_id").Where("public_id = ?", "transaction-migration-v8").First(&transaction).Error)
	require.Equal(t, "expense", transaction.Kind)
	require.NotZero(t, transaction.CurrentJournalEntryID)
	var entryCount, versionCount, postingCount int64
	require.NoError(t, db.Gorm.Table("finance_journal_entries").Where("transaction_id = (SELECT id FROM finance_transactions WHERE public_id = ?)", "transaction-migration-v8").Count(&entryCount).Error)
	require.NoError(t, db.Gorm.Table("finance_transaction_versions").Where("transaction_id = (SELECT id FROM finance_transactions WHERE public_id = ?)", "transaction-migration-v8").Count(&versionCount).Error)
	require.NoError(t, db.Gorm.Table("finance_current_postings").Where("transaction_public_id = ?", "transaction-migration-v8").Count(&postingCount).Error)
	require.Equal(t, int64(1), entryCount)
	require.Equal(t, int64(1), versionCount)
	require.Equal(t, int64(2), postingCount)
	var foreignKeyViolations int64
	require.NoError(t, db.Gorm.Raw("SELECT COUNT(*) FROM pragma_foreign_key_check").Scan(&foreignKeyViolations).Error)
	require.Zero(t, foreignKeyViolations)
}

func TestSQLiteCoreMigrationStatus(t *testing.T) {
	tests := []struct {
		name             string
		setup            func(t *testing.T, db *DB)
		expectedCurrent  int64
		expectedLatestOK bool
	}{
		{name: "empty"},
		{name: "00001", setup: func(t *testing.T, db *DB) { migrateSQLiteToVersion(t, db, 1) }, expectedCurrent: 1},
		{name: "latest", setup: func(t *testing.T, db *DB) { require.NoError(t, db.Migrate(context.Background(), "up")) }, expectedLatestOK: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := openSQLiteTestDatabase(t)
			if tt.setup != nil {
				tt.setup(t, db)
			}

			expectedLatest, err := latestCoreMigrationVersion("sqlite")
			require.NoError(t, err)
			status, err := db.CoreMigrationStatus(context.Background())
			require.NoError(t, err)
			expectedCurrent := tt.expectedCurrent
			if tt.expectedLatestOK {
				expectedCurrent = expectedLatest
			}
			require.Equal(t, expectedCurrent, status.CurrentVersion)
			require.Equal(t, expectedLatest, status.LatestVersion)
			require.Equal(t, tt.expectedLatestOK, status.IsLatest)

			if tt.expectedLatestOK {
				require.NoError(t, db.Ready(context.Background()))
			} else {
				require.ErrorContains(t, db.Ready(context.Background()), "core migrations are not up to date")
			}

			if tt.name == "empty" {
				var tableCount int64
				require.NoError(t, db.Gorm.Raw("SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?", coreMigrationTable).Scan(&tableCount).Error)
				require.Zero(t, tableCount)
			}
		})
	}
}

func TestCoreMigrationStatusDoesNotChangeGooseTableName(t *testing.T) {
	previous := goose.TableName()
	goose.SetTableName("migration_status_test_table")
	t.Cleanup(func() { goose.SetTableName(previous) })

	db := openSQLiteTestDatabase(t)
	_, err := db.CoreMigrationStatus(context.Background())
	require.NoError(t, err)
	require.Equal(t, "migration_status_test_table", goose.TableName())
}

func TestSQLiteMigrationCreatesCurrentPostingView(t *testing.T) {
	db := openSQLiteTestDatabase(t)
	require.NoError(t, db.Migrate(context.Background(), "up"))
	var name string
	require.NoError(t, db.Gorm.Raw("SELECT name FROM sqlite_master WHERE type='view' AND name='finance_current_postings'").Scan(&name).Error)
	require.Equal(t, "finance_current_postings", name)
}

func TestSQLiteCoreMigrationUpgradesFromVersionTwo(t *testing.T) {
	db := openSQLiteTestDatabase(t)
	migrateSQLiteToVersion(t, db, 2)

	require.NoError(t, db.Migrate(context.Background(), "up"))
	status, err := db.CoreMigrationStatus(context.Background())
	require.NoError(t, err)
	require.True(t, status.IsLatest)
	require.Equal(t, status.LatestVersion, status.CurrentVersion)
	require.NoError(t, db.Ready(context.Background()))

	for _, table := range []string{
		"finance_ingestion_jobs",
		"finance_recurring_rules",
		"finance_privacy_preferences",
		"finance_export_tasks",
		"finance_import_job_states",
	} {
		var count int64
		require.NoError(t, db.Gorm.Raw("SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?", table).Scan(&count).Error)
		require.Equalf(t, int64(1), count, "expected migration to create %s", table)
	}
}

func TestSQLiteRecognitionMigrationBackfillsDraftsAndRepairsEmptyReviewJobs(t *testing.T) {
	db := openSQLiteTestDatabaseWithConnections(t, 4)
	migrateSQLiteToVersion(t, db, 8)
	seedRecognitionMigrationV8(t, db, false)

	require.NoError(t, db.Migrate(context.Background(), "up"))
	assertRecognitionMigrationV9(t, db)
	assertSQLiteTransactionSurvivesRecognitionMigration(t, db)
}

func TestSQLiteRecognitionQueueAndAccountMetadataMigration(t *testing.T) {
	db := openSQLiteTestDatabaseWithConnections(t, 4)
	migrateSQLiteToVersion(t, db, 8)
	seedRecognitionMigrationV8(t, db, false)
	migrateSQLiteToVersion(t, db, 10)

	require.NoError(t, db.Migrate(context.Background(), "up"))
	var recognitionJob struct{ Source string }
	require.NoError(t, db.Gorm.Table("finance_ingestion_jobs").Select("source").Where("kind = ?", "recognition").First(&recognitionJob).Error)
	require.Equal(t, "screenshot", recognitionJob.Source)
	var importJob struct{ Source string }
	require.NoError(t, db.Gorm.Table("finance_ingestion_jobs").Select("source").Where("kind = ?", "import").First(&importJob).Error)
	require.Empty(t, importJob.Source)
	var draft struct{ SuggestedCategoryName string }
	require.NoError(t, db.Gorm.Table("finance_ingestion_drafts").Select("suggested_category_name").First(&draft).Error)
	require.Empty(t, draft.SuggestedCategoryName)
	var account struct {
		LastFour           string
		RecognitionAliases string
	}
	require.NoError(t, db.Gorm.Table("finance_accounts").Select("last_four,recognition_aliases").First(&account).Error)
	require.Empty(t, account.LastFour)
	require.Equal(t, "[]", account.RecognitionAliases)
	require.NoError(t, db.Gorm.Table("finance_accounts").Where("id = (SELECT MIN(id) FROM finance_accounts)").Updates(map[string]any{"last_four": "1234", "recognition_aliases": `["工资卡"]`}).Error)
	require.Error(t, db.Gorm.Table("finance_accounts").Where("id = (SELECT MIN(id) FROM finance_accounts)").Update("last_four", "12ab").Error)
}

func TestPostgresCoreMigration(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_URL")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_URL is not configured")
	}
	db := openIsolatedPostgresTestDatabase(t, dsn)
	require.NoError(t, db.Migrate(context.Background(), "up"))
	expectedLatest, err := latestCoreMigrationVersion("postgres")
	require.NoError(t, err)
	status, err := db.CoreMigrationStatus(context.Background())
	require.NoError(t, err)
	require.Equal(t, expectedLatest, status.CurrentVersion)
	require.Equal(t, expectedLatest, status.LatestVersion)
	require.True(t, status.IsLatest)
	require.NoError(t, db.Ready(context.Background()))
	var view string
	require.NoError(t, db.Gorm.Raw("SELECT table_name FROM information_schema.views WHERE table_schema = current_schema() AND table_name = 'finance_current_postings'").Scan(&view).Error)
	require.Equal(t, "finance_current_postings", view)
}

func TestPostgresCoreMigrationUpgradesFromVersionTwo(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_URL")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_URL is not configured")
	}
	db := openIsolatedPostgresTestDatabase(t, dsn)
	migratePostgresToVersion(t, db, 2)

	require.NoError(t, db.Migrate(context.Background(), "up"))
	status, err := db.CoreMigrationStatus(context.Background())
	require.NoError(t, err)
	require.True(t, status.IsLatest)
	require.Equal(t, status.LatestVersion, status.CurrentVersion)
	require.NoError(t, db.Ready(context.Background()))
}

func TestPostgresRecognitionMigrationBackfillsDraftsAndRepairsEmptyReviewJobs(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_URL")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_URL is not configured")
	}
	db := openIsolatedPostgresTestDatabase(t, dsn)
	migratePostgresToVersion(t, db, 8)
	seedRecognitionMigrationV8(t, db, true)

	require.NoError(t, db.Migrate(context.Background(), "up"))
	assertRecognitionMigrationV9(t, db)
}

func TestPostgresRecognitionQueueAndAccountMetadataMigration(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_URL")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_URL is not configured")
	}
	db := openIsolatedPostgresTestDatabase(t, dsn)
	migratePostgresToVersion(t, db, 8)
	seedRecognitionMigrationV8(t, db, true)
	migratePostgresToVersion(t, db, 10)

	require.NoError(t, db.Migrate(context.Background(), "up"))
	var recognitionJob struct{ Source string }
	require.NoError(t, db.Gorm.Table("finance_ingestion_jobs").Select("source").Where("kind = ?", "recognition").First(&recognitionJob).Error)
	require.Equal(t, "screenshot", recognitionJob.Source)
	var importJob struct{ Source string }
	require.NoError(t, db.Gorm.Table("finance_ingestion_jobs").Select("source").Where("kind = ?", "import").First(&importJob).Error)
	require.Empty(t, importJob.Source)

	var book struct{ ID uint }
	require.NoError(t, db.Gorm.Table("finance_books").Select("id").First(&book).Error)
	now := time.Date(2026, 8, 12, 10, 0, 0, 0, time.UTC)
	require.NoError(t, db.Gorm.Exec("INSERT INTO finance_accounts(public_id,book_id,name,type,institution,opening_balance_fen,include_in_net_worth,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?)", "00000000-0000-7000-8000-000000000007", book.ID, "迁移账户", "debit", "", 0, true, now, now).Error)
	var account struct {
		LastFour           string
		RecognitionAliases string
	}
	require.NoError(t, db.Gorm.Table("finance_accounts").Select("last_four,recognition_aliases::text AS recognition_aliases").First(&account).Error)
	require.Empty(t, account.LastFour)
	require.Equal(t, "[]", account.RecognitionAliases)
	require.Error(t, db.Gorm.Table("finance_accounts").Where("public_id = ?", "00000000-0000-7000-8000-000000000007").Update("last_four", "12ab").Error)
}

func TestPostgresNotificationSubscriptionStateSupportsAuthorizationRequired(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_URL")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_URL is not configured")
	}
	db := openIsolatedPostgresTestDatabase(t, dsn)
	migratePostgresToVersion(t, db, 9)

	require.NoError(t, db.Migrate(context.Background(), "up"))
	var maximumLength int
	require.NoError(t, db.Gorm.Raw(`
		SELECT character_maximum_length
		FROM information_schema.columns
		WHERE table_schema = current_schema()
		  AND table_name = 'finance_notification_subscriptions'
		  AND column_name = 'state'
	`).Scan(&maximumLength).Error)
	require.Equal(t, 32, maximumLength)

	now := time.Date(2026, 8, 13, 12, 0, 0, 0, time.UTC)
	require.NoError(t, db.Gorm.Exec(
		"INSERT INTO finance_users(public_id,display_name,status,created_at,updated_at) VALUES(?,?,?,?,?)",
		"00000000-0000-7000-8000-000000000010", "迁移用户", "pending", now, now,
	).Error)
	var accountID uint
	require.NoError(t, db.Gorm.Raw(
		"SELECT id FROM finance_users WHERE public_id = ?",
		"00000000-0000-7000-8000-000000000010",
	).Scan(&accountID).Error)
	require.NoError(t, db.Gorm.Exec(`
		INSERT INTO finance_notification_subscriptions
			(account_id,template_code,mode,state,available_grants,requires_authorization,created_at,updated_at)
		VALUES (?,?,?,?,?,?,?,?)
	`, accountID, "weekly_report", "one_time", "requires_authorization", 0, true, now, now).Error)
}

func TestRepaymentLinkMigration(t *testing.T) {
	t.Run("SQLite", func(t *testing.T) {
		db := openSQLiteTestDatabase(t)
		migrateSQLiteToVersion(t, db, 11)
		checkRepaymentMigration(t, db)
	})
	t.Run("Postgres", func(t *testing.T) {
		dsn := os.Getenv("TEST_POSTGRES_URL")
		if dsn == "" {
			t.Skip("TEST_POSTGRES_URL not configured")
		}
		db := openIsolatedPostgresTestDatabase(t, dsn)
		migratePostgresToVersion(t, db, 11)
		checkRepaymentMigration(t, db)
	})
}

func checkRepaymentMigration(t *testing.T, db *DB) {
	t.Helper()
	require.NoError(t, db.Migrate(t.Context(), "up"))
	var n int64
	require.NoError(t, db.Gorm.Table("finance_repayment_links").Count(&n).Error)
	require.Zero(t, n)
	require.NoError(t, db.Migrate(t.Context(), "down"))
	require.False(t, db.Gorm.Migrator().HasTable("finance_repayment_links"))
	require.NoError(t, db.Migrate(t.Context(), "up"))
	require.True(t, db.Gorm.Migrator().HasTable("finance_repayment_links"))

	// Use a private test schema so a regression in the guard can only drop fixture data.
	now := time.Now().UTC()
	require.NoError(t, db.Gorm.Exec("INSERT INTO finance_users(public_id,display_name,status,created_at,updated_at) VALUES(?,?,?,?,?)", "00000000-0000-7000-8000-000000000011", "用户", "active", now, now).Error)
	require.NoError(t, db.Gorm.Exec("INSERT INTO finance_books(public_id,owner_account_id,name,kind,timezone,currency,version,created_at,updated_at) SELECT ?,id,?,?,?,?,?,?,? FROM finance_users", "00000000-0000-7000-8000-000000000012", "账本", "personal", "Asia/Shanghai", "CNY", 1, now, now).Error)
	require.NoError(t, db.Gorm.Exec("INSERT INTO finance_accounts(public_id,book_id,name,type,opening_balance_fen,include_in_net_worth,created_at,updated_at) SELECT ?,id,?,?,?,?,?,? FROM finance_books", "00000000-0000-7000-8000-000000000013", "来源", "cash", 50000, true, now, now).Error)
	require.NoError(t, db.Gorm.Exec(`INSERT INTO finance_transactions(public_id,book_id,merchant,kind,status,amount_fen,source_account_id,occurred_at,created_by,created_at,updated_at)
		SELECT ?,a.book_id,'还款','repayment','confirmed',1000,a.id,?,b.owner_account_id,?,? FROM finance_accounts a JOIN finance_books b ON a.book_id=b.id`, "00000000-0000-7000-8000-000000000014", now, now, now).Error)
	require.NoError(t, db.Gorm.Exec("INSERT INTO finance_repayment_links(transaction_id,book_id,created_at) SELECT id,book_id,? FROM finance_transactions", now).Error)
	require.ErrorContains(t, db.Migrate(t.Context(), "down"), "finance_repayment_links")
	require.NoError(t, db.Gorm.Table("finance_repayment_links").Count(&n).Error)
	require.EqualValues(t, 1, n)
	require.NoError(t, db.Ready(t.Context()))
}
