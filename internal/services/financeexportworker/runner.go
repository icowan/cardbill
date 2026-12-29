package financeexportworker

import (
	"context"
	"errors"
	"sync"
	"time"

	repexport "github.com/icowan/cardbill/internal/repository/financeexport"
	"github.com/icowan/cardbill/internal/repository/types"
)

var (
	ErrRunnerClosed = errors.New("export runner is closed")
	ErrQueueFull    = errors.New("export runner queue is full")
)

type Processor interface {
	Process(ctx context.Context, exportID string) error
}

type ProcessorFunc func(ctx context.Context, exportID string) error

func (f ProcessorFunc) Process(ctx context.Context, exportID string) error {
	if f == nil {
		return errors.New("export processor is not configured")
	}
	return f(ctx, exportID)
}

type RecoveryRepository interface {
	ListPreparing(ctx context.Context, now time.Time, limit int) ([]types.FinanceExportTask, error)
}

type PagedRecoveryRepository interface {
	ListPreparingPage(ctx context.Context, now time.Time, cursor repexport.PreparingCursor, limit int) ([]types.FinanceExportTask, error)
}

type runnerJob struct {
	ctx      context.Context
	exportID string
}

// Runner is an application-owned, bounded asynchronous processor. Close stops acceptance and
// waits for already accepted jobs to finish.
type Runner struct {
	processor Processor
	jobs      chan runnerJob
	done      chan struct{}

	mu      sync.RWMutex
	closed  bool
	pending map[string]struct{}
}

func NewRunner(lifecycle context.Context, processor Processor, queueSize int) (*Runner, error) {
	if lifecycle == nil || processor == nil {
		return nil, errors.New("export runner dependencies are required")
	}
	if err := lifecycle.Err(); err != nil {
		return nil, ErrRunnerClosed
	}
	if queueSize <= 0 {
		return nil, errors.New("export runner queue size must be positive")
	}
	runner := &Runner{
		processor: processor,
		jobs:      make(chan runnerJob, queueSize),
		done:      make(chan struct{}),
		pending:   make(map[string]struct{}),
	}
	go runner.run()
	go func() {
		select {
		case <-lifecycle.Done():
			runner.shutdown()
		case <-runner.done:
		}
	}()
	return runner, nil
}

func (r *Runner) Enqueue(ctx context.Context, exportID string) error {
	if ctx == nil || exportID == "" {
		return errors.New("export enqueue parameters are required")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return ErrRunnerClosed
	}
	if _, exists := r.pending[exportID]; exists {
		return nil
	}
	select {
	case r.jobs <- runnerJob{ctx: ctx, exportID: exportID}:
		r.pending[exportID] = struct{}{}
		return nil
	default:
		return ErrQueueFull
	}
}

// Recover scans durable preparing tasks and schedules them on the existing bounded queue.
// Queue saturation is graceful backpressure; a later recovery pass can continue the scan.
func (r *Runner) Recover(ctx context.Context, repository RecoveryRepository, now time.Time, limit int) (int, error) {
	if ctx == nil || repository == nil {
		return 0, errors.New("export recovery dependencies are required")
	}
	if limit <= 0 || limit > 100 {
		return 0, errors.New("export recovery page size must be between 1 and 100")
	}
	paged, supportsPaging := repository.(PagedRecoveryRepository)
	cursor := repexport.PreparingCursor{}
	scheduled := 0
	for {
		var tasks []types.FinanceExportTask
		var err error
		if supportsPaging {
			tasks, err = paged.ListPreparingPage(ctx, now, cursor, limit)
		} else {
			tasks, err = repository.ListPreparing(ctx, now, limit)
		}
		if err != nil {
			return scheduled, err
		}
		if len(tasks) == 0 {
			return scheduled, nil
		}
		for _, task := range tasks {
			if err := r.Enqueue(ctx, task.PublicID); err != nil {
				if errors.Is(err, ErrQueueFull) {
					return scheduled, nil
				}
				return scheduled, err
			}
			scheduled++
		}
		if !supportsPaging || len(tasks) < limit {
			return scheduled, nil
		}
		last := tasks[len(tasks)-1]
		next := repexport.PreparingCursor{CreatedAt: last.CreatedAt, ID: last.ID}
		if !cursorAdvances(cursor, next) {
			return scheduled, errors.New("export recovery page did not advance")
		}
		cursor = next
	}
}

func cursorAdvances(previous, next repexport.PreparingCursor) bool {
	if next.CreatedAt.IsZero() {
		return next.ID > previous.ID
	}
	if previous.CreatedAt.IsZero() {
		return true
	}
	return next.CreatedAt.After(previous.CreatedAt) || (next.CreatedAt.Equal(previous.CreatedAt) && next.ID > previous.ID)
}

func (r *Runner) Close(ctx context.Context) error {
	if ctx == nil {
		return errors.New("export runner close context is required")
	}
	r.shutdown()
	select {
	case <-r.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (r *Runner) shutdown() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return
	}
	r.closed = true
	close(r.jobs)
}

func (r *Runner) run() {
	defer close(r.done)
	for job := range r.jobs {
		_ = r.processor.Process(job.ctx, job.exportID)
		r.mu.Lock()
		delete(r.pending, job.exportID)
		r.mu.Unlock()
	}
}
