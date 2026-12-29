package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"path"

	"github.com/pressly/goose/v3"
	goosedb "github.com/pressly/goose/v3/database"
)

const coreMigrationTable = "goose_db_version_core"

// CoreMigrationStatus describes the migration version recorded by the database and the newest
// version embedded in the application binary.
type CoreMigrationStatus struct {
	CurrentVersion int64
	LatestVersion  int64
	IsLatest       bool
}

// CoreMigrationStatus returns the current core migration status without creating or changing any
// database objects.
func (d *DB) CoreMigrationStatus(ctx context.Context) (CoreMigrationStatus, error) {
	sqlDB, err := d.Gorm.DB()
	if err != nil {
		return CoreMigrationStatus{}, err
	}

	latest, err := latestCoreMigrationVersion(d.Driver)
	if err != nil {
		return CoreMigrationStatus{}, err
	}
	current, err := currentCoreMigrationVersion(ctx, sqlDB, d.Driver)
	if err != nil {
		return CoreMigrationStatus{}, err
	}

	return CoreMigrationStatus{
		CurrentVersion: current,
		LatestVersion:  latest,
		IsLatest:       current == latest,
	}, nil
}

func latestCoreMigrationVersion(driver string) (int64, error) {
	_, dir, err := coreMigrationDialect(driver)
	if err != nil {
		return 0, err
	}
	entries, err := fs.ReadDir(migrationFS, dir)
	if err != nil {
		return 0, fmt.Errorf("read embedded core migrations: %w", err)
	}

	var latest int64
	for _, entry := range entries {
		if entry.IsDir() || path.Ext(entry.Name()) != ".sql" {
			continue
		}
		version, err := goose.NumericComponent(entry.Name())
		if err != nil {
			return 0, fmt.Errorf("parse embedded core migration %q: %w", entry.Name(), err)
		}
		if version > latest {
			latest = version
		}
	}
	if latest == 0 {
		return 0, errors.New("no embedded core migrations found")
	}
	return latest, nil
}

func currentCoreMigrationVersion(ctx context.Context, sqlDB *sql.DB, driver string) (int64, error) {
	dialect, _, err := coreMigrationDialect(driver)
	if err != nil {
		return 0, err
	}
	store, err := goosedb.NewStore(dialect, coreMigrationTable)
	if err != nil {
		return 0, fmt.Errorf("create core migration store: %w", err)
	}

	exists, err := coreMigrationTableExists(ctx, sqlDB, driver)
	if err != nil {
		return 0, err
	}
	if !exists {
		return 0, nil
	}

	version, err := store.GetLatestVersion(ctx, sqlDB)
	if errors.Is(err, goosedb.ErrVersionNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("read current core migration version: %w", err)
	}
	return version, nil
}

func coreMigrationTableExists(ctx context.Context, sqlDB *sql.DB, driver string) (bool, error) {
	var query string
	var arg any = coreMigrationTable
	switch driver {
	case "postgres":
		query = `SELECT EXISTS (
			SELECT 1
			FROM information_schema.tables
			WHERE table_schema = current_schema() AND table_name = $1
		)`
	case "sqlite":
		query = `SELECT EXISTS (
			SELECT 1
			FROM sqlite_master
			WHERE type = 'table' AND name = ?
		)`
	default:
		return false, fmt.Errorf("unsupported database driver %q", driver)
	}

	var exists bool
	if err := sqlDB.QueryRowContext(ctx, query, arg).Scan(&exists); err != nil {
		return false, fmt.Errorf("check core migration table: %w", err)
	}
	return exists, nil
}

func coreMigrationDialect(driver string) (goosedb.Dialect, string, error) {
	switch driver {
	case "postgres":
		return goosedb.DialectPostgres, "migrations/postgres", nil
	case "sqlite":
		return goosedb.DialectSQLite3, "migrations/sqlite", nil
	default:
		return "", "", fmt.Errorf("unsupported database driver %q", driver)
	}
}
