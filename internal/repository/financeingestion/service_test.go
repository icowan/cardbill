package financeingestion

import (
	"context"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/icowan/cardbill/internal/repository/types"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestRepositoryJobLeaseAndStateTransitions(t *testing.T) {
	_, repository := newTestRepository(t)
	ctx := context.Background()
	now := time.Date(2026, 8, 5, 1, 0, 0, 0, time.UTC)
	job, err := repository.CreateJob(ctx, 1, "book-a", CreateJobInput{
		Kind:       types.FinanceIngestionJobKindRecognition,
		StorageKey: strings.Repeat("a", 64),
		SHA256:     strings.Repeat("b", 64),
	})
	require.NoError(t, err)
	require.Equal(t, types.FinanceIngestionJobStatusQueued, job.Status)
	require.Equal(t, 0, job.Progress)

	leased, err := repository.LeaseJobs(ctx, "worker-1", now, now.Add(time.Minute), 10)
	require.NoError(t, err)
	require.Len(t, leased, 1)
	require.Equal(t, types.FinanceIngestionJobStatusProcessing, leased[0].Status)
	require.Equal(t, 1, leased[0].Attempt)
	require.Equal(t, "worker-1", leased[0].LeaseOwner)
	require.NoError(t, repository.UpdateJobProgress(ctx, 1, "book-a", job.PublicID, "worker-1", 45, now.Add(10*time.Second)))
	require.NoError(t, repository.RenewJobLease(ctx, 1, "book-a", job.PublicID, "worker-1", now.Add(10*time.Second), now.Add(2*time.Minute)))

	reclaimed, err := repository.LeaseJobs(ctx, "worker-2", now.Add(2*time.Minute+time.Second), now.Add(3*time.Minute), 10)
	require.NoError(t, err)
	require.Len(t, reclaimed, 1)
	require.Equal(t, 2, reclaimed[0].Attempt)
	require.Equal(t, "worker-2", reclaimed[0].LeaseOwner)
	require.ErrorIs(t, repository.CompleteJob(ctx, 1, "book-a", job.PublicID, "worker-1", now.Add(2*time.Minute+2*time.Second)), ErrLeaseLost)
	require.NoError(t, repository.MarkJobNeedsReview(ctx, 1, "book-a", job.PublicID, "worker-2", now.Add(2*time.Minute+2*time.Second)))

	current, err := repository.GetJob(ctx, 1, "book-a", job.PublicID)
	require.NoError(t, err)
	require.Equal(t, types.FinanceIngestionJobStatusNeedsReview, current.Status)
	require.Equal(t, 100, current.Progress)
	require.NoError(t, repository.CompleteJob(ctx, 1, "book-a", job.PublicID, "", now.Add(2*time.Minute+3*time.Second)))
	current, err = repository.GetJob(ctx, 1, "book-a", job.PublicID)
	require.NoError(t, err)
	require.Equal(t, types.FinanceIngestionJobStatusCompleted, current.Status)
	require.ErrorIs(t, repository.CancelJob(ctx, 1, "book-a", job.PublicID, now.Add(2*time.Minute+4*time.Second)), ErrInvalidState)
	require.ErrorIs(t, repository.UpdateJobProgress(ctx, 1, "book-a", job.PublicID, "worker-2", 101, now), ErrValidation)

}

func TestRepositoryLeaseJobsByKindDoesNotStealImportAndDoesNotDuplicate(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "finance-ingestion.db")
	db, err := gorm.Open(sqlite.Open(dbPath+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"), &gorm.Config{})
	require.NoError(t, err)
	connection, err := db.DB()
	require.NoError(t, err)
	connection.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = connection.Close() })
	createTestBaseTables(t, db)
	require.NoError(t, db.AutoMigrate(&types.FinanceIngestionObject{}, &types.FinanceIngestionJob{}, &types.FinanceIngestionDraft{}))
	repository := New(db)
	importJob, err := repository.CreateJob(ctx, 1, "book-a", CreateJobInput{Kind: types.FinanceIngestionJobKindImport})
	require.NoError(t, err)
	recognitionJob, err := repository.CreateJob(ctx, 1, "book-a", CreateJobInput{Kind: types.FinanceIngestionJobKindRecognition})
	require.NoError(t, err)

	start := make(chan struct{})
	results := make(chan []types.FinanceIngestionJob, 2)
	errorsFound := make(chan error, 2)
	var group sync.WaitGroup
	for workerNumber := 1; workerNumber <= 2; workerNumber++ {
		group.Add(1)
		go func(workerNumber int) {
			defer group.Done()
			<-start
			jobs, leaseErr := repository.LeaseJobsByKind(ctx, types.FinanceIngestionJobKindRecognition, "recognition-worker-"+strconv.Itoa(workerNumber), time.Date(2026, 8, 5, 1, 0, 0, 0, time.UTC), time.Date(2026, 8, 5, 1, 1, 0, 0, time.UTC), 1)
			if leaseErr != nil {
				errorsFound <- leaseErr
				return
			}
			results <- jobs
		}(workerNumber)
	}
	close(start)
	group.Wait()
	close(results)
	close(errorsFound)
	for leaseErr := range errorsFound {
		require.NoError(t, leaseErr)
	}
	leased := make([]types.FinanceIngestionJob, 0, 1)
	for jobs := range results {
		leased = append(leased, jobs...)
	}
	require.Len(t, leased, 1)
	require.Equal(t, recognitionJob.PublicID, leased[0].PublicID)
	require.Equal(t, types.FinanceIngestionJobKindRecognition, leased[0].Kind)

	currentImport, err := repository.GetJob(ctx, 1, "book-a", importJob.PublicID)
	require.NoError(t, err)
	require.Equal(t, types.FinanceIngestionJobStatusQueued, currentImport.Status)
}

