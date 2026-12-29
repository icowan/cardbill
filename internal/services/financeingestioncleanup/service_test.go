package financeingestioncleanup

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/go-kit/log"
	"github.com/icowan/cardbill/internal/repository/financeingestion"
	"github.com/icowan/cardbill/internal/repository/types"
	"github.com/icowan/cardbill/internal/services/financestorage"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestCleanerDeletesExpiredObjectsAndIsIdempotent(t *testing.T) {
	world := newCleanupWorld(t)
	now := time.Date(2026, 8, 5, 3, 0, 0, 0, time.UTC)
	future := now.Add(time.Hour)
	expired := now.Add(-time.Hour)

	futureObject := createCleanupObject(t, world.repository, world.storage, &future)
	expiredObject := createCleanupObject(t, world.repository, world.storage, &expired)
	cleaner, err := New(world.repository, world.storage, WithClock(func() time.Time { return now }))
	require.NoError(t, err)

	processed, err := cleaner.RunOnce(context.Background())
	require.NoError(t, err)
	require.Equal(t, 1, processed)

	futureFile, err := world.storage.Open(context.Background(), futureObject.AccountID, futureObject.BookID, futureObject.StorageKey)
	require.NoError(t, err)
	_, err = io.ReadAll(futureFile)
	require.NoError(t, err)
	require.NoError(t, futureFile.Close())
	_, err = world.storage.Open(context.Background(), expiredObject.AccountID, expiredObject.BookID, expiredObject.StorageKey)
	require.ErrorIs(t, err, financestorage.ErrObjectNotFound)

	_, err = world.repository.GetObject(context.Background(), 1, "book-a", futureObject.PublicID)
	require.NoError(t, err)
	_, err = world.repository.GetObject(context.Background(), 1, "book-a", expiredObject.PublicID)
	require.ErrorIs(t, err, financeingestion.ErrNotFound)
	var deleted types.FinanceIngestionObject
	require.NoError(t, world.db.Unscoped().Where("public_id = ?", expiredObject.PublicID).First(&deleted).Error)
	require.True(t, deleted.DeletedAt.Valid)

	processed, err = cleaner.RunOnce(context.Background())
	require.NoError(t, err)
	require.Equal(t, 0, processed)
}

func TestCleanerTreatsMissingObjectAsSuccessAndContinuesAfterTransientError(t *testing.T) {
	world := newCleanupWorld(t)
	now := time.Date(2026, 8, 5, 3, 0, 0, 0, time.UTC)
	expired := now.Add(-time.Hour)
	missing := createCleanupObject(t, world.repository, world.storage, &expired)
	transient := createCleanupObject(t, world.repository, world.storage, &expired)
	require.NoError(t, world.storage.Delete(context.Background(), missing.AccountID, missing.BookID, missing.StorageKey))

	var output bytes.Buffer
	storage := &failOnceStorage{Service: world.storage, key: transient.StorageKey}
	cleaner, err := New(world.repository, storage, WithClock(func() time.Time { return now }), WithLogger(log.NewLogfmtLogger(&output)))
	require.NoError(t, err)
	processed, err := cleaner.RunOnce(context.Background())
	require.NoError(t, err)
	require.Equal(t, 1, processed)
	require.NotContains(t, output.String(), transient.StorageKey)
	_, err = world.repository.GetObject(context.Background(), 1, "book-a", transient.PublicID)
	require.NoError(t, err)

	processed, err = cleaner.RunOnce(context.Background())
	require.NoError(t, err)
	require.Equal(t, 1, processed)
	_, err = world.repository.GetObject(context.Background(), 1, "book-a", missing.PublicID)
	require.ErrorIs(t, err, financeingestion.ErrNotFound)
	_, err = world.repository.GetObject(context.Background(), 1, "book-a", transient.PublicID)
	require.ErrorIs(t, err, financeingestion.ErrNotFound)
}

func TestCleanerRunRetriesBatchErrorsAndHonorsCancellation(t *testing.T) {
	world := newCleanupWorld(t)
	repository := &failOnceListRepository{Repository: world.repository}
	cleaner, err := New(repository, world.storage, WithPollInterval(time.Millisecond))
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- cleaner.Run(ctx) }()
	require.Eventually(t, func() bool { return repository.calls.Load() >= 2 }, time.Second, time.Millisecond)
	cancel()
	select {
	case err := <-done:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(time.Second):
		t.Fatal("cleanup run did not stop after context cancellation")
	}
}

func TestCleanerRunOnceHonorsPreCancelledContext(t *testing.T) {
	world := newCleanupWorld(t)
	cleaner, err := New(world.repository, world.storage)
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = cleaner.RunOnce(ctx)
	require.ErrorIs(t, err, context.Canceled)
}

type cleanupWorld struct {
	db         *gorm.DB
	repository financeingestion.Repository
	storage    financestorage.Service
}

func newCleanupWorld(t *testing.T) cleanupWorld {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(t.TempDir()+"/cleanup.db?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"), &gorm.Config{})
	require.NoError(t, err)
	connection, err := db.DB()
	require.NoError(t, err)
	connection.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = connection.Close() })
	createCleanupBaseTables(t, db)
	require.NoError(t, db.AutoMigrate(&types.FinanceIngestionObject{}))
	storage, err := financestorage.NewLocal(t.TempDir())
	require.NoError(t, err)
	return cleanupWorld{db: db, repository: financeingestion.New(db), storage: storage}
}

func createCleanupObject(t *testing.T, repository financeingestion.Repository, storage financestorage.Service, expiresAt *time.Time) *types.FinanceIngestionObject {
	t.Helper()
	object, err := storage.Write(context.Background(), 1, 1, "text/plain", strings.NewReader("清理测试对象"))
	require.NoError(t, err)
	metadata, err := repository.CreateObject(context.Background(), 1, "book-a", financeingestion.ObjectInput{
		StorageKey: object.Key,
		MIMEType:   object.MIMEType,
		SizeBytes:  object.Size,
		SHA256:     object.SHA256,
		ExpiresAt:  expiresAt,
	})
	require.NoError(t, err)
	return metadata
}

type failOnceStorage struct {
	financestorage.Service
	key  string
	done atomic.Bool
}

func (s *failOnceStorage) Delete(ctx context.Context, accountID, bookID uint, key string) error {
	if key == s.key && s.done.CompareAndSwap(false, true) {
		return errors.New("temporary local deletion failure")
	}
	return s.Service.Delete(ctx, accountID, bookID, key)
}

type failOnceListRepository struct {
	financeingestion.Repository
	calls atomic.Int32
}

func (r *failOnceListRepository) ListExpiredObjects(ctx context.Context, now time.Time, limit int) ([]types.FinanceIngestionObject, error) {
	if r.calls.Add(1) == 1 {
		return nil, errors.New("temporary metadata list failure")
	}
	return r.Repository.ListExpiredObjects(ctx, now, limit)
}

func createCleanupBaseTables(t *testing.T, db *gorm.DB) {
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
