package financeexport_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-kit/log"
	"github.com/stretchr/testify/require"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/icowan/cardbill/internal/mingzhang/model"
	"github.com/icowan/cardbill/internal/platform/config"
	"github.com/icowan/cardbill/internal/platform/database"
	"github.com/icowan/cardbill/internal/repository/financecore"
	repexport "github.com/icowan/cardbill/internal/repository/financeexport"
	"github.com/icowan/cardbill/internal/repository/types"
	"github.com/icowan/cardbill/internal/services/financeexportmaintenance"
	"github.com/icowan/cardbill/internal/services/financeexportstorage"
	"github.com/icowan/cardbill/internal/services/financeexportworker"
)

type exportFixture struct {
	db    *database.DB
	core  financecore.Repository
	repo  repexport.Repository
	ctx   context.Context
	owner *model.FinanceUser
	book  *model.FinanceBook
}

func newExportFixture(t *testing.T) *exportFixture {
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

	ctx := context.Background()
	core := financecore.New(db.Gorm)
	owner, err := core.FindOrCreateDevUser(ctx, "export-owner", "导出所有者")
	require.NoError(t, err)
	books, err := core.ListBooks(ctx, owner.ID)
	require.NoError(t, err)
	require.Len(t, books, 1)
	return &exportFixture{db: db, core: core, repo: repexport.New(db.Gorm), ctx: ctx, owner: owner, book: &books[0]}
}

func addMember(t *testing.T, fixture *exportFixture, accountID uint, role string) {
	t.Helper()
	now := time.Now().UTC()
	require.NoError(t, fixture.db.Gorm.Create(&model.FinanceBookMember{
		PublicID:  "member-" + role + "-" + time.Now().Format("150405.000000000"),
		BookID:    fixture.book.ID,
		AccountID: accountID,
		Role:      role,
		CreatedAt: now,
		UpdatedAt: now,
	}).Error)
}

func readyTask(t *testing.T, fixture *exportFixture, accountID uint, now time.Time) *types.FinanceExportTask {
	t.Helper()
	task, err := fixture.repo.Create(fixture.ctx, accountID, repexport.CreateInput{Scope: repexport.ScopeProfile}, now)
	require.NoError(t, err)
	require.NoError(t, fixture.repo.MarkReady(fixture.ctx, task.PublicID, "exports/"+task.PublicID+".zip", now.Add(time.Minute)))
	return task
}

func tokenHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func TestBookExportIsOwnerOnlyAndCreateDoesNotIssueToken(t *testing.T) {
	fixture := newExportFixture(t)
	ctx := fixture.ctx
	editor, err := fixture.core.FindOrCreateDevUser(ctx, "export-editor", "导出编辑者")
	require.NoError(t, err)
	viewer, err := fixture.core.FindOrCreateDevUser(ctx, "export-viewer", "导出查看者")
	require.NoError(t, err)
	addMember(t, fixture, editor.ID, "editor")
	addMember(t, fixture, viewer.ID, "viewer")

	now := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	task, err := fixture.repo.Create(ctx, fixture.owner.ID, repexport.CreateInput{Scope: repexport.ScopeBook, BookID: fixture.book.PublicID}, now)
	require.NoError(t, err)
	require.Equal(t, repexport.StatusPreparing, task.Status)
	require.NotNil(t, task.BookID)
	require.Empty(t, task.DownloadTokenHash)

	var persisted types.FinanceExportTask
	require.NoError(t, fixture.db.Gorm.Where("public_id = ?", task.PublicID).First(&persisted).Error)
	require.Empty(t, persisted.DownloadTokenHash)

	_, err = fixture.repo.Create(ctx, editor.ID, repexport.CreateInput{Scope: repexport.ScopeBook, BookID: fixture.book.PublicID}, now)
	require.ErrorContains(t, err, "所有者")
	_, err = fixture.repo.Create(ctx, viewer.ID, repexport.CreateInput{Scope: repexport.ScopeBook, BookID: fixture.book.PublicID}, now)
	require.ErrorContains(t, err, "所有者")

	snapshot, err := fixture.repo.BuildBook(ctx, fixture.owner.ID, fixture.book.PublicID)
	require.NoError(t, err)
	require.Equal(t, fixture.book.PublicID, snapshot.Book.ID)
}

