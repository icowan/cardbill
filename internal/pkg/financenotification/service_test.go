package financenotification

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-kit/log"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/icowan/cardbill/internal/platform/config"
	"github.com/icowan/cardbill/internal/platform/database"
	"github.com/icowan/cardbill/internal/repository/financecore"
)

func notificationTestRepository(t *testing.T) (financecore.Repository, uint, string) {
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

	repo := financecore.New(db.Gorm)
	user, err := repo.FindOrCreateDevUser(context.Background(), "notification-test-user", "提醒测试用户")
	require.NoError(t, err)
	books, err := repo.ListBooks(context.Background(), user.ID)
	require.NoError(t, err)
	require.Len(t, books, 1)
	return repo, user.ID, books[0].PublicID
}

func TestGetNotificationPreferencesSkipsEmptyTemplateIDs(t *testing.T) {
	repo, accountID, bookID := notificationTestRepository(t)
	svc := NewService(repo, nil, nil, "", map[string]TemplateConfig{
		"weekly_report": {Mode: "one_time"},
		"card_due":      {Mode: "one_time"},
	})

	result, err := svc.Get(context.Background(), accountID, bookID)
	require.NoError(t, err)
	require.False(t, result.WeeklyReportReminder)
	require.False(t, result.CardDueReminder)
	require.Empty(t, result.Templates)
}

func TestGetNotificationPreferencesWithoutPreferenceRecordIsClosed(t *testing.T) {
	repo, accountID, bookID := notificationTestRepository(t)
	svc := NewService(repo, nil, nil, "", map[string]TemplateConfig{
		"weekly_report": {ID: "weekly-template", Mode: "one_time"},
		"card_due":      {ID: "card-template", Mode: "long_term"},
	})

	result, err := svc.Get(context.Background(), accountID, bookID)
	require.NoError(t, err)
	require.False(t, result.WeeklyReportReminder)
	require.False(t, result.CardDueReminder)
	require.Len(t, result.Templates, 2)
	require.True(t, result.Templates["weekly_report"].RequiresAuthorization)
	require.True(t, result.Templates["card_due"].RequiresAuthorization)
}

func TestGetNotificationPreferencesDisablesStoredPreferenceWithoutTemplate(t *testing.T) {
	repo, accountID, bookID := notificationTestRepository(t)
	_, err := repo.RecordNotificationSubscriptions(context.Background(), accountID, map[string]string{"weekly_report": "accept"}, map[string]string{"weekly_report": "one_time"})
	require.NoError(t, err)
	_, err = repo.UpdateNotificationPreferences(context.Background(), accountID, bookID, true, false)
	require.NoError(t, err)

	svc := NewService(repo, nil, nil, "", map[string]TemplateConfig{
		"weekly_report": {Mode: "one_time"},
	})
	result, err := svc.Get(context.Background(), accountID, bookID)
	require.NoError(t, err)
	require.False(t, result.WeeklyReportReminder)
	require.Empty(t, result.Templates)
}

func TestUpdateRejectsEnablingUnconfiguredTemplate(t *testing.T) {
	repo, accountID, bookID := notificationTestRepository(t)
	svc := NewService(repo, nil, nil, "", map[string]TemplateConfig{"weekly_report": {Mode: "one_time"}})
	enabled := true

	_, err := svc.Update(context.Background(), accountID, bookID, PreferencesRequest{WeeklyReportReminder: &enabled})
	require.ErrorContains(t, err, "每周提醒模板尚未配置")
}

