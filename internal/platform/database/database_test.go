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
	t.Helper()
	db, err := Open(context.Background(), config.Database{Driver: "sqlite", SQLitePath: filepath.Join(t.TempDir(), "finance.db"), MaxOpenConnections: 1, MaxIdleConnections: 1, ConnectionLifetime: time.Minute})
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