func TestProfileExportContainsOnlyTheRequestingUser(t *testing.T) {
	fixture := newExportFixture(t)
	ctx := fixture.ctx
	other, err := fixture.core.FindOrCreateDevUser(ctx, "profile-other", "其他成员身份")
	require.NoError(t, err)
	profileNow := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	require.NoError(t, fixture.db.Gorm.Create(&model.FinanceUserProfile{
		AccountID:            fixture.owner.ID,
		PrivacyPolicyVersion: "policy-owner",
		PrimaryGoal:          "save-more",
		OnboardingPath:       "organizer",
		CreatedAt:            profileNow,
		UpdatedAt:            profileNow,
	}).Error)
	require.NoError(t, fixture.db.Gorm.Create(&types.FinancePrivacyPreference{
		AccountID:              fixture.owner.ID,
		OriginalImageRetention: types.PrivacyOriginalImageRetentionKeep30Days,
		AnalyticsConsent:       true,
		CreatedAt:              profileNow,
		UpdatedAt:              profileNow,
	}).Error)

	task, err := fixture.repo.Create(ctx, fixture.owner.ID, repexport.CreateInput{Scope: repexport.ScopeProfile}, profileNow)
	require.NoError(t, err)
	require.Nil(t, task.BookID)
	snapshot, err := fixture.repo.BuildProfile(ctx, fixture.owner.ID)
	require.NoError(t, err)
	require.Equal(t, repexport.ScopeProfile, snapshot.Scope)
	require.NotNil(t, snapshot.Profile)
	require.Nil(t, snapshot.Book)
	require.Equal(t, fixture.owner.PublicID, snapshot.Profile.ID)
	require.Equal(t, "policy-owner", snapshot.Profile.PrivacyPolicyVersion)
	require.Equal(t, types.PrivacyOriginalImageRetentionKeep30Days, snapshot.Profile.Preferences.OriginalImageRetention)
	require.True(t, snapshot.Profile.Preferences.AnalyticsConsent)

	encoded, err := json.Marshal(snapshot)
	require.NoError(t, err)
	require.NotContains(t, string(encoded), "其他成员身份")
	require.NotContains(t, string(encoded), "我的明账")
	require.NotEqual(t, other.ID, fixture.owner.ID)
}

