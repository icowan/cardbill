package financeimportworker

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"time"

	"github.com/go-kit/log"
	"github.com/icowan/cardbill/internal/repository/types"
	financeimport "github.com/icowan/cardbill/internal/services/financeimport"
)

// KindLeaser is deliberately narrower than financeingestion.Repository. The
// worker must atomically lease only import jobs and cannot lease broadly then
// filter recognition jobs in memory.
type KindLeaser interface {
	LeaseJobsByKind(ctx context.Context, kind types.FinanceIngestionJobKind, workerID string, now, leaseUntil time.Time, limit int) ([]types.FinanceIngestionJob, error)
	RenewJobLease(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, now, leaseUntil time.Time) error
}

type Processor interface {
	ProcessLeasedJob(ctx context.Context, job types.FinanceIngestionJob, book financeimport.BookSettings, workerID string) error
	FailLeasedJob(ctx context.Context, job types.FinanceIngestionJob, book financeimport.BookSettings, workerID, errorCode, errorMessage string) error
}

type BookResolver interface {
	ResolveInternal(ctx context.Context, accountID, bookID uint) (financeimport.BookSettings, error)
}

type BookPublicIDResolver interface {
	ResolvePublicID(ctx context.Context, accountID, bookID uint) (string, error)
}

type Option func(*Worker)

func WithPollInterval(interval time.Duration) Option {
	return func(w *Worker) {
		if interval > 0 {
			w.pollInterval = interval
		}
	}
}

func WithLeaseDuration(duration time.Duration) Option {
	return func(w *Worker) {
		if duration > 0 {
			w.leaseDuration = duration
		}
	}
}

func WithBatchSize(size int) Option {
	return func(w *Worker) {
		if size > 0 {
			w.batchSize = size
		}
	}
}

func WithMaxAttempts(attempts int) Option {
	return func(w *Worker) {
		if attempts > 0 {
			w.maxAttempts = attempts
		}
	}
}

func WithClock(clock func() time.Time) Option {
	return func(w *Worker) {
		if clock != nil {
			w.clock = clock
		}
	}
}

type Worker struct {
	leaser        KindLeaser
	processor     Processor
	books         BookResolver
	logger        log.Logger
	workerID      string
	pollInterval  time.Duration
	leaseDuration time.Duration
	batchSize     int
	maxAttempts   int
	clock         func() time.Time
	busy          atomic.Bool
}

func New(leaser KindLeaser, processor Processor, books BookResolver, logger log.Logger, workerID string, options ...Option) *Worker {
	if logger == nil {
		logger = log.NewNopLogger()
	}
	worker := &Worker{
		leaser:        leaser,
		processor:     processor,
		books:         books,
		logger:        logger,
		workerID:      workerID,
		pollInterval:  2 * time.Second,
		leaseDuration: 2 * time.Minute,
		batchSize:     10,
		maxAttempts:   5,
		clock:         func() time.Time { return time.Now().UTC() },
	}
	for _, option := range options {
		option(worker)
	}
	return worker
}

func (w *Worker) Run(ctx context.Context) error {
	if w == nil {
		return errors.New("finance import worker is nil")
	}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		_ = w.RunOnce(ctx)
		timer := time.NewTimer(w.pollInterval)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (w *Worker) RunOnce(ctx context.Context) error {
	if w == nil || w.leaser == nil || w.processor == nil || w.books == nil || w.workerID == "" {
		return errors.New("finance import worker is not configured")
	}
	if !w.busy.CompareAndSwap(false, true) {
		return nil
	}
	defer w.busy.Store(false)
	now := w.clock().UTC()
	jobs, err := w.leaser.LeaseJobsByKind(ctx, types.FinanceIngestionJobKindImport, w.workerID, now, now.Add(w.leaseDuration), w.batchSize)
	if err != nil {
		w.logTransient("lease", err)
		return err
	}
	for _, job := range jobs {
		if err := ctx.Err(); err != nil {
			return err
		}
		book, resolveErr := w.books.ResolveInternal(ctx, job.AccountID, job.BookID)
		if resolveErr != nil {
			w.handleFailure(ctx, job, financeimport.BookSettings{}, resolveErr)
			continue
		}
		if processErr := w.processLeasedJob(ctx, job, book); processErr != nil {
			var heartbeatErr *leaseHeartbeatError
			if errors.As(processErr, &heartbeatErr) {
				w.logTransient("lease_heartbeat", processErr)
				continue
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			w.handleFailure(ctx, job, book, processErr)
		}
	}
	return nil
}

func (w *Worker) processLeasedJob(ctx context.Context, job types.FinanceIngestionJob, book financeimport.BookSettings) (err error) {
	parentContext := ctx
	jobContext, cancel := context.WithCancel(parentContext)
	heartbeat := newLeaseHeartbeat(jobContext, cancel, w.leaser, job, book.PublicID, w.workerID, w.leaseDuration, w.clock)
	defer func() {
		heartbeatErr := heartbeat.stop()
		if parentContext.Err() != nil {
			err = parentContext.Err()
		} else if heartbeatErr != nil {
			err = heartbeatErr
		}
	}()
	return w.processor.ProcessLeasedJob(jobContext, job, book, w.workerID)
}

func (w *Worker) handleFailure(ctx context.Context, job types.FinanceIngestionJob, book financeimport.BookSettings, cause error) {
	if job.Attempt < w.maxAttempts {
		w.logTransient("retry", cause)
		return
	}
	if strings.TrimSpace(book.PublicID) == "" {
		if resolver, ok := w.books.(BookPublicIDResolver); ok {
			publicID, err := resolver.ResolvePublicID(ctx, job.AccountID, job.BookID)
			if err == nil {
				book.PublicID = publicID
			}
		}
	}
	if strings.TrimSpace(book.PublicID) == "" {
		w.logTransient("fail_without_book", cause)
		return
	}
	if err := w.processor.FailLeasedJob(ctx, job, book, w.workerID, "import_processing_failed", "导入任务处理失败"); err != nil {
		w.logTransient("fail", err)
		return
	}
	_ = w.logger.Log("service", "financeimportworker", "stage", "failed", "kind", types.FinanceIngestionJobKindImport, "worker_id", w.workerID, "attempt", job.Attempt, "error", "terminal")
}

func (w *Worker) logTransient(stage string, _ error) {
	_ = w.logger.Log("service", "financeimportworker", "stage", stage, "kind", types.FinanceIngestionJobKindImport, "worker_id", w.workerID, "error", "transient")
}
