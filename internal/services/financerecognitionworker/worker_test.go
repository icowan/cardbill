package financerecognitionworker

import (
	"context"
	"errors"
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

func TestWorkerLeasesRecognitionOnlyWritesLowConfidenceAndDuplicateDrafts(t *testing.T) {
	world := newRecognitionWorkerWorld(t)
	importJob, err := world.repository.CreateJob(context.Background(), 1, "book-a", financeingestion.CreateJobInput{Kind: types.FinanceIngestionJobKindImport})
	require.NoError(t, err)
	recognitionJob := createRecognitionWorkerJob(t, world, "微信支付：咖啡店 12.50 元")
	duplicate := "existing-transaction"
	provider := &workerProvider{result: &recognitionservice.Result{Candidates: []recognitionservice.Candidate{{
		Merchant:         "咖啡店",
		Note:             "早餐",
		AmountFen:        1250,
		OccurredAt:       time.Date(2026, 8, 5, 9, 30, 0, 0, time.UTC),
		AccountPublicID:  "account-a",
		CategoryPublicID: "category-a",
		ConfidenceBPS:    1800,
		DuplicateOf:      &duplicate,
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
	require.Equal(t, 1800, drafts[0].ConfidenceBPS)
	require.Equal(t, &duplicate, drafts[0].DuplicateOf)
	_, err = world.storage.Open(context.Background(), 1, 1, recognitionJob.StorageKey)
	require.ErrorIs(t, err, financestorage.ErrObjectNotFound)
	require.Equal(t, int32(1), provider.calls.Load())
	require.Equal(t, "text/plain", provider.lastInput.MIMEType)
	require.Equal(t, "微信支付：咖啡店 12.50 元", provider.lastInput.Text)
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
	provider := &workerProvider{err: &recognitionservice.ProviderError{Code: recognitionservice.CodeProviderTimeout, Message: "识别服务请求超时", Retryable: true}}
	clock := &workerClock{now: time.Date(2026, 8, 5, 1, 0, 0, 0, time.UTC)}
	worker := newRecognitionWorker(t, world, provider, recognitionservice.RetentionDeleteAfterProcessing, 2, WithClock(clock.Now))

	_, err := worker.RunOnce(context.Background())
	require.NoError(t, err)
	first, err := world.repository.GetJob(context.Background(), 1, "book-a", job.PublicID)
	require.NoError(t, err)
	require.Equal(t, types.FinanceIngestionJobStatusProcessing, first.Status)
	require.Equal(t, 1, first.Attempt)

	clock.Set(clock.now.Add(defaultLeaseDuration + time.Second))
	_, err = worker.RunOnce(context.Background())
	require.NoError(t, err)
	failed, err := world.repository.GetJob(context.Background(), 1, "book-a", job.PublicID)
	require.NoError(t, err)
	require.Equal(t, types.FinanceIngestionJobStatusFailed, failed.Status)
	require.Equal(t, recognitionservice.CodeProviderTimeout, failed.ErrorCode)
	_, err = world.storage.Open(context.Background(), 1, 1, job.StorageKey)
	require.ErrorIs(t, err, financestorage.ErrObjectNotFound)

	flakyRepository := &flakyLeaseRepository{Repository: world.repository}
	continuingWorker, err := New(flakyRepository, world.storage, &workerProvider{result: validWorkerResult()}, workerBookResolver{}, WithRetentionResolver(workerRetentionResolver{value: recognitionservice.RetentionDeleteAfterProcessing}), WithPollInterval(time.Millisecond), WithLogger(log.NewNopLogger()))
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(15 * time.Millisecond)
		cancel()
	}()
	require.ErrorIs(t, continuingWorker.Run(ctx), context.Canceled)
	require.GreaterOrEqual(t, flakyRepository.calls.Load(), int32(1))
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
		WithWorkerID("worker-1"), WithLeaseDuration(leaseDuration), WithPollInterval(time.Millisecond), WithMaxAttempts(3))
	require.NoError(t, err)
	secondProvider := &workerProvider{result: validWorkerResult()}
	second, err := New(world.repository, world.storage, secondProvider, workerBookResolver{},
		WithRetentionResolver(workerRetentionResolver{value: recognitionservice.RetentionDeleteAfterProcessing}),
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

func (r *failingRecognitionRepository) RenewJobLease(context.Context, uint, string, string, string, time.Time, time.Time) error {
	r.renewals.Add(1)
	return financeingestion.ErrLeaseLost
}

func newRecognitionWorker(t *testing.T, world recognitionWorkerWorld, provider recognitionservice.Provider, retention recognitionservice.RetentionPreference, maxAttempts int, options ...Option) *Worker {
	t.Helper()
	options = append(options, WithRetentionResolver(workerRetentionResolver{value: retention}), WithMaxAttempts(maxAttempts), WithWorkerID("recognition-test-worker"), WithPollInterval(time.Millisecond))
	worker, err := New(world.repository, world.storage, provider, workerBookResolver{}, options...)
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
		Merchant:         "便利店",
		AmountFen:        1200,
		OccurredAt:       time.Date(2026, 8, 5, 9, 0, 0, 0, time.UTC),
		AccountPublicID:  "account-a",
		CategoryPublicID: "category-a",
		ConfidenceBPS:    9000,
	}}}
}

func createWorkerBaseTables(t *testing.T, db *gorm.DB) {
	t.Helper()
	statements := []string{
		"CREATE TABLE finance_users (id INTEGER PRIMARY KEY)",
		"CREATE TABLE finance_books (id INTEGER PRIMARY KEY, public_id TEXT NOT NULL UNIQUE)",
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