func TestBookZipExcludesTokensSecretsInvitationsMembersUploadsAndRawImages(t *testing.T) {
	fixture := newExportFixture(t)
	ctx := fixture.ctx
	other, err := fixture.core.FindOrCreateDevUser(ctx, "zip-other", "other-member-identity-secret")
	require.NoError(t, err)
	addMember(t, fixture, other.ID, "viewer")
	account, err := fixture.core.CreateAccount(ctx, fixture.owner.ID, fixture.book.PublicID, financecore.AccountInput{Name: "owner-account", Type: "cash"})
	require.NoError(t, err)
	require.NotEmpty(t, account.ID)
	now := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	categories, err := fixture.core.ListCategories(ctx, fixture.owner.ID, fixture.book.PublicID)
	require.NoError(t, err)
	var expenseCategory model.FinanceCategory
	for _, category := range categories {
		if category.Kind == "expense" {
			expenseCategory = category
			break
		}
	}
	require.NotZero(t, expenseCategory.ID)
	merchantRule := &types.FinanceMerchantRule{
		PublicID: "merchant-rule-export",
		BookID:   fixture.book.ID, NormalizedMerchant: "export merchant", CategoryID: expenseCategory.ID, Priority: 2, Enabled: true,
		CreatedBy: fixture.owner.ID, CreatedAt: now, UpdatedAt: now,
	}
	require.NoError(t, fixture.db.Gorm.Create(merchantRule).Error)
	nextOccurrence := now.Add(24 * time.Hour)
	startDate := now.Add(-24 * time.Hour)
	recurringRule := &types.FinanceRecurringRule{
		PublicID: "recurring-rule-export", BookID: fixture.book.ID, Kind: "expense", Frequency: "daily", IntervalCount: 1,
		LocalTime: "09:00:00", Timezone: "UTC", Merchant: "Recurring export merchant", AmountFen: 1200,
		AccountID: account.InternalID, CategoryID: expenseCategory.ID, StartDate: startDate, Enabled: true,
		NextOccurrenceAt: &nextOccurrence, CreatedBy: fixture.owner.ID, CreatedAt: now, UpdatedAt: now,
	}
	require.NoError(t, fixture.db.Gorm.Create(recurringRule).Error)
	recurringOccurrence := &types.FinanceRecurringOccurrence{
		PublicID: "recurring-occurrence-export", BookID: fixture.book.ID, RuleID: recurringRule.ID, ScheduledAt: nextOccurrence,
		IdempotencyKey: "recurring-rule-export:" + nextOccurrence.Format(time.RFC3339Nano), Status: "pending", Version: 1,
		CreatedAt: now, UpdatedAt: now,
	}
	require.NoError(t, fixture.db.Gorm.Create(recurringOccurrence).Error)
	invitationSecret := "invitation-token-secret"
	refreshSecret := "refresh-token-secret"
	temporaryUploadSecret := "temporary-upload-secret"
	rawImageSecret := "raw-image-payload-secret"
	require.NoError(t, fixture.db.Gorm.Create(&model.FinanceBookInvitation{
		PublicID:  "invitation-public-id",
		BookID:    fixture.book.ID,
		TokenHash: invitationSecret,
		Role:      "viewer",
		Status:    "active",
		ExpiresAt: now.Add(time.Hour),
		CreatedAt: now,
	}).Error)
	require.NoError(t, fixture.db.Gorm.Create(&model.FinanceRefreshToken{
		UserID:     fixture.owner.ID,
		FamilyID:   "refresh-family",
		Generation: 1,
		TokenHash:  refreshSecret,
		Status:     "active",
		ExpiresAt:  now.Add(time.Hour),
		CreatedAt:  now,
	}).Error)
	require.NoError(t, fixture.db.Gorm.Exec("INSERT INTO finance_ingestion_objects(public_id,account_id,book_id,storage_key,mime_type,size_bytes,sha256,created_at) VALUES(?,?,?,?,?,?,?,?)", "upload-public-id", fixture.owner.ID, fixture.book.ID, temporaryUploadSecret, "image/jpeg", len(rawImageSecret), strings.Repeat("a", 64), now).Error)

	snapshot, err := fixture.repo.BuildBook(ctx, fixture.owner.ID, fixture.book.PublicID)
	require.NoError(t, err)
	require.Len(t, snapshot.Book.MerchantRules, 1)
	require.Len(t, snapshot.Book.RecurringRules, 1)
	require.Len(t, snapshot.Book.RecurringOccurrences, 1)
	archive, err := financeexportworker.BuildArchive(snapshot)
	require.NoError(t, err)
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	require.NoError(t, err)
	var contents bytes.Buffer
	files := make(map[string]string)
	for _, file := range reader.File {
		require.NotContains(t, file.Name, "token")
		require.NotContains(t, file.Name, "invitation")
		require.NotContains(t, file.Name, "member")
		require.NotContains(t, file.Name, "upload")
		require.NotContains(t, file.Name, "image")
		stream, err := file.Open()
		require.NoError(t, err)
		data, err := io.ReadAll(stream)
		require.NoError(t, err)
		require.NoError(t, stream.Close())
		files[file.Name] = string(data)
		contents.Write(data)
	}
	var manifest struct {
		FormatVersion int      `json:"formatVersion"`
		Files         []string `json:"files"`
	}
	require.NoError(t, json.Unmarshal([]byte(files["manifest.json"]), &manifest))
	require.Equal(t, financeexportworker.ArchiveFormatVersion, manifest.FormatVersion)
	for _, name := range []string{"merchant-rules.json", "merchant-rules.csv", "recurring-rules.json", "recurring-rules.csv", "recurring-occurrences.json", "recurring-occurrences.csv"} {
		require.Contains(t, files, name)
		require.Contains(t, manifest.Files, name)
	}
	output := contents.String()
	for _, secret := range []string{invitationSecret, refreshSecret, temporaryUploadSecret, rawImageSecret, "other-member-identity-secret"} {
		require.NotContains(t, output, secret)
	}
	require.Contains(t, output, "owner-account")
}