func TestRepositoryDraftVersionReferencesAndLedgerIsolation(t *testing.T) {
	_, repository := newTestRepository(t)
	ctx := context.Background()
	now := time.Now().UTC()
	job, err := repository.CreateJob(ctx, 1, "book-a", CreateJobInput{Kind: types.FinanceIngestionJobKindImport})
	require.NoError(t, err)
	_, err = repository.LeaseJobs(ctx, "worker-1", now, now.Add(time.Minute), 1)
	require.NoError(t, err)
	occurredAt := now.Add(-time.Hour)
	draftInput := DraftInput{
		Merchant:         "商户A",
		Note:             "导入候选",
		AmountFen:        1250,
		OccurredAt:       &occurredAt,
		AccountPublicID:  "account-a",
		CategoryPublicID: "category-a",
		ConfidenceBPS:    8750,
		Selected:         true,
	}
	draft, err := repository.CreateDraft(ctx, 1, "book-a", job.PublicID, "worker-1", draftInput)
	require.NoError(t, err)
	require.Equal(t, int64(1), draft.Version)

	updatedInput := draftInput
	updatedInput.Note = "已核对"
	updated, err := repository.UpdateDraft(ctx, 1, "book-a", draft.PublicID, 1, updatedInput)
	require.NoError(t, err)
	require.Equal(t, int64(2), updated.Version)
	require.Equal(t, "已核对", updated.Note)
	_, err = repository.UpdateDraft(ctx, 1, "book-a", draft.PublicID, 1, draftInput)
	require.ErrorIs(t, err, ErrConflict)

	_, err = repository.GetJob(ctx, 1, "book-b", job.PublicID)
	require.ErrorIs(t, err, ErrNotFound)
	_, err = repository.GetJob(ctx, 2, "book-a", job.PublicID)
	require.ErrorIs(t, err, ErrNotFound)
	_, err = repository.ListDrafts(ctx, 1, "book-b", job.PublicID)
	require.ErrorIs(t, err, ErrNotFound)

	bookBJob, err := repository.CreateJob(ctx, 1, "book-b", CreateJobInput{Kind: types.FinanceIngestionJobKindImport})
	require.NoError(t, err)
	_, err = repository.LeaseJobs(ctx, "worker-2", now, now.Add(time.Minute), 1)
	require.NoError(t, err)
	_, err = repository.CreateDraft(ctx, 1, "book-b", bookBJob.PublicID, "worker-2", draftInput)
	require.ErrorIs(t, err, ErrValidation)

	otherDraft, err := repository.GetDraft(ctx, 1, "book-a", draft.PublicID)
	require.NoError(t, err)
	require.Equal(t, updated.Version, otherDraft.Version)
}

func TestRepositoryCreateDraftFencesReclaimedLease(t *testing.T) {
	_, repository := newTestRepository(t)
	ctx := context.Background()
	job, err := repository.CreateJob(ctx, 1, "book-a", CreateJobInput{Kind: types.FinanceIngestionJobKindRecognition})
	require.NoError(t, err)

	firstNow := time.Now().UTC()
	leased, err := repository.LeaseJobs(ctx, "worker-1", firstNow, firstNow.Add(time.Millisecond), 1)
	require.NoError(t, err)
	require.Len(t, leased, 1)

	reclaimed, err := repository.LeaseJobs(ctx, "worker-2", firstNow.Add(2*time.Millisecond), firstNow.Add(time.Minute), 1)
	require.NoError(t, err)
	require.Len(t, reclaimed, 1)

	occurredAt := time.Now().UTC()
	_, err = repository.CreateDraft(ctx, 1, "book-a", job.PublicID, "worker-1", DraftInput{
		Merchant:        "旧 worker 草稿",
		AmountFen:       100,
		OccurredAt:      &occurredAt,
		AccountPublicID: "account-a",
		Selected:        true,
	})
	require.ErrorIs(t, err, ErrLeaseLost)

	drafts, err := repository.ListDrafts(ctx, 1, "book-a", job.PublicID)
	require.NoError(t, err)
	require.Empty(t, drafts)
}

