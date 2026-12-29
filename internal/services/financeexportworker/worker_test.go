package financeexportworker

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	repexport "github.com/icowan/cardbill/internal/repository/financeexport"
	"github.com/icowan/cardbill/internal/repository/types"
)

type workerRepositoryStub struct {
	repexport.Repository
	task            *types.FinanceExportTask
	snapshot        *repexport.Snapshot
	snapshotErr     error
	readyKey        string
	failedReason    string
	markReadyErr    error
	concurrentReady bool
	failAfterReady  bool
}

func (r *workerRepositoryStub) GetByID(context.Context, string, time.Time) (*types.FinanceExportTask, error) {
	return r.task, nil
}

func (r *workerRepositoryStub) BuildProfile(context.Context, uint) (*repexport.Snapshot, error) {
	if r.snapshotErr != nil {
		if r.failAfterReady {
			r.task.Status = repexport.StatusReady
			r.task.ObjectKey = "exports/" + r.task.PublicID + ".zip"
		}
		return nil, r.snapshotErr
	}
	return r.snapshot, nil
}

func (r *workerRepositoryStub) BuildBookByID(context.Context, uint, uint) (*repexport.Snapshot, error) {
	if r.snapshotErr != nil {
		return nil, r.snapshotErr
	}
	return r.snapshot, nil
}

func (r *workerRepositoryStub) MarkReady(_ context.Context, _ string, objectKey string, readyAt time.Time) error {
	if r.concurrentReady {
		r.task.Status = repexport.StatusReady
		r.task.ObjectKey = objectKey
		r.task.ReadyAt = &readyAt
		return errors.New("ready transition lost to another worker")
	}
	if r.markReadyErr != nil {
		return r.markReadyErr
	}
	r.readyKey = objectKey
	r.task.Status = repexport.StatusReady
	r.task.ObjectKey = objectKey
	r.task.ReadyAt = &readyAt
	return nil
}

func (r *workerRepositoryStub) MarkFailed(_ context.Context, _ string, message string, _ time.Time) error {
	if r.task.Status != repexport.StatusPreparing {
		return errors.New("failed transition lost to another worker")
	}
	r.failedReason = message
	r.task.Status = repexport.StatusFailed
	r.task.FailureMessage = message
	return nil
}

type memoryExportStorage struct {
	key     string
	content []byte
	err     error
	deleted []string
}

func (s *memoryExportStorage) Delete(_ context.Context, key string) error {
	s.deleted = append(s.deleted, key)
	s.key = ""
	s.content = nil
	return nil
}

func (s *memoryExportStorage) Put(_ context.Context, key string, content []byte) error {
	if s.err != nil {
		return s.err
	}
	s.key = key
	s.content = append([]byte(nil), content...)
	return nil
}

func profileSnapshot() *repexport.Snapshot {
	return &repexport.Snapshot{
		Scope: repexport.ScopeProfile,
		Profile: &repexport.ProfileData{
			ID:          "profile-1",
			DisplayName: "导出用户",
			Status:      "active",
			Preferences: repexport.PrivacyPreferenceData{OriginalImageRetention: "delete_after_processing"},
		},
	}
}

func TestProcessWritesJSONCSVArchiveAndMarksReady(t *testing.T) {
	now := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	repository := &workerRepositoryStub{task: &types.FinanceExportTask{
		PublicID:  "export-ready",
		AccountID: 7,
		Scope:     repexport.ScopeProfile,
		Status:    repexport.StatusPreparing,
		ExpiresAt: now.Add(24 * time.Hour),
	}, snapshot: profileSnapshot()}
	storage := &memoryExportStorage{}
	worker := New(repository, storage, WithClock(func() time.Time { return now }))

	require.NoError(t, worker.Process(context.Background(), repository.task.PublicID))
	require.Equal(t, repexport.StatusReady, repository.task.Status)
	require.Equal(t, "exports/export-ready.zip", repository.readyKey)
	require.Equal(t, repository.readyKey, storage.key)
	require.NotEmpty(t, storage.content)

	reader, err := zip.NewReader(bytes.NewReader(storage.content), int64(len(storage.content)))
	require.NoError(t, err)
	files := make(map[string]string)
	for _, file := range reader.File {
		stream, err := file.Open()
		require.NoError(t, err)
		content, err := io.ReadAll(stream)
		require.NoError(t, err)
		require.NoError(t, stream.Close())
		files[file.Name] = string(content)
	}
	require.Contains(t, files, "manifest.json")
	require.Contains(t, files, "profile.json")
	require.Contains(t, files, "profile.csv")
	require.NotContains(t, files["profile.json"], "downloadToken")
	require.NotContains(t, files["profile.json"], "secret")
}