func TestDownloadTokenIsGeneratedAfterReadyStoredAsHashAndConsumedOnce(t *testing.T) {
	fixture := newExportFixture(t)
	ctx := fixture.ctx
	other, err := fixture.core.FindOrCreateDevUser(ctx, "token-other", "令牌其他用户")
	require.NoError(t, err)
	now := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	preparing, err := fixture.repo.Create(ctx, fixture.owner.ID, repexport.CreateInput{Scope: repexport.ScopeProfile}, now)
	require.NoError(t, err)
	_, err = fixture.repo.GenerateDownloadToken(ctx, fixture.owner.ID, preparing.PublicID, now)
	require.ErrorContains(t, err, "尚未就绪")
	task := readyTask(t, fixture, fixture.owner.ID, now)

	plainToken, err := fixture.repo.GenerateDownloadToken(ctx, fixture.owner.ID, task.PublicID, now)
	require.NoError(t, err)
	require.NotEmpty(t, plainToken)
	_, err = fixture.repo.GenerateDownloadToken(ctx, fixture.owner.ID, task.PublicID, now.Add(time.Second))
	require.ErrorContains(t, err, "已签发")
	var persisted types.FinanceExportTask
	require.NoError(t, fixture.db.Gorm.Where("public_id = ?", task.PublicID).First(&persisted).Error)
	require.Equal(t, tokenHash(plainToken), persisted.DownloadTokenHash)
	require.NotEqual(t, plainToken, persisted.DownloadTokenHash)

	_, err = fixture.repo.Get(ctx, other.ID, task.PublicID, now)
	require.ErrorContains(t, err, "无权访问")
	_, err = fixture.repo.ConsumeDownloadToken(ctx, other.ID, task.PublicID, persisted.DownloadTokenHash, now)
	require.ErrorContains(t, err, "无权访问")

	consumed, err := fixture.repo.ConsumeDownloadToken(ctx, fixture.owner.ID, task.PublicID, persisted.DownloadTokenHash, now.Add(2*time.Second))
	require.NoError(t, err)
	require.NotNil(t, consumed.DownloadTokenConsumedAt)
	_, err = fixture.repo.ConsumeDownloadToken(ctx, fixture.owner.ID, task.PublicID, persisted.DownloadTokenHash, now.Add(3*time.Second))
	require.ErrorContains(t, err, "已使用")
}

func TestConcurrentDownloadTokenRequestsAllowOnlyOneActiveToken(t *testing.T) {
	fixture := newExportFixture(t)
	now := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	task := readyTask(t, fixture, fixture.owner.ID, now)
	start := make(chan struct{})
	results := make(chan struct {
		token string
		err   error
	}, 2)
	var group sync.WaitGroup
	for i := 0; i < 2; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			token, err := fixture.repo.GenerateDownloadToken(fixture.ctx, fixture.owner.ID, task.PublicID, now)
			results <- struct {
				token string
				err   error
			}{token: token, err: err}
		}()
	}
	close(start)
	group.Wait()
	close(results)

	var successfulToken string
	var conflictCount int
	for result := range results {
		if result.err == nil {
			successfulToken = result.token
			continue
		}
		conflictCount++
		require.ErrorContains(t, result.err, "已签发")
	}
	require.NotEmpty(t, successfulToken)
	require.Equal(t, 1, conflictCount)
	var persisted types.FinanceExportTask
	require.NoError(t, fixture.db.Gorm.Where("public_id = ?", task.PublicID).First(&persisted).Error)
	require.Equal(t, tokenHash(successfulToken), persisted.DownloadTokenHash)
}

