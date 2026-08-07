package financeexportworker

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/icowan/cardbill/internal/pkg/financeexport"
	repexport "github.com/icowan/cardbill/internal/repository/financeexport"
	"github.com/icowan/cardbill/internal/repository/types"
)

var _ financeexport.Enqueuer = (*Runner)(nil)

type pendingRepositoryStub struct {
	tasks []types.FinanceExportTask
}

func (r *pendingRepositoryStub) ListPreparing(context.Context, time.Time, int) ([]types.FinanceExportTask, error) {
	return append([]types.FinanceExportTask(nil), r.tasks...), nil
}

func (r *pendingRepositoryStub) ListPreparingPage(_ context.Context, _ time.Time, cursor repexport.PreparingCursor, limit int) ([]types.FinanceExportTask, error) {
	start := 0
	if !cursor.CreatedAt.IsZero() || cursor.ID != 0 {
		for start < len(r.tasks) {
			task := r.tasks[start]
			if task.CreatedAt.After(cursor.CreatedAt) || (task.CreatedAt.Equal(cursor.CreatedAt) && task.ID > cursor.ID) {
				break
			}
			start++
		}
	}
	if start >= len(r.tasks) {
		return nil, nil
	}
	end := start + limit
	if end > len(r.tasks) {
		end = len(r.tasks)
	}
	return append([]types.FinanceExportTask(nil), r.tasks[start:end]...), nil
}

func TestRunnerProcessesAcceptedJobAndClosesCleanly(t *testing.T) {
	processed := make(chan string, 1)
	processor := ProcessorFunc(func(_ context.Context, exportID string) error {
		processed <- exportID
		return nil
	})
	runner, err := NewRunner(context.Background(), processor, 1)
	require.NoError(t, err)
	require.NoError(t, runner.Enqueue(context.Background(), "export-1"))

	select {
	case exportID := <-processed:
		require.Equal(t, "export-1", exportID)
	case <-time.After(time.Second):
		t.Fatal("accepted export was not processed")
	}
	require.NoError(t, runner.Close(context.Background()))
	require.ErrorIs(t, runner.Enqueue(context.Background(), "export-2"), ErrRunnerClosed)
}

func TestRunnerRejectsWhenBoundedQueueIsFull(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	processor := ProcessorFunc(func(context.Context, string) error {
		select {
		case <-started:
		default:
			close(started)
		}
		<-release
		return errors.New("processing error is persisted by worker")
	})
	runner, err := NewRunner(context.Background(), processor, 1)
	require.NoError(t, err)
	require.NoError(t, runner.Enqueue(context.Background(), "export-running"))
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("first export did not start")
	}
	require.NoError(t, runner.Enqueue(context.Background(), "export-queued"))
	require.ErrorIs(t, runner.Enqueue(context.Background(), "export-rejected"), ErrQueueFull)
	close(release)
	require.NoError(t, runner.Close(context.Background()))
}

func TestRunnerLifecycleCancellationStopsAcceptance(t *testing.T) {
	lifecycle, cancel := context.WithCancel(context.Background())
	runner, err := NewRunner(lifecycle, ProcessorFunc(func(context.Context, string) error { return nil }), 1)
	require.NoError(t, err)
	cancel()

	require.Eventually(t, func() bool {
		return errors.Is(runner.Enqueue(context.Background(), "export-after-stop"), ErrRunnerClosed)
	}, time.Second, time.Millisecond)
	require.NoError(t, runner.Close(context.Background()))
}

func TestRunnerRecoverDeduplicatesPendingTask(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var calls atomic.Int32
	processor := ProcessorFunc(func(context.Context, string) error {
		calls.Add(1)
		close(started)
		<-release
		return nil
	})
	runner, err := NewRunner(context.Background(), processor, 2)
	require.NoError(t, err)
	repository := &pendingRepositoryStub{tasks: []types.FinanceExportTask{{PublicID: "export-pending"}}}

	scheduled, err := runner.Recover(context.Background(), repository, time.Now(), 10)
	require.NoError(t, err)
	require.Equal(t, 1, scheduled)
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("recovered export did not start")
	}
	scheduled, err = runner.Recover(context.Background(), repository, time.Now(), 10)
	require.NoError(t, err)
	require.Equal(t, 1, scheduled)
	close(release)
	require.NoError(t, runner.Close(context.Background()))
	require.EqualValues(t, 1, calls.Load())
}

