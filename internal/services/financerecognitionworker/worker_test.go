package financerecognitionworker

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/go-kit/log"
	"github.com/icowan/cardbill/internal/repository/financeingestion"
	"github.com/icowan/cardbill/internal/repository/types"
	recognitionservice "github.com/icowan/cardbill/internal/services/financerecognition"
	"github.com/icowan/cardbill/internal/services/financestorage"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestWorkerLeasesRecognitionOnlyAndPersistsCandidateKind(t *testing.T) {
	world := newRecognitionWorkerWorld(t)
	importJob, err := world.repository.CreateJob(context.Background(), 1, "book-a", financeingestion.CreateJobInput{Kind: types.FinanceIngestionJobKindImport})
	require.NoError(t, err)
	recognitionJob := createRecognitionWorkerJob(t, world, "微信支付：咖啡店 12.50 元")
	provider := &workerProvider{result: &recognitionservice.Result{Candidates: []recognitionservice.Candidate{{
		Kind:          string(types.FinanceTransactionKindRefund),
		Merchant:      "咖啡店",
		Note:          "早餐",
		AmountFen:     1250,
		OccurredAt:    time.Date(2026, 8, 5, 9, 30, 0, 0, time.UTC),
		ConfidenceBPS: 1800,
	}}}}
	worker := newRecognitionWorker(t, world, provider, recognitionservice.RetentionDeleteAfterProcessing, 3)

	processed, err := worker.RunOnce(context.Background())
	require.NoError(t, err)
	require.Equal(t, 1, processed)
	currentRecognition, err := world.repository.GetJob(context.Background(), 1, "book-a", recognitionJob.PublicID)
	require.NoError(t, err)
	require.Equal(t, types.FinanceIngestionJobStatusNeedsReview, currentRecognition.Status)
	currentImport, err := world.repository.GetJob(context.Background(), 1, "book-a", importJob.PublicID)
	require.NoError(t, err)
	require.Equal(t, types.FinanceIngestionJobStatusQueued, currentImport.Status)
	drafts, err := world.repository.ListDrafts(context.Background(), 1, "book-a", recognitionJob.PublicID)
	require.NoError(t, err)
	require.Len(t, drafts, 1)
	require.Equal(t, types.FinanceTransactionKindRefund, drafts[0].Kind)
	require.Equal(t, 1800, drafts[0].ConfidenceBPS)
	require.Empty(t, drafts[0].AccountPublicID)
	require.Empty(t, drafts[0].CategoryPublicID)
	_, err = world.storage.Open(context.Background(), 1, 1, recognitionJob.StorageKey)
	require.ErrorIs(t, err, financestorage.ErrObjectNotFound)
	require.Equal(t, int32(1), provider.calls.Load())
	require.Equal(t, "text/plain", provider.lastInput.MIMEType)
	require.Equal(t, "微信支付：咖啡店 12.50 元", provider.lastInput.Text)
}

func TestWorkerProcessesLeasedJobsConcurrently(t *testing.T) {
	world := newRecognitionWorkerWorld(t)
	first := createRecognitionWorkerJob(t, world, "第一笔消费通知")
	second := createRecognitionWorkerJob(t, world, "第二笔消费通知")
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	provider := &parallelWorkerProvider{started: started, release: release, result: validWorkerResult()}
	worker := newRecognitionWorker(t, world, provider, recognitionservice.RetentionDeleteAfterProcessing, 3, WithConcurrency(2))

	type runResult struct {
		processed int
		err       error
	}
	finished := make(chan runResult, 1)
	go func() {
		processed, err := worker.RunOnce(context.Background())
		finished <- runResult{processed: processed, err: err}
	}()
	require.Eventually(t, func() bool { return len(started) == 2 }, time.Second, 10*time.Millisecond)
	close(release)
	result := <-finished
	require.NoError(t, result.err)
	require.Equal(t, 2, result.processed)
	for _, job := range []*types.FinanceIngestionJob{first, second} {
		current, err := world.repository.GetJob(context.Background(), 1, "book-a", job.PublicID)
		require.NoError(t, err)
		require.Equal(t, types.FinanceIngestionJobStatusNeedsReview, current.Status)
	}
}

