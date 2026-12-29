package financeimportworker

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/icowan/cardbill/internal/repository/financeingestion"
	"github.com/icowan/cardbill/internal/repository/types"
	financeimport "github.com/icowan/cardbill/internal/services/financeimport"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestWorkerLeasesOnlyImportKind(t *testing.T) {
	leaser := &strictLeaser{jobs: []types.FinanceIngestionJob{{PublicID: "import", Kind: types.FinanceIngestionJobKindImport}}}
	processor := &recordingProcessor{}
	worker := New(leaser, processor, testBookResolver{}, nil, "worker-1")
	require.NoError(t, worker.RunOnce(context.Background()))
	require.Equal(t, types.FinanceIngestionJobKindImport, leaser.kind)
	require.Equal(t, []string{"import"}, processor.ids())
}

func TestConcurrentWorkersDoNotProcessSameLease(t *testing.T) {
	leaser := &atomicLeaser{jobs: []types.FinanceIngestionJob{{PublicID: "job-1", AccountID: 1, BookID: 1, Kind: types.FinanceIngestionJobKindImport}}}
	processor := &recordingProcessor{}
	first := New(leaser, processor, testBookResolver{}, nil, "worker-1")
	second := New(leaser, processor, testBookResolver{}, nil, "worker-2")
	var group sync.WaitGroup
	group.Add(2)
	go func() { defer group.Done(); _ = first.RunOnce(context.Background()) }()
	go func() { defer group.Done(); _ = second.RunOnce(context.Background()) }()
	group.Wait()
	require.Equal(t, 1, processor.count("job-1"))
}

func TestRunSurvivesTransientLeaseError(t *testing.T) {
	leaser := &flakyLeaser{failures: 1}
	worker := New(leaser, &recordingProcessor{}, testBookResolver{}, nil, "worker-1", WithPollInterval(time.Millisecond))
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() { result <- worker.Run(ctx) }()
	time.Sleep(10 * time.Millisecond)
	cancel()
	select {
	case err := <-result:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(time.Second):
		t.Fatal("worker stopped waiting after transient error")
	}
	require.GreaterOrEqual(t, leaser.calls, 2)
}

func TestWorkerRetriesTransientProcessingErrorThenRecovers(t *testing.T) {
	job := types.FinanceIngestionJob{PublicID: "job-1", AccountID: 1, BookID: 1, Attempt: 1, Kind: types.FinanceIngestionJobKindImport}
	leaser := &strictLeaser{jobs: []types.FinanceIngestionJob{job}}
	processor := &failureRecordingProcessor{failures: 1}
	worker := New(leaser, processor, testBookResolver{}, nil, "worker-1", WithMaxAttempts(2))
	require.NoError(t, worker.RunOnce(context.Background()))
	require.Empty(t, processor.failed)

	job.Attempt = 2
	leaser.jobs = []types.FinanceIngestionJob{job}
	require.NoError(t, worker.RunOnce(context.Background()))
	require.Empty(t, processor.failed)
	require.Equal(t, 2, processor.processed)
}

func TestWorkerMarksPersistentProcessingErrorFailedAtMaxAttempts(t *testing.T) {
	job := types.FinanceIngestionJob{PublicID: "job-1", AccountID: 1, BookID: 1, Attempt: 2, Kind: types.FinanceIngestionJobKindImport}
	leaser := &strictLeaser{jobs: []types.FinanceIngestionJob{job}}
	processor := &failureRecordingProcessor{failures: 10}
	worker := New(leaser, processor, testBookResolver{}, nil, "worker-1", WithMaxAttempts(2))
	require.NoError(t, worker.RunOnce(context.Background()))
	require.Equal(t, []string{"job-1"}, processor.failed)

	job.Attempt = 3
	leaser.jobs = []types.FinanceIngestionJob{job}
	require.NoError(t, worker.RunOnce(context.Background()))
	require.Equal(t, []string{"job-1", "job-1"}, processor.failed)
}

func TestWorkerRenewsLongImportBeforeSecondWorkerCanReclaim(t *testing.T) {
	repository := newImportWorkerSQLiteRepository(t)
	job, err := repository.CreateJob(context.Background(), 1, "book-a", financeingestion.CreateJobInput{Kind: types.FinanceIngestionJobKindImport})
	require.NoError(t, err)

	leaseDuration := 30 * time.Millisecond
	firstLeaser := &observingImportLeaser{Repository: repository, renewed: make(chan struct{})}
	processor := &blockingDraftProcessor{
		repository: repository,
		started:    make(chan struct{}),
		release:    make(chan struct{}),
		cancelled:  make(chan struct{}),
	}
	first := New(firstLeaser, processor, sqliteImportBookResolver{}, nil, "worker-1", WithLeaseDuration(leaseDuration), WithBatchSize(1))
	secondProcessor := &recordingProcessor{}
	second := New(repository, secondProcessor, sqliteImportBookResolver{}, nil, "worker-2", WithLeaseDuration(leaseDuration), WithBatchSize(1))

	firstResult := make(chan error, 1)
	go func() { firstResult <- first.RunOnce(context.Background()) }()
	select {
	case <-processor.started:
	case <-time.After(time.Second):
		t.Fatal("first worker did not start processing")
	}
	select {
	case <-firstLeaser.renewed:
	case <-time.After(time.Second):
		t.Fatal("first worker did not renew the lease")
	}
	time.Sleep(2 * leaseDuration)
	require.NoError(t, second.RunOnce(context.Background()))
	require.Empty(t, secondProcessor.ids())

	close(processor.release)
	select {
	case err := <-firstResult:
		require.NoError(t, err)
	case <-time.After(time.Second):
		t.Fatal("first worker did not finish")
	}

	drafts, err := repository.ListDrafts(context.Background(), 1, "book-a", job.PublicID)
	require.NoError(t, err)
	require.Len(t, drafts, 1)
	current, err := repository.GetJob(context.Background(), 1, "book-a", job.PublicID)
	require.NoError(t, err)
	require.Equal(t, "worker-1", current.LeaseOwner)

	renewals := firstLeaser.renewals.Load()
	time.Sleep(2 * leaseDuration)
	require.Equal(t, renewals, firstLeaser.renewals.Load())
}