func TestProcessMarksFailedWhenArchiveStorageFails(t *testing.T) {
	now := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	repository := &workerRepositoryStub{task: &types.FinanceExportTask{
		PublicID:  "export-failed",
		AccountID: 7,
		Scope:     repexport.ScopeProfile,
		Status:    repexport.StatusPreparing,
		ExpiresAt: now.Add(24 * time.Hour),
	}, snapshot: profileSnapshot()}
	storage := &memoryExportStorage{err: errors.New("storage unavailable")}
	worker := New(repository, storage, WithClock(func() time.Time { return now }))

	err := worker.Process(context.Background(), repository.task.PublicID)
	require.EqualError(t, err, "export processing failed")
	require.Equal(t, repexport.StatusFailed, repository.task.Status)
	require.Equal(t, "导出归档生成失败", repository.failedReason)
	require.Empty(t, storage.content)
	require.Empty(t, storage.deleted)
}

func TestProcessPersistsGenericFailureWithoutLeakingCause(t *testing.T) {
	now := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	repository := &workerRepositoryStub{task: &types.FinanceExportTask{
		PublicID:  "export-sensitive-failure",
		AccountID: 7,
		Scope:     repexport.ScopeProfile,
		Status:    repexport.StatusPreparing,
		ExpiresAt: now.Add(24 * time.Hour),
	}, snapshotErr: errors.New("secret source payload")}
	worker := New(repository, &memoryExportStorage{}, WithClock(func() time.Time { return now }))

	err := worker.Process(context.Background(), repository.task.PublicID)
	require.EqualError(t, err, "export processing failed")
	require.NotContains(t, err.Error(), "secret source payload")
	require.Equal(t, repexport.StatusFailed, repository.task.Status)
	require.Equal(t, "导出归档生成失败", repository.failedReason)
}

func TestProcessTreatsFailureAfterConcurrentReadyAsSuccess(t *testing.T) {
	now := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	repository := &workerRepositoryStub{task: &types.FinanceExportTask{
		PublicID:  "export-ready-before-failure",
		AccountID: 7,
		Scope:     repexport.ScopeProfile,
		Status:    repexport.StatusPreparing,
		ExpiresAt: now.Add(24 * time.Hour),
	}, snapshotErr: errors.New("one worker failed"), failAfterReady: true}
	worker := New(repository, &memoryExportStorage{}, WithClock(func() time.Time { return now }))

	require.NoError(t, worker.Process(context.Background(), repository.task.PublicID))
	require.Equal(t, repexport.StatusReady, repository.task.Status)
	require.Empty(t, repository.failedReason)
}

func TestProcessDeletesArchiveAndMarksFailedWhenReadyTransitionFails(t *testing.T) {
	now := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	repository := &workerRepositoryStub{task: &types.FinanceExportTask{
		PublicID:  "export-transition-failed",
		AccountID: 7,
		Scope:     repexport.ScopeProfile,
		Status:    repexport.StatusPreparing,
		ExpiresAt: now.Add(24 * time.Hour),
	}, snapshot: profileSnapshot(), markReadyErr: errors.New("database unavailable")}
	storage := &memoryExportStorage{}
	worker := New(repository, storage, WithClock(func() time.Time { return now }))

	err := worker.Process(context.Background(), repository.task.PublicID)
	require.EqualError(t, err, "export processing failed")
	require.Equal(t, repexport.StatusFailed, repository.task.Status)
	require.Equal(t, []string{"exports/export-transition-failed.zip"}, storage.deleted)
	require.Empty(t, storage.content)
}

func TestProcessTreatsConcurrentReadyTransitionAsSuccess(t *testing.T) {
	now := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	repository := &workerRepositoryStub{task: &types.FinanceExportTask{
		PublicID:  "export-concurrent-ready",
		AccountID: 7,
		Scope:     repexport.ScopeProfile,
		Status:    repexport.StatusPreparing,
		ExpiresAt: now.Add(24 * time.Hour),
	}, snapshot: profileSnapshot(), concurrentReady: true}
	storage := &memoryExportStorage{}
	worker := New(repository, storage, WithClock(func() time.Time { return now }))

	require.NoError(t, worker.Process(context.Background(), repository.task.PublicID))
	require.Equal(t, repexport.StatusReady, repository.task.Status)
	require.Equal(t, "exports/export-concurrent-ready.zip", storage.key)
	require.Empty(t, repository.failedReason)
	require.Empty(t, storage.deleted)
}

func TestProcessSkipsExpiredTaskWithoutWritingArchive(t *testing.T) {
	now := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	repository := &workerRepositoryStub{task: &types.FinanceExportTask{
		PublicID:  "export-expired",
		AccountID: 7,
		Scope:     repexport.ScopeProfile,
		Status:    repexport.StatusExpired,
		ExpiresAt: now,
	}, snapshot: profileSnapshot()}
	storage := &memoryExportStorage{}
	worker := New(repository, storage, WithClock(func() time.Time { return now }))

	require.NoError(t, worker.Process(context.Background(), repository.task.PublicID))
	require.Empty(t, storage.content)
	require.Empty(t, repository.readyKey)
}
