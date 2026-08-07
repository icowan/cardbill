package financeprivacy

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/icowan/cardbill/internal/platform/config"
	"github.com/icowan/cardbill/internal/platform/database"
	repository "github.com/icowan/cardbill/internal/repository/financeprivacy"
)

func TestServiceGetAndPutPersistUserPreferences(t *testing.T) {
	db, err := database.Open(context.Background(), config.Database{Driver: "sqlite", SQLitePath: filepath.Join(t.TempDir(), "finance.db"), MaxOpenConnections: 1, MaxIdleConnections: 1, ConnectionLifetime: time.Minute})
	require.NoError(t, err)
	require.NoError(t, db.Migrate(context.Background(), "up"))
	t.Cleanup(func() { require.NoError(t, db.SQLCloser()) })

	accountID := uint(1)
	require.NoError(t, db.Gorm.Exec("INSERT INTO finance_users(public_id,display_name,status,created_at,updated_at) VALUES(?,?,?,?,?)", "profile-user", "本人", "active", time.Now().UTC(), time.Now().UTC()).Error)
	var user struct{ ID uint }
	require.NoError(t, db.Gorm.Table("finance_users").Select("id").Where("public_id = ?", "profile-user").Scan(&user).Error)
	accountID = user.ID

	svc := NewService(repository.New(db.Gorm))
	initial, err := svc.Get(context.Background(), accountID)
	require.NoError(t, err)
	require.Equal(t, "delete_after_processing", initial.OriginalImageRetention)

	retention := "keep_30_days"
	analytics := true
	updated, err := svc.Update(context.Background(), accountID, UpdateRequest{OriginalImageRetention: &retention, AnalyticsConsent: &analytics})
	require.NoError(t, err)
	require.Equal(t, retention, updated.OriginalImageRetention)
	require.True(t, updated.AnalyticsConsent)
}