func TestWorkerStopsImportWritesWhenLeaseRenewalFails(t *testing.T) {
	repository := newImportWorkerSQLiteRepository(t)
	job, err := repository.CreateJob(context.Background(), 1, "book-a", financeingestion.CreateJobInput{Kind: types.FinanceIngestionJobKindImport})
	require.NoError(t, err)
	leaseDuration := 30 * time.Millisecond
	leaser := &failingImportLeaser{Repository: repository}
	processor := &blockingDraftProcessor{
		repository: repository,
		started:    make(chan struct{}),
		release:    make(chan struct{}),
		cancelled:  make(chan struct{}),
	}
	worker := New(leaser, processor, sqliteImportBookResolver{}, nil, "worker-1", WithLeaseDuration(leaseDuration), WithBatchSize(1))

	result := make(chan error, 1)
	go func() { result <- worker.RunOnce(context.Background()) }()
	select {
	case <-processor.started:
	case <-time.After(time.Second):
		t.Fatal("worker did not start import processing")
	}
	select {
	case <-processor.cancelled:
	case <-time.After(time.Second):
		t.Fatal("import processor context was not cancelled")
	}
	select {
	case err := <-result:
		require.NoError(t, err)
	case <-time.After(time.Second):
		t.Fatal("worker did not stop after lease loss")
	}

	drafts, err := repository.ListDrafts(context.Background(), 1, "book-a", job.PublicID)
	require.NoError(t, err)
	require.Empty(t, drafts)
	renewals := leaser.renewals.Load()
	time.Sleep(2 * leaseDuration)
	require.Equal(t, renewals, leaser.renewals.Load())
}

type strictLeaser struct {
	kind types.FinanceIngestionJobKind
	jobs []types.FinanceIngestionJob
}

func (l *strictLeaser) LeaseJobsByKind(_ context.Context, kind types.FinanceIngestionJobKind, _ string, _, _ time.Time, _ int) ([]types.FinanceIngestionJob, error) {
	l.kind = kind
	return l.jobs, nil
}

func (l *strictLeaser) RenewJobLease(context.Context, uint, string, string, string, time.Time, time.Time) error {
	return nil
}

type atomicLeaser struct {
	mu   sync.Mutex
	jobs []types.FinanceIngestionJob
}

func (l *atomicLeaser) LeaseJobsByKind(_ context.Context, kind types.FinanceIngestionJobKind, _ string, _, _ time.Time, _ int) ([]types.FinanceIngestionJob, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if kind != types.FinanceIngestionJobKindImport || len(l.jobs) == 0 {
		return nil, nil
	}
	jobs := append([]types.FinanceIngestionJob(nil), l.jobs...)
	l.jobs = nil
	return jobs, nil
}

func (l *atomicLeaser) RenewJobLease(context.Context, uint, string, string, string, time.Time, time.Time) error {
	return nil
}

type flakyLeaser struct {
	mu       sync.Mutex
	failures int
	calls    int
}

func (l *flakyLeaser) LeaseJobsByKind(context.Context, types.FinanceIngestionJobKind, string, time.Time, time.Time, int) ([]types.FinanceIngestionJob, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.calls++
	if l.failures > 0 {
		l.failures--
		return nil, errors.New("transient lease failure")
	}
	return nil, nil
}

func (l *flakyLeaser) RenewJobLease(context.Context, uint, string, string, string, time.Time, time.Time) error {
	return nil
}

type recordingProcessor struct {
	mu   sync.Mutex
	seen []string
}

func (p *recordingProcessor) FailLeasedJob(context.Context, types.FinanceIngestionJob, financeimport.BookSettings, string, string, string) error {
	return nil
}

type failureRecordingProcessor struct {
	failures  int
	processed int
	failed    []string
}

func (p *failureRecordingProcessor) ProcessLeasedJob(_ context.Context, job types.FinanceIngestionJob, _ financeimport.BookSettings, _ string) error {
	p.processed++
	if p.failures > 0 {
		p.failures--
		return errors.New("temporary state failure")
	}
	return nil
}