func TestWorkerTerminatesLeasedJobWhenWriteAccessIsRevoked(t *testing.T) {
	world := newRecognitionWorkerWorld(t)
	job := createRecognitionWorkerJob(t, world, "消费通知")
	revoked := &revokedWriteRecognitionRepository{Repository: world.repository}
	world.repository = revoked
	worker := newRecognitionWorker(t, world, &workerProvider{result: validWorkerResult()}, recognitionservice.RetentionDeleteAfterProcessing, 3)

	processed, err := worker.RunOnce(context.Background())
	require.NoError(t, err)
	require.Equal(t, 1, processed)
	current, err := world.repository.GetJob(context.Background(), 1, "book-a", job.PublicID)
	require.NoError(t, err)
	require.Equal(t, types.FinanceIngestionJobStatusFailed, current.Status)
	require.Equal(t, CodeAccessRevoked, current.ErrorCode)

	processed, err = worker.RunOnce(context.Background())
	require.NoError(t, err)
	require.Zero(t, processed)
}

func TestWorkerMapsSafeReferencesWithRulePrecedenceAndCategorySuggestionFallback(t *testing.T) {
	world := newRecognitionWorkerWorld(t)
	job := createRecognitionWorkerJob(t, world, "多笔消费通知")
	require.NoError(t, world.db.Exec("INSERT INTO finance_categories(id,public_id,book_id) VALUES (2,'category-income',1)").Error)
	now := time.Date(2026, 8, 17, 9, 30, 0, 0, time.UTC)
	provider := &workerProvider{result: &recognitionservice.Result{Candidates: []recognitionservice.Candidate{
		{Kind: "expense", Merchant: "规则商户", AmountFen: 100, OccurredAt: now, ConfidenceBPS: 9000, AccountRef: "account_1", CategoryRef: "category_2", SuggestedCategoryName: "模型建议"},
		{Kind: "expense", Merchant: "模型商户", AmountFen: 200, OccurredAt: now, ConfidenceBPS: 8000, AccountRef: "unknown", CategoryRef: "category_1"},
		{Kind: "refund", Merchant: "退款商户", AmountFen: 300, OccurredAt: now, ConfidenceBPS: 7000, SuggestedCategoryName: " 餐 饮 "},
		{Kind: "expense", Merchant: "新商户", AmountFen: 400, OccurredAt: now, ConfidenceBPS: 6000, SuggestedCategoryName: "宠物用品"},
		{Kind: "expense", Merchant: "陈旧规则模型分类", AmountFen: 450, OccurredAt: now, ConfidenceBPS: 8500, CategoryRef: "category_1"},
		{Kind: "expense", Merchant: "错类型规则建议", AmountFen: 475, OccurredAt: now, ConfidenceBPS: 8500, SuggestedCategoryName: "订阅服务"},
		{Kind: "income", Merchant: "工资", AmountFen: 500, OccurredAt: now, ConfidenceBPS: 9500, CategoryRef: "category_2", SuggestedCategoryName: "不应保留"},
	}}}
	resolver := workerReferenceResolver{
		catalog: ReferenceCatalog{
			Accounts:   []ReferenceAccount{{PublicID: "account-a", Name: "微信支付", Institution: "腾讯", Type: "wallet", LastFour: "1234", Aliases: []string{"零钱"}}},
			Categories: []ReferenceCategory{{PublicID: "category-a", Name: "餐饮", Kind: "expense"}, {PublicID: "category-income", Name: "工资", Kind: "income"}, {PublicID: "category-duplicate", Name: " 餐 饮 ", Kind: "expense"}},
		},
		matches: map[string]string{"规则商户": "category-a", "陈旧规则模型分类": "category-missing", "错类型规则建议": "category-income"},
	}
	worker := newRecognitionWorker(t, world, provider, recognitionservice.RetentionDeleteAfterProcessing, 3, WithReferenceResolver(resolver))

	processed, err := worker.RunOnce(context.Background())
	require.NoError(t, err)
	require.Equal(t, 1, processed)
	require.Len(t, provider.lastInput.References.Accounts, 1)
	require.Equal(t, "account_1", provider.lastInput.References.Accounts[0].Ref)
	require.Equal(t, "1234", provider.lastInput.References.Accounts[0].LastFour)
	require.Len(t, provider.lastInput.References.Categories, 3)

	drafts, err := world.repository.ListDrafts(context.Background(), 1, "book-a", job.PublicID)
	require.NoError(t, err)
	require.Len(t, drafts, 7)
	require.Equal(t, "account-a", drafts[0].AccountPublicID)
	require.Equal(t, "category-a", drafts[0].CategoryPublicID)
	require.Empty(t, drafts[0].SuggestedCategoryName)
	require.Empty(t, drafts[1].AccountPublicID)
	require.Equal(t, "category-a", drafts[1].CategoryPublicID)
	require.Equal(t, "category-a", drafts[2].CategoryPublicID)
	require.Empty(t, drafts[2].SuggestedCategoryName)
	require.Empty(t, drafts[3].CategoryPublicID)
	require.Equal(t, "宠物用品", drafts[3].SuggestedCategoryName)
	require.Equal(t, "category-a", drafts[4].CategoryPublicID)
	require.Empty(t, drafts[4].SuggestedCategoryName)
	require.Empty(t, drafts[5].CategoryPublicID)
	require.Equal(t, "订阅服务", drafts[5].SuggestedCategoryName)
	require.Equal(t, "category-income", drafts[6].CategoryPublicID)
	require.Empty(t, drafts[6].SuggestedCategoryName)
}