func TestRunnerRecoverPagesThroughBacklogLargerThanOneHundred(t *testing.T) {
	const backlog = 205
	tasks := make([]types.FinanceExportTask, backlog)
	createdAt := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	for i := range tasks {
		tasks[i] = types.FinanceExportTask{ID: uint(i + 1), PublicID: "export-" + strconv.Itoa(i+1), CreatedAt: createdAt}
	}
	repository := &pendingRepositoryStub{tasks: tasks}
	var calls atomic.Int32
	runner, err := NewRunner(context.Background(), ProcessorFunc(func(context.Context, string) error {
		calls.Add(1)
		return nil
	}), backlog+1)
	require.NoError(t, err)

	scheduled, err := runner.Recover(context.Background(), repository, createdAt, 100)
	require.NoError(t, err)
	require.Equal(t, backlog, scheduled)
	require.Eventually(t, func() bool { return calls.Load() == backlog }, time.Second, time.Millisecond)
	require.NoError(t, runner.Close(context.Background()))
}

func TestRunnerRecoversPreparingTaskAfterRestart(t *testing.T) {
	createdAt := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	repository := &pendingRepositoryStub{tasks: []types.FinanceExportTask{{ID: 1, PublicID: "export-restart", CreatedAt: createdAt}}}
	first, err := NewRunner(context.Background(), ProcessorFunc(func(context.Context, string) error { return nil }), 1)
	require.NoError(t, err)
	require.NoError(t, first.Enqueue(context.Background(), "export-restart"))
	require.NoError(t, first.Close(context.Background()))

	var processed atomic.Int32
	second, err := NewRunner(context.Background(), ProcessorFunc(func(_ context.Context, exportID string) error {
		if exportID == "export-restart" {
			processed.Add(1)
		}
		return nil
	}), 1)
	require.NoError(t, err)
	scheduled, err := second.Recover(context.Background(), repository, createdAt, 100)
	require.NoError(t, err)
	require.Equal(t, 1, scheduled)
	require.Eventually(t, func() bool { return processed.Load() == 1 }, time.Second, time.Millisecond)
	require.NoError(t, second.Close(context.Background()))
}

func TestRunnerRecoverStopsAtTheBoundedQueue(t *testing.T) {
	createdAt := time.Date(2026, 8, 5, 10, 0, 0, 0, time.UTC)
	tasks := make([]types.FinanceExportTask, 200)
	for i := range tasks {
		tasks[i] = types.FinanceExportTask{ID: uint(i + 1), PublicID: "export-full-" + strconv.Itoa(i+1), CreatedAt: createdAt.Add(time.Duration(i) * time.Second)}
	}
	repository := &pendingRepositoryStub{tasks: tasks}
	started := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	runner, err := NewRunner(context.Background(), ProcessorFunc(func(context.Context, string) error {
		once.Do(func() { close(started) })
		<-release
		return nil
	}), 2)
	require.NoError(t, err)
	result := make(chan struct {
		scheduled int
		err       error
	}, 1)
	go func() {
		scheduled, recoverErr := runner.Recover(context.Background(), repository, createdAt, 100)
		result <- struct {
			scheduled int
			err       error
		}{scheduled: scheduled, err: recoverErr}
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("recovery did not start an accepted export")
	}
	select {
	case value := <-result:
		require.NoError(t, value.err)
		require.Equal(t, 3, value.scheduled)
	case <-time.After(time.Second):
		t.Fatal("recovery did not stop when the queue was full")
	}
	close(release)
	require.NoError(t, runner.Close(context.Background()))
}