func TestExpiredStatusReadDoesNotWriteAndExpiredDownloadIsRejected(t *testing.T) {
	fixture := newExportFixture(t)
	now := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	task := readyTask(t, fixture, fixture.owner.ID, now)
	storage, err := financeexportstorage.NewLocal(t.TempDir())
	require.NoError(t, err)
	objectKey := "exports/" + task.PublicID + ".zip"
	require.NoError(t, storage.Put(fixture.ctx, objectKey, []byte("sensitive archive")))
	var before types.FinanceExportTask
	require.NoError(t, fixture.db.Gorm.Where("public_id = ?", task.PublicID).First(&before).Error)

	view, err := fixture.repo.Get(fixture.ctx, fixture.owner.ID, task.PublicID, now.Add(24*time.Hour))
	require.NoError(t, err)
	require.Equal(t, repexport.StatusExpired, view.Status)
	var after types.FinanceExportTask
	require.NoError(t, fixture.db.Gorm.Where("public_id = ?", task.PublicID).First(&after).Error)
	require.Equal(t, before.Status, after.Status)
	require.Equal(t, before.UpdatedAt, after.UpdatedAt)

	_, err = fixture.repo.GenerateDownloadToken(fixture.ctx, fixture.owner.ID, task.PublicID, now.Add(24*time.Hour))
	require.ErrorContains(t, err, "已过期")
	_, err = fixture.repo.ConsumeDownloadToken(fixture.ctx, fixture.owner.ID, task.PublicID, tokenHash("expired-token"), now.Add(24*time.Hour))
	require.ErrorContains(t, err, "已过期")

	cleaner, err := financeexportmaintenance.New(fixture.repo, storage, financeexportmaintenance.WithClock(func() time.Time { return now.Add(24 * time.Hour) }))
	require.NoError(t, err)
	processed, err := cleaner.RunOnce(fixture.ctx)
	require.NoError(t, err)
	require.Equal(t, 1, processed)
	require.NoError(t, fixture.db.Gorm.Where("public_id = ?", task.PublicID).First(&after).Error)
	require.Equal(t, repexport.StatusExpired, after.Status)
	require.Empty(t, after.ObjectKey)
	_, err = storage.Open(fixture.ctx, "exports/"+task.PublicID+".zip")
	require.ErrorIs(t, err, os.ErrNotExist)
	processed, err = cleaner.RunOnce(fixture.ctx)
	require.NoError(t, err)
	require.Zero(t, processed)
}

func TestListPreparingReturnsOnlyUnexpiredTasksInBoundedOrder(t *testing.T) {
	fixture := newExportFixture(t)
	now := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	first, err := fixture.repo.Create(fixture.ctx, fixture.owner.ID, repexport.CreateInput{Scope: repexport.ScopeProfile}, now.Add(-2*time.Hour))
	require.NoError(t, err)
	second, err := fixture.repo.Create(fixture.ctx, fixture.owner.ID, repexport.CreateInput{Scope: repexport.ScopeProfile}, now.Add(-time.Hour))
	require.NoError(t, err)
	ready, err := fixture.repo.Create(fixture.ctx, fixture.owner.ID, repexport.CreateInput{Scope: repexport.ScopeProfile}, now.Add(-3*time.Hour))
	require.NoError(t, err)
	require.NoError(t, fixture.repo.MarkReady(fixture.ctx, ready.PublicID, "exports/"+ready.PublicID+".zip", now.Add(-2*time.Hour)))
	failed, err := fixture.repo.Create(fixture.ctx, fixture.owner.ID, repexport.CreateInput{Scope: repexport.ScopeProfile}, now.Add(-4*time.Hour))
	require.NoError(t, err)
	require.NoError(t, fixture.repo.MarkFailed(fixture.ctx, failed.PublicID, "导出失败", now.Add(-3*time.Hour)))
	_, err = fixture.repo.Create(fixture.ctx, fixture.owner.ID, repexport.CreateInput{Scope: repexport.ScopeProfile}, now.Add(-25*time.Hour))
	require.NoError(t, err)

	tasks, err := fixture.repo.ListPreparing(fixture.ctx, now, 1)
	require.NoError(t, err)
	require.Len(t, tasks, 1)
	require.Equal(t, first.PublicID, tasks[0].PublicID)
	tasks, err = fixture.repo.ListPreparing(fixture.ctx, now, 100)
	require.NoError(t, err)
	require.Equal(t, []string{first.PublicID, second.PublicID}, []string{tasks[0].PublicID, tasks[1].PublicID})
	_, err = fixture.repo.ListPreparing(fixture.ctx, now, 0)
	require.ErrorContains(t, err, "1到100")
	_, err = fixture.repo.ListPreparing(fixture.ctx, now, 101)
	require.ErrorContains(t, err, "1到100")
}