func TestBuildProviderReferencesCapsRequestContextWithoutDroppingRuleLookup(t *testing.T) {
	catalog := ReferenceCatalog{
		Accounts:   make([]ReferenceAccount, maxReferenceAccounts+1),
		Categories: make([]ReferenceCategory, maxReferenceCategories+1),
	}
	for i := range catalog.Accounts {
		catalog.Accounts[i] = ReferenceAccount{PublicID: fmt.Sprintf("account-%d", i), Name: fmt.Sprintf("账户%d", i), Type: "wallet"}
	}
	for i := range catalog.Categories {
		catalog.Categories[i] = ReferenceCategory{PublicID: fmt.Sprintf("category-%d", i), Name: fmt.Sprintf("分类%d", i), Kind: "expense"}
	}

	references, accountRefs, categoryRefs, categoriesByID, expenseCategoriesByName := buildProviderReferences(catalog)

	require.Len(t, references.Accounts, maxReferenceAccounts)
	require.Len(t, references.Categories, maxReferenceCategories)
	require.Len(t, accountRefs, maxReferenceAccounts)
	require.Len(t, categoryRefs, maxReferenceCategories)
	require.Len(t, categoriesByID, maxReferenceCategories+1)
	require.Equal(t, "category-200", expenseCategoriesByName[normalizeCategoryName("分类200")])
}

func TestWorkerRetentionKeepsSuccessfulSourceForThirtyDays(t *testing.T) {
	world := newRecognitionWorkerWorld(t)
	job := createRecognitionWorkerJob(t, world, "消费通知")
	provider := &workerProvider{result: validWorkerResult()}
	worker := newRecognitionWorker(t, world, provider, recognitionservice.RetentionKeep30Days, 3)

	_, err := worker.RunOnce(context.Background())
	require.NoError(t, err)
	file, err := world.storage.Open(context.Background(), 1, 1, job.StorageKey)
	require.NoError(t, err)
	_, err = io.ReadAll(file)
	require.NoError(t, err)
	require.NoError(t, file.Close())
}

func TestWorkerRetriesThenFailsWithStableErrorAndRunContinuesAfterLeaseError(t *testing.T) {
	world := newRecognitionWorkerWorld(t)
	job := createRecognitionWorkerJob(t, world, "消费通知")
	provider := &workerProvider{err: &recognitionservice.ProviderError{Code: recognitionservice.CodeProviderTimeout, Message: "识别服务请求超时", Retryable: true, Cause: context.DeadlineExceeded}}
	clock := &workerClock{now: time.Date(2026, 8, 5, 1, 0, 0, 0, time.UTC)}
	worker := newRecognitionWorker(t, world, provider, recognitionservice.RetentionDeleteAfterProcessing, 2, WithClock(clock.Now))

	_, err := worker.RunOnce(context.Background())
	require.NoError(t, err)
	first, err := world.repository.GetJob(context.Background(), 1, "book-a", job.PublicID)
	require.NoError(t, err)
	require.Equal(t, types.FinanceIngestionJobStatusQueued, first.Status)
	require.Equal(t, 1, first.Attempt)
	require.NotNil(t, first.NextAttemptAt)
	require.Equal(t, clock.now.Add(2*time.Second), first.NextAttemptAt.UTC())

	clock.Set(clock.now.Add(2 * time.Second))
	_, err = worker.RunOnce(context.Background())
	require.NoError(t, err)
	failed, err := world.repository.GetJob(context.Background(), 1, "book-a", job.PublicID)
	require.NoError(t, err)
	require.Equal(t, types.FinanceIngestionJobStatusFailed, failed.Status)
	require.Equal(t, recognitionservice.CodeProviderTimeout, failed.ErrorCode)
	_, err = world.storage.Open(context.Background(), 1, 1, job.StorageKey)
	require.ErrorIs(t, err, financestorage.ErrObjectNotFound)

	flakyRepository := &flakyLeaseRepository{Repository: world.repository}
	continuingWorker, err := New(flakyRepository, world.storage, &workerProvider{result: validWorkerResult()}, workerBookResolver{}, WithRetentionResolver(workerRetentionResolver{value: recognitionservice.RetentionDeleteAfterProcessing}), WithReferenceResolver(workerReferenceResolver{}), WithPollInterval(time.Millisecond), WithLogger(log.NewNopLogger()))
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(15 * time.Millisecond)
		cancel()
	}()
	require.ErrorIs(t, continuingWorker.Run(ctx), context.Canceled)
	require.GreaterOrEqual(t, flakyRepository.calls.Load(), int32(1))
}

