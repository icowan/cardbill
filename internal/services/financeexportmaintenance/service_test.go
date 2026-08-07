package financeexportmaintenance

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/icowan/cardbill/internal/repository/types"
	"github.com/icowan/cardbill/internal/services/financeexportstorage"
)

type maintenanceRepository struct {
	mu     sync.Mutex
	tasks  map[string]*types.FinanceExportTask
	events *[]string
}

func (r *maintenanceRepository) ListExpired(_ context.Context, now time.Time, limit int) ([]types.FinanceExportTask, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ids := make([]string, 0, len(r.tasks))
	for id, task := range r.tasks {
		if ((task.Status == "preparing" || task.Status == "ready") && !task.ExpiresAt.After(now)) || (task.Status == "expired" && task.ObjectKey != "") {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	if len(ids) > limit {
		ids = ids[:limit]
	}
	result := make([]types.FinanceExportTask, 0, len(ids))
	for _, id := range ids {
		result = append(result, *r.tasks[id])
	}
	return result, nil
}

func (r *maintenanceRepository) MarkExpired(_ context.Context, publicID string, _ time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.events != nil {
		*r.events = append(*r.events, "mark:"+publicID)
	}
	task, ok := r.tasks[publicID]
	if !ok {
		return errors.New("task not found")
	}
	task.Status = "expired"
	task.ObjectKey = ""
	task.DownloadTokenHash = ""
	return nil
}

func (r *maintenanceRepository) status(publicID string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.tasks[publicID].Status
}

type recordingStorage struct {
	local  *financeexportstorage.Local
	events *[]string
	err    error
}

func (s *recordingStorage) Delete(ctx context.Context, key string) error {
	if s.events != nil {
		*s.events = append(*s.events, "delete:"+key)
	}
	if s.err != nil {
		return s.err
	}
	return s.local.Delete(ctx, key)
}

func TestRunOnceDeletesBeforeMarkingAndTreatsMissingArchiveAsSuccess(t *testing.T) {
	now := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	storage, err := financeexportstorage.NewLocal(filepath.Join(t.TempDir(), "exports"))
	require.NoError(t, err)
	require.NoError(t, storage.Put(context.Background(), "exports/ready.zip", []byte("archive")))
	events := []string{}
	repository := &maintenanceRepository{events: &events, tasks: map[string]*types.FinanceExportTask{
		"ready":     {PublicID: "ready", Status: "ready", ObjectKey: "exports/ready.zip", ExpiresAt: now.Add(-time.Hour)},
		"missing":   {PublicID: "missing", Status: "preparing", ObjectKey: "exports/missing.zip", ExpiresAt: now.Add(-time.Hour)},
		"unexpired": {PublicID: "unexpired", Status: "ready", ObjectKey: "exports/future.zip", ExpiresAt: now.Add(time.Hour)},
	}}
	cleaner, err := New(repository, &recordingStorage{local: storage, events: &events}, WithClock(func() time.Time { return now }), WithBatchSize(10))
	require.NoError(t, err)

	processed, err := cleaner.RunOnce(context.Background())
	require.NoError(t, err)
	require.Equal(t, 2, processed)
	require.Equal(t, []string{
		"delete:exports/missing.zip", "mark:missing",
		"delete:exports/ready.zip", "mark:ready",
	}, events)
	require.Equal(t, "expired", repository.tasks["ready"].Status)
	require.Empty(t, repository.tasks["ready"].ObjectKey)
	require.Equal(t, "expired", repository.tasks["missing"].Status)
	require.Empty(t, repository.tasks["missing"].ObjectKey)
	require.Equal(t, "ready", repository.tasks["unexpired"].Status)
	_, err = storage.Open(context.Background(), "exports/ready.zip")
	require.ErrorIs(t, err, os.ErrNotExist)

	processed, err = cleaner.RunOnce(context.Background())
	require.NoError(t, err)
	require.Zero(t, processed)
}

func TestRunOnceLeavesTaskForRetryWhenArchiveDeletionFails(t *testing.T) {
	now := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	storage, err := financeexportstorage.NewLocal(filepath.Join(t.TempDir(), "exports"))
	require.NoError(t, err)
	repository := &maintenanceRepository{tasks: map[string]*types.FinanceExportTask{
		"failed-delete": {PublicID: "failed-delete", Status: "ready", ObjectKey: "exports/failed-delete.zip", ExpiresAt: now.Add(-time.Hour)},
	}}
	cleaner, err := New(repository, &recordingStorage{local: storage, err: errors.New("storage unavailable")}, WithClock(func() time.Time { return now }))
	require.NoError(t, err)

	processed, err := cleaner.RunOnce(context.Background())
	require.Zero(t, processed)
	require.ErrorContains(t, err, "storage unavailable")
	require.Equal(t, "ready", repository.tasks["failed-delete"].Status)
	require.Equal(t, "exports/failed-delete.zip", repository.tasks["failed-delete"].ObjectKey)
}

func TestRunScansImmediatelyAndStopsOnCancellation(t *testing.T) {
	now := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	storage, err := financeexportstorage.NewLocal(filepath.Join(t.TempDir(), "exports"))
	require.NoError(t, err)
	repository := &maintenanceRepository{tasks: map[string]*types.FinanceExportTask{
		"startup": {PublicID: "startup", Status: "preparing", ExpiresAt: now.Add(-time.Hour)},
	}}
	cleaner, err := New(repository, storage, WithClock(func() time.Time { return now }), WithPollInterval(time.Hour))
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- cleaner.Run(ctx) }()
	require.Eventually(t, func() bool { return repository.status("startup") == "expired" }, time.Second, time.Millisecond)
	cancel()
	require.ErrorIs(t, <-done, context.Canceled)
}
