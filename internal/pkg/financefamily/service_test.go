package financefamily

import (
	"bytes"
	"context"
	"path/filepath"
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

type emptyMembersRepository struct {
	financecore.Repository
}

func (emptyMembersRepository) ListBookMembers(context.Context, uint, string) ([]financecore.BookMember, error) {
	return nil, nil
}

func familyTestRepository(t *testing.T) (financecore.Repository, uint, string) {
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
	user, err := repo.FindOrCreateDevUser(context.Background(), "family-test-user", "家庭测试用户")
	require.NoError(t, err)
	books, err := repo.ListBooks(context.Background(), user.ID)
	require.NoError(t, err)
	require.Len(t, books, 1)
	return repo, user.ID, books[0].PublicID
}

func TestListMembersReturnsOwnerAndActiveStatus(t *testing.T) {
	repo, accountID, bookID := familyTestRepository(t)
	result, err := NewService(repo).ListMembers(context.Background(), accountID, bookID)
	require.NoError(t, err)
	require.Len(t, result, 1)
	require.Equal(t, "owner", result[0].Role)
	require.Equal(t, "active", result[0].Status)
	require.NotEmpty(t, result[0].ID)
	require.NotEmpty(t, result[0].AccountID)
}

func TestListMembersReturnsNonNilEmptyResult(t *testing.T) {
	result, err := NewService(emptyMembersRepository{}).ListMembers(context.Background(), 1, "book")
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Empty(t, result)
}

func TestFamilyLoggingAndTracingDoNotRecordInvitationToken(t *testing.T) {
	repo, accountID, bookID := familyTestRepository(t)
	svc := NewService(repo)

	var output bytes.Buffer
	logged := NewLogging(log.NewLogfmtLogger(&output))(svc)
	_, _ = logged.ListMembers(context.Background(), accountID, bookID)
	_, _ = logged.PreviewInvitation(context.Background(), accountID, TokenRequest{Token: "openid-secret"})
	require.Contains(t, output.String(), "method=ListMembers")
	require.Contains(t, output.String(), "method=PreviewInvitation")
	require.Contains(t, output.String(), "accountId=")
	require.Contains(t, output.String(), "bookId=")
	require.NotContains(t, output.String(), "openid-secret")

	exporter := tracetest.NewInMemoryExporter()
	provider := trace.NewTracerProvider(trace.WithSyncer(exporter))
	traced := NewTracing(provider.Tracer("family-test"))(svc)
	_, _ = traced.ListMembers(context.Background(), accountID, bookID)
	_, _ = traced.PreviewInvitation(context.Background(), accountID, TokenRequest{Token: "openid-secret"})
	require.NoError(t, provider.ForceFlush(context.Background()))

	spans := exporter.GetSpans()
	require.Len(t, spans, 2)
	require.ElementsMatch(t, []string{"financefamily.ListMembers", "financefamily.PreviewInvitation"}, []string{spans[0].Name, spans[1].Name})
	require.NoError(t, provider.Shutdown(context.Background()))
}