func TestWorkerFailsEmptyCandidateResultWithoutReviewState(t *testing.T) {
	world := newRecognitionWorkerWorld(t)
	job := createRecognitionWorkerJob(t, world, "只是余额通知，没有交易")
	worker := newRecognitionWorker(t, world, &workerProvider{result: &recognitionservice.Result{Candidates: []recognitionservice.Candidate{}}}, recognitionservice.RetentionDeleteAfterProcessing, 5)

	processed, err := worker.RunOnce(context.Background())
	require.NoError(t, err)
	require.Equal(t, 1, processed)
	current, err := world.repository.GetJob(context.Background(), 1, "book-a", job.PublicID)
	require.NoError(t, err)
	require.Equal(t, types.FinanceIngestionJobStatusFailed, current.Status)
	require.Equal(t, recognitionservice.CodeNoTransactionCandidates, current.ErrorCode)
	drafts, err := world.repository.ListDrafts(context.Background(), 1, "book-a", job.PublicID)
	require.NoError(t, err)
	require.Empty(t, drafts)
}

func TestWorkerRetryLogContainsOperationalFieldsWithoutCredentialContent(t *testing.T) {
	world := newRecognitionWorkerWorld(t)
	const sourceSecret = "private-payment-message-4731"
	const providerSecret = "sensitive-provider-marker-9274"
	job := createRecognitionWorkerJob(t, world, sourceSecret)
	var output bytes.Buffer
	logger := log.NewLogfmtLogger(&output)
	provider := &workerProvider{err: &recognitionservice.ProviderError{Code: recognitionservice.CodeProviderUnavailable, Message: "识别服务请求失败", Retryable: true, HTTPStatus: 503, Cause: errors.New(providerSecret)}}
	worker := newRecognitionWorker(t, world, provider, recognitionservice.RetentionDeleteAfterProcessing, 5, WithLogger(logger), WithClock(func() time.Time { return time.Date(2026, 8, 12, 10, 0, 0, 0, time.UTC) }))

	processed, err := worker.RunOnce(context.Background())
	require.NoError(t, err)
	require.Equal(t, 1, processed)
	logs := output.String()
	require.Contains(t, logs, "jobId="+job.PublicID)
	require.Contains(t, logs, "action=retry")
	require.Contains(t, logs, "httpStatus=503")
	require.Contains(t, logs, "attempt=1")
	require.Contains(t, logs, "nextAttemptAt=")
	require.Contains(t, logs, "duration=")
	require.NotContains(t, logs, sourceSecret)
	require.NotContains(t, logs, providerSecret)
}

func TestWorkerRunStopsNormallyWhenContextIsCancelled(t *testing.T) {
	world := newRecognitionWorkerWorld(t)
	worker := newRecognitionWorker(t, world, &workerProvider{result: validWorkerResult()}, recognitionservice.RetentionDeleteAfterProcessing, 3)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := worker.RunOnce(ctx)
	require.ErrorIs(t, err, context.Canceled)
	require.ErrorIs(t, worker.Run(ctx), context.Canceled)
}

