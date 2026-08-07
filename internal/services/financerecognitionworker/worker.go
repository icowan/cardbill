package financerecognitionworker

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/icowan/cardbill/internal/repository/financeingestion"
	"github.com/icowan/cardbill/internal/repository/types"
	recognition "github.com/icowan/cardbill/internal/services/financerecognition"
	"github.com/icowan/cardbill/internal/services/financestorage"
	"go.opentelemetry.io/otel/trace"
)

const (
	defaultPollInterval  = time.Second
	defaultLeaseDuration = 30 * time.Second
	defaultMaxAttempts   = 5
	defaultConcurrency   = 1
	maxReadSize          = financestorage.MaxObjectSize
)

const (
	CodeSourceMissing     = "source_missing"
	CodeSourceReadFailed  = "source_read_failed"
	CodeRecognitionFailed = "recognition_failed"
	CodeDraftWriteFailed  = "draft_write_failed"
	CodeJobUpdateFailed   = "job_update_failed"
	CodeSourceCleanup     = "source_cleanup_failed"
	CodeRetentionFailed   = "retention_preference_failed"
	CodeRetentionInvalid  = "retention_preference_invalid"
)

type BookPublicIDResolver interface {
	ResolveBookPublicID(ctx context.Context, accountID, bookID uint) (string, error)
}

type Option func(*Worker)

func WithWorkerID(workerID string) Option {
	return func(worker *Worker) { worker.workerID = strings.TrimSpace(workerID) }
}

func WithConcurrency(concurrency int) Option {
	return func(worker *Worker) { worker.concurrency = concurrency }
}

func WithPollInterval(interval time.Duration) Option {
	return func(worker *Worker) { worker.pollInterval = interval }
}

func WithLeaseDuration(duration time.Duration) Option {
	return func(worker *Worker) { worker.leaseDuration = duration }
}

func WithMaxAttempts(attempts int) Option {
	return func(worker *Worker) { worker.maxAttempts = attempts }
}

func WithLogger(logger log.Logger) Option {
	return func(worker *Worker) {
		if logger == nil {
			logger = log.NewNopLogger()
		}
		worker.logger = logger
	}
}

func WithRetentionResolver(resolver recognition.RetentionResolver) Option {
	return func(worker *Worker) { worker.retentionResolver = resolver }
}

func WithClock(clock func() time.Time) Option {
	return func(worker *Worker) { worker.clock = clock }
}

func WithTracer(tracer trace.Tracer) Option {
	return func(worker *Worker) { worker.tracer = tracer }
}

type Worker struct {
	repository        financeingestion.Repository
	storage           financestorage.Service
	provider          recognition.Provider
	bookResolver      BookPublicIDResolver
	retentionResolver recognition.RetentionResolver
	workerID          string
	concurrency       int
	pollInterval      time.Duration
	leaseDuration     time.Duration
	maxAttempts       int
	logger            log.Logger
	clock             func() time.Time
	tracer            trace.Tracer
}

func New(
	repository financeingestion.Repository,
	storage financestorage.Service,
	provider recognition.Provider,
	bookResolver BookPublicIDResolver,
	options ...Option,
) (*Worker, error) {
	worker := &Worker{
		repository:    repository,
		storage:       storage,
		provider:      provider,
		bookResolver:  bookResolver,
		workerID:      "financerecognitionworker",
		concurrency:   defaultConcurrency,
		pollInterval:  defaultPollInterval,
		leaseDuration: defaultLeaseDuration,
		maxAttempts:   defaultMaxAttempts,
		logger:        log.NewNopLogger(),
		clock:         time.Now,
	}
	for _, option := range options {
		option(worker)
	}
	if worker.repository == nil || worker.storage == nil || worker.provider == nil || worker.bookResolver == nil || worker.retentionResolver == nil {
		return nil, fmt.Errorf("recognition worker dependencies are incomplete")
	}
	if worker.workerID == "" || worker.concurrency < 1 || worker.pollInterval <= 0 || worker.leaseDuration <= 0 || worker.maxAttempts < 1 {
		return nil, fmt.Errorf("recognition worker configuration is invalid")
	}
	return worker, nil
}

func NewWorker(
	repository financeingestion.Repository,
	storage financestorage.Service,
	provider recognition.Provider,
	bookResolver BookPublicIDResolver,
	options ...Option,
) (*Worker, error) {
	return New(repository, storage, provider, bookResolver, options...)
}

