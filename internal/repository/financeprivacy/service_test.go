package financeprivacy

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/icowan/cardbill/internal/platform/config"
	"github.com/icowan/cardbill/internal/platform/database"
	"github.com/icowan/cardbill/internal/repository/financecore"
	"github.com/icowan/cardbill/internal/repository/types"
)

func privacyTestDB(t *testing.T) (*database.DB, uint) {
	t.Helper()
	db, err := database.Open(context.Background(), config.Database{
		Driver:             "sqlite",
		SQLitePath:         filepath.Join(t.TempDir(), "finance.db"),
		MaxOpenConnections: 1,
		MaxIdleConnections: 1,
		ConnectionLifetime: time.Minute,
	})
	require.NoError(t, err)
	require.NoError(t, db.Migrate(context.Background(), "up"))
	t.Cleanup(func() { require.NoError(t, db.SQLCloser()) })

	core := financecore.New(db.Gorm)
	user, err := core.FindOrCreateDevUser(context.Background(), "privacy-test-user", "隐私测试用户")
	require.NoError(t, err)
	return db, user.ID
}

func TestGetCreatesIndependentDefaultPreference(t *testing.T) {
	db, accountID := privacyTestDB(t)
	repo := New(db.Gorm)

	preference, err := repo.Get(context.Background(), accountID)
	require.NoError(t, err)
	require.Equal(t, types.PrivacyOriginalImageRetentionDeleteAfterProcessing, preference.OriginalImageRetention)
	require.False(t, preference.AnalyticsConsent)

	var persisted types.FinancePrivacyPreference
	require.NoError(t, db.Gorm.Where("account_id = ?", accountID).First(&persisted).Error)
	require.Equal(t, preference.ID, persisted.ID)
}

func TestUpsertPersistsOnlyAllowedValuesAndDoesNotChangePrivacyConsent(t *testing.T) {
	db, accountID := privacyTestDB(t)
	core := financecore.New(db.Gorm)
	consentedAt := time.Date(2026, 8, 5, 1, 2, 3, 0, time.UTC)
	_, err := core.UpdatePrivacyConsent(context.Background(), accountID, "policy-v1", consentedAt)
	require.NoError(t, err)

	repo := New(db.Gorm)
	preference, err := repo.Upsert(context.Background(), accountID, types.PrivacyOriginalImageRetentionKeep30Days, true)
	require.NoError(t, err)
	require.Equal(t, types.PrivacyOriginalImageRetentionKeep30Days, preference.OriginalImageRetention)
	require.True(t, preference.AnalyticsConsent)

	profile, err := core.GetUserProfile(context.Background(), accountID)
	require.NoError(t, err)
	require.Equal(t, "policy-v1", profile.PrivacyPolicyVersion)
	require.NotNil(t, profile.PrivacyConsentedAt)
	require.Equal(t, consentedAt, profile.PrivacyConsentedAt.UTC())

	_, err = repo.Upsert(context.Background(), accountID, "keep_forever", false)
	require.ErrorContains(t, err, "原图保留策略无效")
}