func TestRetryDelayUsesBoundedExponentialBackoff(t *testing.T) {
	tests := []struct {
		attempt int
		want    time.Duration
	}{
		{attempt: 1, want: 2 * time.Second},
		{attempt: 2, want: 4 * time.Second},
		{attempt: 3, want: 8 * time.Second},
		{attempt: 4, want: 16 * time.Second},
		{attempt: 5, want: 16 * time.Second},
	}
	for _, test := range tests {
		require.Equal(t, test.want, retryDelay(test.attempt))
	}
}

func TestWorkerRenewsLongRecognitionBeforeSecondWorkerCanReclaim(t *testing.T) {
	world := newRecognitionWorkerSQLiteWorld(t)
	job := createRecognitionWorkerJob(t, world, "消费通知")
	leaseDuration := 30 * time.Millisecond
	firstRepository := &observingRecognitionRepository{Repository: world.repository, renewed: make(chan struct{})}
	provider := &blockingRecognitionProvider{
		started:   make(chan struct{}),
		release:   make(chan struct{}),
		cancelled: make(chan struct{}),
		result:    validWorkerResult(),
	}
	first, err := New(firstRepository, world.storage, provider, workerBookResolver{},
		WithRetentionResolver(workerRetentionResolver{value: recognitionservice.RetentionDeleteAfterProcessing}),
		WithReferenceResolver(workerReferenceResolver{}),
		WithWorkerID("worker-1"), WithLeaseDuration(leaseDuration), WithPollInterval(time.Millisecond), WithMaxAttempts(3))
	require.NoError(t, err)
	secondProvider := &workerProvider{result: validWorkerResult()}
	second, err := New(world.repository, world.storage, secondProvider, workerBookResolver{},
		WithRetentionResolver(workerRetentionResolver{value: recognitionservice.RetentionDeleteAfterProcessing}),
		WithReferenceResolver(workerReferenceResolver{}),
		WithWorkerID("worker-2"), WithLeaseDuration(leaseDuration), WithPollInterval(time.Millisecond), WithMaxAttempts(3))
	require.NoError(t, err)

	firstResult := make(chan error, 1)
	go func() {
		_, runErr := first.RunOnce(context.Background())
		firstResult <- runErr
	}()
	select {
	case <-provider.started:
	case <-time.After(time.Second):
		t.Fatal("first worker did not start recognition")
	}
	select {
	case <-firstRepository.renewed:
	case <-time.After(time.Second):
		t.Fatal("first worker did not renew the lease")
	}
	time.Sleep(2 * leaseDuration)
	processed, err := second.RunOnce(context.Background())
	require.NoError(t, err)
	require.Equal(t, 0, processed)
	require.Equal(t, int32(0), secondProvider.calls.Load())

	close(provider.release)
	select {
	case err := <-firstResult:
		require.NoError(t, err)
	case <-time.After(time.Second):
		t.Fatal("first worker did not finish")
	}

	drafts, err := world.repository.ListDrafts(context.Background(), 1, "book-a", job.PublicID)
	require.NoError(t, err)
	require.Len(t, drafts, 1)
	current, err := world.repository.GetJob(context.Background(), 1, "book-a", job.PublicID)
	require.NoError(t, err)
	require.Equal(t, types.FinanceIngestionJobStatusNeedsReview, current.Status)

	renewals := firstRepository.renewals.Load()
	time.Sleep(2 * leaseDuration)
	require.Equal(t, renewals, firstRepository.renewals.Load())
}

func TestWorkerStopsRecognitionWritesWhenLeaseRenewalFails(t *testing.T) {
	world := newRecognitionWorkerSQLiteWorld(t)
	job := createRecognitionWorkerJob(t, world, "消费通知")
	leaseDuration := 30 * time.Millisecond
	repository := &failingRecognitionRepository{Repository: world.repository}
	provider := &blockingRecognitionProvider{
		started:   make(chan struct{}),
		release:   make(chan struct{}),
		cancelled: make(chan struct{}),
		result:    validWorkerResult(),
	}
	worker, err := New(repository, world.storage, provider, workerBookResolver{},
		WithRetentionResolver(workerRetentionResolver{value: recognitionservice.RetentionDeleteAfterProcessing}),
		WithReferenceResolver(workerReferenceResolver{}),
		WithWorkerID("worker-1"), WithLeaseDuration(leaseDuration), WithPollInterval(time.Millisecond), WithMaxAttempts(3))
	require.NoError(t, err)

	result := make(chan error, 1)
	go func() {
		_, runErr := worker.RunOnce(context.Background())
		result <- runErr
	}()
	select {
	case <-provider.started:
	case <-time.After(time.Second):
		t.Fatal("worker did not start recognition")
	}
	select {
	case <-provider.cancelled:
	case <-time.After(time.Second):
		t.Fatal("provider context was not cancelled")
	}
	select {
	case err := <-result:
		require.NoError(t, err)
	case <-time.After(time.Second):
		t.Fatal("worker did not stop after lease loss")
	}

	drafts, err := world.repository.ListDrafts(context.Background(), 1, "book-a", job.PublicID)
	require.NoError(t, err)
	require.Empty(t, drafts)
	renewals := repository.renewals.Load()
	time.Sleep(2 * leaseDuration)
	require.Equal(t, renewals, repository.renewals.Load())
}