func TestAuthorizeReturnsPersistedSubscriptionState(t *testing.T) {
	repo, accountID, bookID := notificationTestRepository(t)
	identity := "notification-test-user"
	require.NoError(t, repo.UpdateWechatIdentity(context.Background(), accountID, identity, "ciphertext", "v1"))
	_, err := repo.RecordNotificationSubscriptions(context.Background(), accountID, map[string]string{"card_due": "reject"}, map[string]string{"card_due": "one_time"})
	require.NoError(t, err)
	svc := NewService(repo, nil, nil, "", map[string]TemplateConfig{
		"weekly_report": {ID: "weekly-template", Mode: "one_time"},
		"card_due":      {Mode: "one_time"},
	})

	result, err := svc.Authorize(context.Background(), accountID, AuthorizeRequest{Decisions: map[string]string{"weekly_report": "accept"}})
	require.NoError(t, err)
	require.Len(t, result.Templates, 1)
	require.Equal(t, "weekly-template", result.Templates[0].TemplateID)
	require.Equal(t, "authorized", result.Templates[0].State)
	require.Equal(t, 1, result.Templates[0].AvailableGrants)
	require.False(t, result.Templates[0].RequiresAuthorization)

	persisted, err := repo.GetNotificationPreferences(context.Background(), accountID, bookID)
	require.NoError(t, err)
	require.Len(t, persisted.Subscriptions, 2)
	var weekly financecore.NotificationSubscription
	for _, subscription := range persisted.Subscriptions {
		if subscription.TemplateCode == "weekly_report" {
			weekly = subscription
		}
	}
	require.Equal(t, "authorized", weekly.State)
	require.Equal(t, 1, weekly.AvailableGrants)
}

func TestAuthorizeRejectsUnconfiguredTemplateBeforeIdentityUpdate(t *testing.T) {
	repo, accountID, _ := notificationTestRepository(t)
	svc := NewService(repo, nil, nil, "", map[string]TemplateConfig{
		"weekly_report": {Mode: "one_time"},
	})

	_, err := svc.Authorize(context.Background(), accountID, AuthorizeRequest{
		Code:      "openid-secret",
		Decisions: map[string]string{"weekly_report": "accept"},
	})
	require.ErrorContains(t, err, "订阅模板配置无效")
}

func TestNotificationLoggingAndTracingCoverServiceMethodsWithoutPayloads(t *testing.T) {
	repo, accountID, bookID := notificationTestRepository(t)
	svc := NewService(repo, nil, nil, "", nil)

	var output bytes.Buffer
	logged := NewLogging(log.NewLogfmtLogger(&output))(svc)
	_, _ = logged.Get(context.Background(), accountID, bookID)
	falseValue := false
	_, _ = logged.Update(context.Background(), accountID, bookID, PreferencesRequest{WeeklyReportReminder: &falseValue})
	_, _ = logged.Authorize(context.Background(), accountID, AuthorizeRequest{Code: "openid-secret", Decisions: map[string]string{"weekly_report": "accept"}})
	require.Contains(t, output.String(), "method=Get")
	require.Contains(t, output.String(), "method=Update")
	require.Contains(t, output.String(), "method=Authorize")
	require.Contains(t, output.String(), "accountId=")
	require.Contains(t, output.String(), "bookId=")
	require.NotContains(t, output.String(), "openid-secret")
	require.NotContains(t, output.String(), "weekly_report")
	require.NotContains(t, output.String(), "accept")

	exporter := tracetest.NewInMemoryExporter()
	provider := trace.NewTracerProvider(trace.WithSyncer(exporter))
	traced := NewTracing(provider.Tracer("notification-test"))(svc)
	_, _ = traced.Get(context.Background(), accountID, bookID)
	_, _ = traced.Update(context.Background(), accountID, bookID, PreferencesRequest{WeeklyReportReminder: &falseValue})
	_, _ = traced.Authorize(context.Background(), accountID, AuthorizeRequest{})
	require.NoError(t, provider.ForceFlush(context.Background()))

	spans := exporter.GetSpans()
	require.Len(t, spans, 3)
	spanNames := []string{spans[0].Name, spans[1].Name, spans[2].Name}
	require.ElementsMatch(t, []string{"financenotification.Get", "financenotification.Update", "financenotification.Authorize"}, spanNames)
	require.True(t, strings.Contains(output.String(), "service=financenotification"))
	require.NoError(t, provider.Shutdown(context.Background()))
}
