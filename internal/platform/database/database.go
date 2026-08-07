package database

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/icowan/cardbill/internal/platform/config"
	"github.com/pressly/goose/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type DB struct {
	Gorm      *gorm.DB
	SQLCloser func() error
	Driver    string
}

var migrationMu sync.Mutex

func Open(ctx context.Context, cfg config.Database) (*DB, error) {
	var dialector gorm.Dialector
	if cfg.Driver == "postgres" {
		dsn := cfg.URL
		if parsed, err := url.Parse(dsn); err == nil {
			query := parsed.Query()
			query.Set("statement_timeout", strconv.FormatInt(cfg.StatementTimeout.Milliseconds(), 10))
			parsed.RawQuery = query.Encode()
			dsn = parsed.String()
		}
		dialector = postgres.Open(dsn)
	} else {
		if err := os.MkdirAll(filepath.Dir(cfg.SQLitePath), 0o755); err != nil {
			return nil, fmt.Errorf("create sqlite directory: %w", err)
		}
		dsn := cfg.SQLitePath + "?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
		dialector = sqlite.Open(dsn)
	}
	db, err := gorm.Open(dialector, &gorm.Config{SkipDefaultTransaction: true, PrepareStmt: true})
	if err != nil {
		return nil, fmt.Errorf("open mingzhang database: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConnections)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConnections)
	sqlDB.SetConnMaxLifetime(cfg.ConnectionLifetime)
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("ping mingzhang database: %w", err)
	}
	return &DB{Gorm: db, SQLCloser: sqlDB.Close, Driver: cfg.Driver}, nil
}

func (d *DB) Migrate(ctx context.Context, direction string) error {
	migrationMu.Lock()
	defer migrationMu.Unlock()
	sqlDB, err := d.Gorm.DB()
	if err != nil {
		return err
	}
	goose.SetBaseFS(migrationFS)
	dialect := "sqlite3"
	dir := "migrations/sqlite"
	if d.Driver == "postgres" {
		dialect, dir = "postgres", "migrations/postgres"
	}
	if err := goose.SetDialect(dialect); err != nil {
		return err
	}
	goose.SetTableName(coreMigrationTable)
	switch direction {
	case "up":
		return goose.UpContext(ctx, sqlDB, dir)
	case "down":
		return goose.DownContext(ctx, sqlDB, dir)
	case "status":
		return goose.StatusContext(ctx, sqlDB, dir)
	default:
		return fmt.Errorf("migration direction must be up, down, or status")
	}
}

func (d *DB) MigrateVector(ctx context.Context, direction string) error {
	if d.Driver != "postgres" {
		return fmt.Errorf("vector migrations require postgres")
	}
	migrationMu.Lock()
	defer migrationMu.Unlock()
	sqlDB, err := d.Gorm.DB()
	if err != nil {
		return err
	}
	goose.SetBaseFS(migrationFS)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	goose.SetTableName("goose_db_version_vector")
	switch direction {
	case "up":
		return goose.UpContext(ctx, sqlDB, "migrations/postgres-vector")
	case "down":
		return goose.DownContext(ctx, sqlDB, "migrations/postgres-vector")
	case "status":
		return goose.StatusContext(ctx, sqlDB, "migrations/postgres-vector")
	default:
		return fmt.Errorf("migration direction must be up, down, or status")
	}
}

func (d *DB) Ready(ctx context.Context) error {
	sqlDB, err := d.Gorm.DB()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		return err
	}
	status, err := d.CoreMigrationStatus(ctx)
	if err != nil {
		return err
	}
	if !status.IsLatest {
		return fmt.Errorf("core migrations are not up to date: current version %d, latest version %d", status.CurrentVersion, status.LatestVersion)
	}
	return nil
}

func (d *DB) VectorReady(ctx context.Context) error {
	if d.Driver != "postgres" {
		return fmt.Errorf("vector requires postgres")
	}
	var dimension int
	err := d.Gorm.WithContext(ctx).Raw("SELECT atttypmod FROM pg_attribute WHERE attrelid='finance_merchant_embeddings_v1'::regclass AND attname='embedding'").Scan(&dimension).Error
	if err != nil {
		return err
	}
	if dimension != 1536 {
		return fmt.Errorf("expected vector dimension 1536, got %d", dimension)
	}
	return nil
}