func TestWorkerFailsLeasedJobWhenHeartbeatDetectsRevokedAccess(t *testing.T) {
	world := newRecognitionWorkerSQLiteWorld(t)
	job := createRecognitionWorkerJob(t, world, "消费通知")
	leaseDuration := 30 * time.Millisecond
	repository := &revokedHeartbeatRecognitionRepository{Repository: world.repository}
	provider := &blockingRecognitionProvider{
		started:   make(chan struct{}),
		release:   make(chan struct{}),
		cancelled: make(chan struct{}),
		result:    validWorkerResult(),
	}
	worker, err := New(repository, world.storage, provider, workerBookResolver{},
		WithRetentionResolver(workerRetentionResolver{value: recognitionservice.RetentionDeleteAfterProcessing}),
		WithReferenceResolver(workerReferenceResolver{}),
		WithWorkerID("worker-1"), WithLeaseDuration(leaseDuration), WithPollInterval(time.Millisecond), WithMaxAttempts(3))
	require.NoError(t, err)

	type runResult struct {
		processed int
		err       error
	}
	result := make(chan runResult, 1)
	go func() {
		processed, runErr := worker.RunOnce(context.Background())
		result <- runResult{processed: processed, err: runErr}
	}()
	select {
	case <-provider.started:
	case <-time.After(time.Second):
		t.Fatal("worker did not start recognition")
	}
	select {
	case <-provider.cancelled:
	case <-time.After(time.Second):
		t.Fatal("provider context was not cancelled")
	}
	select {
	case currentResult := <-result:
		require.NoError(t, currentResult.err)
		require.Equal(t, 1, currentResult.processed)
	case <-time.After(time.Second):
		t.Fatal("worker did not stop after access was revoked")
	}

	current, err := world.repository.GetJob(context.Background(), 1, "book-a", job.PublicID)
	require.NoError(t, err)
	require.Equal(t, types.FinanceIngestionJobStatusFailed, current.Status)
	require.Equal(t, CodeAccessRevoked, current.ErrorCode)
	processed, err := worker.RunOnce(context.Background())
	require.NoError(t, err)
	require.Zero(t, processed)
}

type recognitionWorkerWorld struct {
	db         *gorm.DB
	repository financeingestion.Repository
	storage    financestorage.Service
}

func newRecognitionWorkerWorld(t *testing.T) recognitionWorkerWorld {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared&_pragma=foreign_keys(1)"), &gorm.Config{})
	require.NoError(t, err)
	connection, err := db.DB()
	require.NoError(t, err)
	connection.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = connection.Close() })
	createWorkerBaseTables(t, db)
	require.NoError(t, db.AutoMigrate(&types.FinanceIngestionObject{}, &types.FinanceIngestionJob{}, &types.FinanceIngestionDraft{}))
	storage, err := financestorage.NewLocal(t.TempDir())
	require.NoError(t, err)
	return recognitionWorkerWorld{db: db, repository: financeingestion.New(db), storage: storage}
}