func (w *Worker) Run(ctx context.Context) error {
	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()
	for {
		if _, err := w.RunOnce(ctx); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			_ = level.Error(w.logger).Log("service", "financerecognitionworker", "action", "lease_or_process", "errorCode", "worker_iteration_failed")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (w *Worker) RunOnce(ctx context.Context) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	now := w.clock().UTC()
	jobs, err := w.repository.LeaseJobsByKind(ctx, types.FinanceIngestionJobKindRecognition, w.workerID, now, now.Add(w.leaseDuration), w.concurrency)
	if err != nil {
		return 0, err
	}
	processed := 0
	for _, job := range jobs {
		processed++
		if err := w.processLeasedJob(ctx, job); err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return processed, err
			}
			w.handleFailure(ctx, job, err)
		}
	}
	return processed, nil
}

func (w *Worker) processLeasedJob(ctx context.Context, job types.FinanceIngestionJob) (err error) {
	if w.tracer != nil {
		ctx, span := w.tracer.Start(ctx, "financerecognitionworker.Process")
		defer func() {
			if err != nil {
				span.RecordError(err)
			}
			span.End()
		}()
		return w.processLeasedJobWithContext(ctx, job)
	}
	return w.processLeasedJobWithContext(ctx, job)
}

func (w *Worker) processLeasedJobWithContext(ctx context.Context, job types.FinanceIngestionJob) (err error) {
	bookPublicID, err := w.bookResolver.ResolveBookPublicID(ctx, job.AccountID, job.BookID)
	if err != nil {
		return &processingError{Code: CodeJobUpdateFailed, Message: "账本解析失败", Retryable: true, Cause: err}
	}
	parentContext := ctx
	jobContext, cancel := context.WithCancel(parentContext)
	heartbeat := newLeaseHeartbeat(jobContext, cancel, w.repository, job, bookPublicID, w.workerID, w.leaseDuration, w.clock)
	defer func() {
		heartbeatErr := heartbeat.stop()
		if parentContext.Err() != nil {
			err = parentContext.Err()
		} else if heartbeatErr != nil {
			err = heartbeatErr
		}
	}()
	ctx = jobContext
	retention, err := w.retentionResolver.ResolveOriginalImageRetention(ctx, job.AccountID)
	if err != nil {
		return &processingError{Code: CodeRetentionFailed, Message: "隐私偏好读取失败", Retryable: true, Cause: err}
	}
	if !retention.Valid() {
		return &processingError{Code: CodeRetentionInvalid, Message: "隐私偏好无效", Retryable: false}
	}
	if strings.TrimSpace(job.StorageKey) == "" {
		return &processingError{Code: CodeSourceMissing, Message: "识别源文件不存在", Retryable: false}
	}
	if err := w.repository.UpdateJobProgress(ctx, job.AccountID, bookPublicID, job.PublicID, w.workerID, 20, w.clock().UTC()); err != nil {
		return &processingError{Code: CodeJobUpdateFailed, Message: "识别任务状态更新失败", Retryable: true, Cause: err}
	}
	file, err := w.storage.Open(ctx, job.AccountID, job.BookID, job.StorageKey)
	if err != nil {
		return &processingError{Code: CodeSourceReadFailed, Message: "识别源文件读取失败", Retryable: !errors.Is(err, financestorage.ErrObjectNotFound), Cause: err}
	}
	data, readErr := io.ReadAll(io.LimitReader(file, maxReadSize+1))
	closeErr := file.Close()
	if readErr != nil || closeErr != nil || len(data) > int(maxReadSize) {
		return &processingError{Code: CodeSourceReadFailed, Message: "识别源文件读取失败", Retryable: true, Cause: firstError(readErr, closeErr)}
	}
	if err := w.repository.UpdateJobProgress(ctx, job.AccountID, bookPublicID, job.PublicID, w.workerID, 45, w.clock().UTC()); err != nil {
		return &processingError{Code: CodeJobUpdateFailed, Message: "识别任务状态更新失败", Retryable: true, Cause: err}
	}
	input := recognition.Input{MIMEType: detectedMIME(data)}
	if strings.HasPrefix(input.MIMEType, "text/") {
		input.Text = string(data)
	} else {
		input.Data = data
	}
	result, err := w.provider.Recognize(ctx, input)
	if err != nil {
		return providerProcessingError(err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if result == nil {
		return &processingError{Code: CodeRecognitionFailed, Message: "识别服务返回无效结果", Retryable: false}
	}
	for _, candidate := range result.Candidates {
		if err := ctx.Err(); err != nil {
			return err
		}
		occurredAt := candidate.OccurredAt.UTC()
		_, err = w.repository.CreateDraft(ctx, job.AccountID, bookPublicID, job.PublicID, w.workerID, financeingestion.DraftInput{
			Merchant:         candidate.Merchant,
			Note:             candidate.Note,
			AmountFen:        candidate.AmountFen,
			OccurredAt:       &occurredAt,
			AccountPublicID:  candidate.AccountPublicID,
			CategoryPublicID: candidate.CategoryPublicID,
			ConfidenceBPS:    candidate.ConfidenceBPS,
			DuplicateOf:      candidate.DuplicateOf,
			Selected:         true,
		})
		if err != nil {
			return &processingError{Code: CodeDraftWriteFailed, Message: "识别草稿写入失败", Retryable: false, Cause: err}
		}
	}
	if err := w.repository.MarkJobNeedsReview(ctx, job.AccountID, bookPublicID, job.PublicID, w.workerID, w.clock().UTC()); err != nil {
		return &processingError{Code: CodeJobUpdateFailed, Message: "识别任务状态更新失败", Retryable: true, Cause: err}
	}
	if retention == recognition.RetentionDeleteAfterProcessing {
		if err := w.storage.Delete(ctx, job.AccountID, job.BookID, job.StorageKey); err != nil && !errors.Is(err, financestorage.ErrObjectNotFound) {
			_ = level.Warn(w.logger).Log("service", "financerecognitionworker", "action", "delete_source", "jobId", job.PublicID, "errorCode", CodeSourceCleanup)
		}
	}
	return nil
}

func (w *Worker) handleFailure(ctx context.Context, job types.FinanceIngestionJob, err error) {
	var heartbeatErr *leaseHeartbeatError
	if errors.As(err, &heartbeatErr) {
		_ = level.Warn(w.logger).Log("service", "financerecognitionworker", "action", "lease_heartbeat", "jobId", job.PublicID, "errorCode", CodeJobUpdateFailed)
		return
	}
	failure := asProcessingError(err)
	if failure.Retryable && job.Attempt < w.maxAttempts {
		_ = level.Warn(w.logger).Log("service", "financerecognitionworker", "action", "retry", "jobId", job.PublicID, "accountId", job.AccountID, "attempt", job.Attempt, "errorCode", failure.Code)
		return
	}
	bookPublicID, resolveErr := w.bookResolver.ResolveBookPublicID(ctx, job.AccountID, job.BookID)
	if resolveErr != nil {
		_ = level.Error(w.logger).Log("service", "financerecognitionworker", "action", "fail_job", "jobId", job.PublicID, "accountId", job.AccountID, "errorCode", CodeJobUpdateFailed)
		return
	}
	if failErr := w.repository.FailJob(ctx, job.AccountID, bookPublicID, job.PublicID, w.workerID, failure.Code, failure.Message, w.clock().UTC()); failErr != nil {
		_ = level.Error(w.logger).Log("service", "financerecognitionworker", "action", "fail_job", "jobId", job.PublicID, "accountId", job.AccountID, "errorCode", CodeJobUpdateFailed)
		return
	}
	if deleteErr := w.storage.Delete(ctx, job.AccountID, job.BookID, job.StorageKey); deleteErr != nil && !errors.Is(deleteErr, financestorage.ErrObjectNotFound) {
		_ = level.Warn(w.logger).Log("service", "financerecognitionworker", "action", "delete_failed_source", "jobId", job.PublicID, "errorCode", CodeSourceCleanup)
	}
}

type processingError struct {
	Code      string
	Message   string
	Retryable bool
	Cause     error
}

func (e *processingError) Error() string { return e.Message }
func (e *processingError) Unwrap() error { return e.Cause }

func asProcessingError(err error) *processingError {
	var processing *processingError
	if errors.As(err, &processing) {
		return processing
	}
	return &processingError{Code: CodeRecognitionFailed, Message: "识别处理失败", Retryable: true, Cause: err}
}

func providerProcessingError(err error) error {
	var providerErr *recognition.ProviderError
	if errors.As(err, &providerErr) {
		return &processingError{Code: providerErr.Code, Message: providerErr.Message, Retryable: providerErr.Retryable, Cause: providerErr}
	}
	return &processingError{Code: CodeRecognitionFailed, Message: "识别处理失败", Retryable: true, Cause: err}
}

func detectedMIME(data []byte) string {
	mimeType := http.DetectContentType(data)
	if strings.HasPrefix(mimeType, "text/plain") || strings.HasPrefix(mimeType, "text/csv") {
		return "text/plain"
	}
	if strings.HasPrefix(mimeType, "image/png") {
		return "image/png"
	}
	if strings.HasPrefix(mimeType, "image/jpeg") {
		return "image/jpeg"
	}
	if strings.HasPrefix(mimeType, "application/pdf") {
		return "application/pdf"
	}
	return mimeType
}

func firstError(first, second error) error {
	if first != nil {
		return first
	}
	return second
}