func TestRepositoryObjectMetadataAndPermissions(t *testing.T) {
	_, repository := newTestRepository(t)
	ctx := context.Background()
	expires := time.Date(2026, 8, 6, 0, 0, 0, 0, time.UTC)
	object, err := repository.CreateObject(ctx, 1, "book-a", ObjectInput{
		StorageKey: strings.Repeat("c", 64),
		MIMEType:   "image/png",
		SizeBytes:  12,
		SHA256:     strings.Repeat("d", 64),
		ExpiresAt:  &expires,
	})
	require.NoError(t, err)
	require.Equal(t, "image/png", object.MIMEType)

	_, err = repository.GetObject(ctx, 1, "book-b", object.PublicID)
	require.ErrorIs(t, err, ErrNotFound)
	require.ErrorIs(t, repository.DeleteObject(ctx, 2, "book-a", object.PublicID), ErrForbidden)
	require.NoError(t, repository.DeleteObject(ctx, 1, "book-a", object.PublicID))
	_, err = repository.GetObject(ctx, 1, "book-a", object.PublicID)
	require.ErrorIs(t, err, ErrNotFound)

	_, err = repository.CreateObject(ctx, 1, "book-a", ObjectInput{StorageKey: "../escape", MIMEType: "image/png", SizeBytes: 1, SHA256: strings.Repeat("e", 64)})
	require.ErrorIs(t, err, ErrValidation)
}

func TestRepositoryExpiredObjectListingIsBoundedAndSkipsDeleted(t *testing.T) {
	_, repository := newTestRepository(t)
	ctx := context.Background()
	now := time.Date(2026, 8, 5, 4, 0, 0, 0, time.UTC)
	expired := now.Add(-time.Minute)
	future := now.Add(time.Minute)
	first, err := repository.CreateObject(ctx, 1, "book-a", ObjectInput{
		StorageKey: strings.Repeat("a", 64),
		MIMEType:   "text/plain",
		SizeBytes:  1,
		SHA256:     strings.Repeat("b", 64),
		ExpiresAt:  &expired,
	})
	require.NoError(t, err)
	second, err := repository.CreateObject(ctx, 1, "book-a", ObjectInput{
		StorageKey: strings.Repeat("c", 64),
		MIMEType:   "text/plain",
		SizeBytes:  1,
		SHA256:     strings.Repeat("d", 64),
		ExpiresAt:  &expired,
	})
	require.NoError(t, err)
	_, err = repository.CreateObject(ctx, 1, "book-a", ObjectInput{
		StorageKey: strings.Repeat("e", 64),
		MIMEType:   "text/plain",
		SizeBytes:  1,
		SHA256:     strings.Repeat("f", 64),
		ExpiresAt:  &future,
	})
	require.NoError(t, err)
	require.NoError(t, repository.DeleteObject(ctx, 1, "book-a", first.PublicID))

	listed, err := repository.ListExpiredObjects(ctx, now, 1)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	require.Equal(t, second.PublicID, listed[0].PublicID)
	_, err = repository.ListExpiredObjects(ctx, now, 0)
	require.ErrorIs(t, err, ErrValidation)
}

func newTestRepository(t *testing.T) (*gorm.DB, Repository) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared&_pragma=foreign_keys(1)"), &gorm.Config{})
	require.NoError(t, err)
	t.Cleanup(func() {
		sqlDB, dbErr := db.DB()
		if dbErr == nil {
			_ = sqlDB.Close()
		}
	})
	createTestBaseTables(t, db)
	require.NoError(t, db.AutoMigrate(&types.FinanceIngestionObject{}, &types.FinanceIngestionJob{}, &types.FinanceIngestionDraft{}))
	return db, New(db)
}

func createTestBaseTables(t *testing.T, db *gorm.DB) {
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
	for id, publicID := range map[uint]string{1: "book-a", 2: "book-b"} {
		require.NoError(t, db.Exec("INSERT INTO finance_books(id,public_id) VALUES (?,?)", id, publicID).Error)
	}
	require.NoError(t, db.Exec("INSERT INTO finance_book_members(public_id,book_id,account_id,role) VALUES ('member-a',1,1,'owner'),('member-a-viewer',1,2,'viewer'),('member-b',2,1,'owner')").Error)
	require.NoError(t, db.Exec("INSERT INTO finance_accounts(id,public_id,book_id) VALUES (1,'account-a',1),(2,'account-b',2)").Error)
	require.NoError(t, db.Exec("INSERT INTO finance_categories(id,public_id,book_id) VALUES (1,'category-a',1),(2,'category-b',2)").Error)
}