func TestListPreparingPageWalksPastTheFirstHundredTasks(t *testing.T) {
	fixture := newExportFixture(t)
	now := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	for i := 0; i < 205; i++ {
		_, err := fixture.repo.Create(fixture.ctx, fixture.owner.ID, repexport.CreateInput{Scope: repexport.ScopeProfile}, now.Add(time.Duration(i)*time.Second))
		require.NoError(t, err)
	}

	cursor := repexport.PreparingCursor{}
	all := make([]types.FinanceExportTask, 0, 205)
	for {
		page, err := fixture.repo.ListPreparingPage(fixture.ctx, now, cursor, 100)
		require.NoError(t, err)
		all = append(all, page...)
		if len(page) < 100 {
			break
		}
		last := page[len(page)-1]
		cursor = repexport.PreparingCursor{CreatedAt: last.CreatedAt, ID: last.ID}
	}
	require.Len(t, all, 205)
	require.Equal(t, now, all[0].CreatedAt.UTC())
	require.Equal(t, now.Add(204*time.Second), all[len(all)-1].CreatedAt.UTC())
}

func TestListPreparingLoggingAndTracingDecorators(t *testing.T) {
	fixture := newExportFixture(t)
	now := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	_, err := fixture.repo.Create(fixture.ctx, fixture.owner.ID, repexport.CreateInput{Scope: repexport.ScopeProfile}, now)
	require.NoError(t, err)

	var output bytes.Buffer
	logged := repexport.NewLogging(log.NewLogfmtLogger(&output))(fixture.repo)
	tasks, err := logged.ListPreparing(fixture.ctx, now, 10)
	require.NoError(t, err)
	require.Len(t, tasks, 1)
	require.Contains(t, output.String(), "method=ListPreparing")
	require.Contains(t, output.String(), "limit=10")
	require.Contains(t, output.String(), "count=1")

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	traced := repexport.NewTracing(provider.Tracer("financeexport-test"))(fixture.repo)
	tasks, err = traced.ListPreparing(fixture.ctx, now, 10)
	require.NoError(t, err)
	require.Len(t, tasks, 1)
	require.NoError(t, provider.ForceFlush(fixture.ctx))
	spans := exporter.GetSpans()
	require.Len(t, spans, 1)
	require.Equal(t, "financeexport.repository.ListPreparing", spans[0].Name)
	require.NoError(t, provider.Shutdown(fixture.ctx))
}

func TestRunnerRecoversPreparingAndDoesNotRecoverReadyOrExpiredTasks(t *testing.T) {
	fixture := newExportFixture(t)
	now := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	preparing, err := fixture.repo.Create(fixture.ctx, fixture.owner.ID, repexport.CreateInput{Scope: repexport.ScopeProfile}, now)
	require.NoError(t, err)
	ready := readyTask(t, fixture, fixture.owner.ID, now)
	expired, err := fixture.repo.Create(fixture.ctx, fixture.owner.ID, repexport.CreateInput{Scope: repexport.ScopeProfile}, now.Add(-25*time.Hour))
	require.NoError(t, err)
	storage, err := financeexportstorage.NewLocal(t.TempDir())
	require.NoError(t, err)
	worker := financeexportworker.New(fixture.repo, storage, financeexportworker.WithClock(func() time.Time { return now }))
	runner, err := financeexportworker.NewRunner(fixture.ctx, worker, 10)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, runner.Close(context.Background())) })

	scheduled, err := runner.Recover(fixture.ctx, fixture.repo, now, 100)
	require.NoError(t, err)
	require.Equal(t, 1, scheduled)
	require.Eventually(t, func() bool {
		task, getErr := fixture.repo.Get(fixture.ctx, fixture.owner.ID, preparing.PublicID, now)
		return getErr == nil && task.Status == repexport.StatusReady
	}, 2*time.Second, 10*time.Millisecond)

	scheduled, err = runner.Recover(fixture.ctx, fixture.repo, now, 100)
	require.NoError(t, err)
	require.Zero(t, scheduled)
	var recovered types.FinanceExportTask
	require.NoError(t, fixture.db.Gorm.Where("public_id = ?", preparing.PublicID).First(&recovered).Error)
	require.Equal(t, repexport.StatusReady, recovered.Status)
	require.Empty(t, recovered.DownloadTokenHash)
	require.Nil(t, recovered.DownloadTokenConsumedAt)
	readyView, err := fixture.repo.Get(fixture.ctx, fixture.owner.ID, ready.PublicID, now)
	require.NoError(t, err)
	require.Equal(t, repexport.StatusReady, readyView.Status)
	expiredView, err := fixture.repo.Get(fixture.ctx, fixture.owner.ID, expired.PublicID, now)
	require.NoError(t, err)
	require.Equal(t, repexport.StatusExpired, expiredView.Status)
}
