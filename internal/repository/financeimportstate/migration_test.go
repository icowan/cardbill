package financeimportstate

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/icowan/cardbill/internal/platform/config"
	"github.com/icowan/cardbill/internal/platform/database"
	"github.com/stretchr/testify/require"
)

func TestSQLiteMigrationAddsCascadingImportJobForeignKey(t *testing.T) {
	db, err := database.Open(context.Background(), config.Database{
		Driver:             "sqlite",
		SQLitePath:         filepath.Join(t.TempDir(), "finance-import-migration.db"),
		MaxOpenConnections: 1,
		MaxIdleConnections: 1,
		ConnectionLifetime: time.Minute,
	})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.SQLCloser()) })
	require.NoError(t, db.Migrate(context.Background(), "up"))

	var foreignKeys []struct {
		Table    string `gorm:"column:table"`
		From     string `gorm:"column:from"`
		To       string `gorm:"column:to"`
		OnDelete string `gorm:"column:on_delete"`
	}
	require.NoError(t, db.Gorm.Raw("PRAGMA foreign_key_list(finance_import_job_states)").Scan(&foreignKeys).Error)
	var found bool
	for _, foreignKey := range foreignKeys {
		if foreignKey.Table == "finance_ingestion_jobs" && foreignKey.From == "job_public_id" && foreignKey.To == "public_id" && foreignKey.OnDelete == "CASCADE" {
			found = true
		}
	}
	require.True(t, found)
}