func newRecognitionWorkerSQLiteWorld(t *testing.T) recognitionWorkerWorld {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "finance-recognition-worker.db")
	db, err := gorm.Open(sqlite.Open(dbPath+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"), &gorm.Config{})
	require.NoError(t, err)
	connection, err := db.DB()
	require.NoError(t, err)
	connection.SetMaxOpenConns(4)
	t.Cleanup(func() { _ = connection.Close() })
	createWorkerBaseTables(t, db)
	require.NoError(t, db.AutoMigrate(&types.FinanceIngestionObject{}, &types.FinanceIngestionJob{}, &types.FinanceIngestionDraft{}))
	storage, err := financestorage.NewLocal(t.TempDir())
	require.NoError(t, err)
	return recognitionWorkerWorld{db: db, repository: financeingestion.New(db), storage: storage}
}

func createRecognitionWorkerJob(t *testing.T, world recognitionWorkerWorld, text string) *types.FinanceIngestionJob {
	t.Helper()
	object, err := world.storage.Write(context.Background(), 1, 1, "text/plain", strings.NewReader(text))
	require.NoError(t, err)
	_, err = world.repository.CreateObject(context.Background(), 1, "book-a", financeingestion.ObjectInput{StorageKey: object.Key, MIMEType: object.MIMEType, SizeBytes: object.Size, SHA256: object.SHA256})
	require.NoError(t, err)
	job, err := world.repository.CreateJob(context.Background(), 1, "book-a", financeingestion.CreateJobInput{Kind: types.FinanceIngestionJobKindRecognition, StorageKey: object.Key, SHA256: object.SHA256})
	require.NoError(t, err)
	return job
}

type workerProvider struct {
	result    *recognitionservice.Result
	err       error
	calls     atomic.Int32
	lastInput recognitionservice.Input
}

func (p *workerProvider) Recognize(_ context.Context, input recognitionservice.Input) (*recognitionservice.Result, error) {
	p.calls.Add(1)
	p.lastInput = input
	return p.result, p.err
}

type blockingRecognitionProvider struct {
	started    chan struct{}
	release    chan struct{}
	cancelled  chan struct{}
	startOnce  sync.Once
	cancelOnce sync.Once
	result     *recognitionservice.Result
}

func (p *blockingRecognitionProvider) Recognize(ctx context.Context, _ recognitionservice.Input) (*recognitionservice.Result, error) {
	p.startOnce.Do(func() { close(p.started) })
	select {
	case <-p.release:
		return p.result, nil
	case <-ctx.Done():
		p.cancelOnce.Do(func() { close(p.cancelled) })
		return nil, ctx.Err()
	}
}

type observingRecognitionRepository struct {
	financeingestion.Repository
	renewed  chan struct{}
	once     sync.Once
	renewals atomic.Int32
}

func (r *observingRecognitionRepository) RenewJobLease(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, now, leaseUntil time.Time) error {
	err := r.Repository.RenewJobLease(ctx, accountID, bookPublicID, publicID, workerID, now, leaseUntil)
	if err == nil {
		r.renewals.Add(1)
		r.once.Do(func() { close(r.renewed) })
	}
	return err
}

type failingRecognitionRepository struct {
	financeingestion.Repository
	renewals atomic.Int32
}

type revokedWriteRecognitionRepository struct {
	financeingestion.Repository
}

type revokedHeartbeatRecognitionRepository struct {
	financeingestion.Repository
}

func (r *revokedWriteRecognitionRepository) UpdateJobProgress(context.Context, uint, string, string, string, int, time.Time) error {
	return financeingestion.ErrForbidden
}

func (r *revokedHeartbeatRecognitionRepository) RenewJobLease(context.Context, uint, string, string, string, time.Time, time.Time) error {
	return financeingestion.ErrForbidden
}

func (r *failingRecognitionRepository) RenewJobLease(context.Context, uint, string, string, string, time.Time, time.Time) error {
	r.renewals.Add(1)
	return financeingestion.ErrLeaseLost
}

func newRecognitionWorker(t *testing.T, world recognitionWorkerWorld, provider recognitionservice.Provider, retention recognitionservice.RetentionPreference, maxAttempts int, options ...Option) *Worker {
	t.Helper()
	defaults := []Option{WithRetentionResolver(workerRetentionResolver{value: retention}), WithReferenceResolver(workerReferenceResolver{}), WithMaxAttempts(maxAttempts), WithWorkerID("recognition-test-worker"), WithPollInterval(time.Millisecond)}
	defaults = append(defaults, options...)
	worker, err := New(world.repository, world.storage, provider, workerBookResolver{}, defaults...)
	require.NoError(t, err)
	return worker
}

type workerBookResolver struct{}

func (workerBookResolver) ResolveBookPublicID(_ context.Context, accountID, bookID uint) (string, error) {
	if accountID != 1 || bookID != 1 {
		return "", errors.New("book not found")
	}
	return "book-a", nil
}

type workerRetentionResolver struct {
	value recognitionservice.RetentionPreference
}

type workerReferenceResolver struct {
	catalog ReferenceCatalog
	matches map[string]string
	err     error
}

func (r workerReferenceResolver) ResolveReferences(context.Context, uint, string) (ReferenceCatalog, error) {
	return r.catalog, r.err
}

func (r workerReferenceResolver) MatchMerchantCategory(_ context.Context, _ uint, _, merchant string) (string, error) {
	return r.matches[merchant], r.err
}

type parallelWorkerProvider struct {
	started chan<- struct{}
	release <-chan struct{}
	result  *recognitionservice.Result
}

func (p *parallelWorkerProvider) Recognize(ctx context.Context, _ recognitionservice.Input) (*recognitionservice.Result, error) {
	select {
	case p.started <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	select {
	case <-p.release:
		return p.result, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (r workerRetentionResolver) ResolveOriginalImageRetention(context.Context, uint) (recognitionservice.RetentionPreference, error) {
	return r.value, nil
}

type workerClock struct {
	now time.Time
}

func (c *workerClock) Now() time.Time    { return c.now }
func (c *workerClock) Set(now time.Time) { c.now = now }

type flakyLeaseRepository struct {
	financeingestion.Repository
	calls atomic.Int32
}

func (r *flakyLeaseRepository) LeaseJobsByKind(ctx context.Context, kind types.FinanceIngestionJobKind, workerID string, now, leaseUntil time.Time, limit int) ([]types.FinanceIngestionJob, error) {
	if r.calls.Add(1) == 1 {
		return nil, errors.New("transient lease failure")
	}
	return r.Repository.LeaseJobsByKind(ctx, kind, workerID, now, leaseUntil, limit)
}

func validWorkerResult() *recognitionservice.Result {
	return &recognitionservice.Result{Candidates: []recognitionservice.Candidate{{
		Kind:          string(types.FinanceTransactionKindExpense),
		Merchant:      "便利店",
		AmountFen:     1200,
		OccurredAt:    time.Date(2026, 8, 5, 9, 0, 0, 0, time.UTC),
		ConfidenceBPS: 9000,
	}}}
}

func createWorkerBaseTables(t *testing.T, db *gorm.DB) {
	t.Helper()
	statements := []string{
		"CREATE TABLE finance_users (id INTEGER PRIMARY KEY)",
		"CREATE TABLE finance_books (id INTEGER PRIMARY KEY, public_id TEXT NOT NULL UNIQUE)",
		"CREATE TABLE finance_transactions (public_id TEXT PRIMARY KEY, book_id INTEGER, kind TEXT, merchant TEXT, amount_fen INTEGER, occurred_at DATETIME, deleted_at DATETIME)",
		"CREATE TABLE finance_book_members (id INTEGER PRIMARY KEY AUTOINCREMENT, public_id TEXT NOT NULL, book_id INTEGER NOT NULL, account_id INTEGER NOT NULL, role TEXT NOT NULL)",
		"CREATE TABLE finance_accounts (id INTEGER PRIMARY KEY AUTOINCREMENT, public_id TEXT NOT NULL UNIQUE, book_id INTEGER NOT NULL)",
		"CREATE TABLE finance_categories (id INTEGER PRIMARY KEY AUTOINCREMENT, public_id TEXT NOT NULL UNIQUE, book_id INTEGER NOT NULL)",
	}
	for _, statement := range statements {
		require.NoError(t, db.Exec(statement).Error)
	}
	for _, accountID := range []uint{1, 2} {
		require.NoError(t, db.Exec("INSERT INTO finance_users(id) VALUES (?)", accountID).Error)
	}
	require.NoError(t, db.Exec("INSERT INTO finance_books(id,public_id) VALUES (1,'book-a')").Error)
	require.NoError(t, db.Exec("INSERT INTO finance_book_members(public_id,book_id,account_id,role) VALUES ('member-a',1,1,'owner'),('member-a-viewer',1,2,'viewer')").Error)
	require.NoError(t, db.Exec("INSERT INTO finance_accounts(id,public_id,book_id) VALUES (1,'account-a',1)").Error)
	require.NoError(t, db.Exec("INSERT INTO finance_categories(id,public_id,book_id) VALUES (1,'category-a',1)").Error)
}