func (p *failureRecordingProcessor) FailLeasedJob(_ context.Context, job types.FinanceIngestionJob, _ financeimport.BookSettings, _ string, _, _ string) error {
	p.failed = append(p.failed, job.PublicID)
	return nil
}

func (p *recordingProcessor) ProcessLeasedJob(_ context.Context, job types.FinanceIngestionJob, _ financeimport.BookSettings, _ string) error {
	p.mu.Lock()
	p.seen = append(p.seen, job.PublicID)
	p.mu.Unlock()
	return nil
}

func (p *recordingProcessor) ids() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.seen...)
}

func (p *recordingProcessor) count(id string) int {
	count := 0
	for _, seen := range p.ids() {
		if seen == id {
			count++
		}
	}
	return count
}

type testBookResolver struct{}

func (testBookResolver) ResolveInternal(context.Context, uint, uint) (financeimport.BookSettings, error) {
	return financeimport.BookSettings{InternalID: 1, PublicID: "book-1", Timezone: "UTC", Currency: "CNY"}, nil
}

func (testBookResolver) ResolvePublicID(context.Context, uint, uint) (string, error) {
	return "book-1", nil
}

type sqliteImportBookResolver struct{}

func (sqliteImportBookResolver) ResolveInternal(context.Context, uint, uint) (financeimport.BookSettings, error) {
	return financeimport.BookSettings{InternalID: 1, PublicID: "book-a", Timezone: "UTC", Currency: "CNY"}, nil
}

func (sqliteImportBookResolver) ResolvePublicID(context.Context, uint, uint) (string, error) {
	return "book-a", nil
}

type observingImportLeaser struct {
	financeingestion.Repository
	renewed  chan struct{}
	once     sync.Once
	renewals atomic.Int32
}

func (l *observingImportLeaser) RenewJobLease(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, now, leaseUntil time.Time) error {
	err := l.Repository.RenewJobLease(ctx, accountID, bookPublicID, publicID, workerID, now, leaseUntil)
	if err == nil {
		l.renewals.Add(1)
		l.once.Do(func() { close(l.renewed) })
	}
	return err
}

type failingImportLeaser struct {
	financeingestion.Repository
	renewals atomic.Int32
}

func (l *failingImportLeaser) RenewJobLease(context.Context, uint, string, string, string, time.Time, time.Time) error {
	l.renewals.Add(1)
	return financeingestion.ErrLeaseLost
}

type blockingDraftProcessor struct {
	repository financeingestion.Repository
	started    chan struct{}
	release    chan struct{}
	cancelled  chan struct{}
	startOnce  sync.Once
	cancelOnce sync.Once
}

func (p *blockingDraftProcessor) ProcessLeasedJob(ctx context.Context, job types.FinanceIngestionJob, book financeimport.BookSettings, workerID string) error {
	p.startOnce.Do(func() { close(p.started) })
	select {
	case <-p.release:
	case <-ctx.Done():
		p.cancelOnce.Do(func() { close(p.cancelled) })
		return ctx.Err()
	}
	occurredAt := time.Now().UTC()
	_, err := p.repository.CreateDraft(ctx, job.AccountID, book.PublicID, job.PublicID, workerID, financeingestion.DraftInput{
		Kind:            types.FinanceTransactionKindExpense,
		Merchant:        "导入商户",
		AmountFen:       100,
		OccurredAt:      &occurredAt,
		AccountPublicID: "account-a",
		Selected:        true,
	})
	return err
}

func (p *blockingDraftProcessor) FailLeasedJob(context.Context, types.FinanceIngestionJob, financeimport.BookSettings, string, string, string) error {
	return nil
}

func newImportWorkerSQLiteRepository(t *testing.T) financeingestion.Repository {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "finance-import-worker.db")
	db, err := gorm.Open(sqlite.Open(dbPath+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"), &gorm.Config{})
	require.NoError(t, err)
	connection, err := db.DB()
	require.NoError(t, err)
	connection.SetMaxOpenConns(4)
	t.Cleanup(func() { _ = connection.Close() })
	createImportWorkerBaseTables(t, db)
	require.NoError(t, db.AutoMigrate(&types.FinanceIngestionObject{}, &types.FinanceIngestionJob{}, &types.FinanceIngestionDraft{}))
	return financeingestion.New(db)
}

func createImportWorkerBaseTables(t *testing.T, db *gorm.DB) {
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
	require.NoError(t, db.Exec("INSERT INTO finance_users(id) VALUES (1)").Error)
	require.NoError(t, db.Exec("INSERT INTO finance_books(id,public_id) VALUES (1,'book-a')").Error)
	require.NoError(t, db.Exec("INSERT INTO finance_book_members(public_id,book_id,account_id,role) VALUES ('member-a',1,1,'owner')").Error)
	require.NoError(t, db.Exec("INSERT INTO finance_accounts(id,public_id,book_id) VALUES (1,'account-a',1)").Error)
	require.NoError(t, db.Exec("INSERT INTO finance_categories(id,public_id,book_id) VALUES (1,'category-a',1)").Error)
}
