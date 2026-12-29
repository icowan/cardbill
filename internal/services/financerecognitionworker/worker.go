package financerecognitionworker

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/icowan/cardbill/internal/repository/financeingestion"
	"github.com/icowan/cardbill/internal/repository/types"
	recognition "github.com/icowan/cardbill/internal/services/financerecognition"
	"github.com/icowan/cardbill/internal/services/financestorage"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const (
	defaultPollInterval    = time.Second
	defaultLeaseDuration   = 30 * time.Second
	defaultMaxAttempts     = 5
	defaultConcurrency     = 1
	maxReadSize            = financestorage.MaxObjectSize
	maxReferenceAccounts   = 100
	maxReferenceCategories = 200
)

const (
	CodeSourceMissing             = "source_missing"
	CodeSourceReadFailed          = "source_read_failed"
	CodeRecognitionFailed         = "recognition_failed"
	CodeDraftWriteFailed          = "draft_write_failed"
	CodeJobUpdateFailed           = "job_update_failed"
	CodeSourceCleanup             = "source_cleanup_failed"
	CodeRetentionFailed           = "retention_preference_failed"
	CodeRetentionInvalid          = "retention_preference_invalid"
	CodeReferenceResolutionFailed = "reference_resolution_failed"
	CodeAccessRevoked             = "access_revoked"
	CodeNoTransactionCandidates   = recognition.CodeNoTransactionCandidates
)

type BookPublicIDResolver interface {
	ResolveBookPublicID(ctx context.Context, accountID, bookID uint) (string, error)
}

type ReferenceAccount struct {
	PublicID    string
	Name        string
	Institution string
	Type        string
	LastFour    string
	Aliases     []string
}

type ReferenceCategory struct {
	PublicID string
	Name     string
	Kind     string
}

type ReferenceCatalog struct {
	Accounts   []ReferenceAccount
	Categories []ReferenceCategory
}

type ReferenceResolver interface {
	ResolveReferences(ctx context.Context, accountID uint, bookPublicID string) (ReferenceCatalog, error)
	MatchMerchantCategory(ctx context.Context, accountID uint, bookPublicID, merchant string) (string, error)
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

func WithReferenceResolver(resolver ReferenceResolver) Option {
	return func(worker *Worker) { worker.referenceResolver = resolver }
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
	referenceResolver ReferenceResolver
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
	if worker.repository == nil || worker.storage == nil || worker.provider == nil || worker.bookResolver == nil || worker.retentionResolver == nil || worker.referenceResolver == nil {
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
	type processResult struct {
		job      types.FinanceIngestionJob
		err      error
		duration time.Duration
	}
	results := make(chan processResult, len(jobs))
	var waitGroup sync.WaitGroup
	for _, job := range jobs {
		job := job
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			startedAt := time.Now()
			err := w.processLeasedJob(ctx, job)
			duration := time.Since(startedAt)
			if err != nil && ctx.Err() == nil {
				w.handleFailure(ctx, job, err, duration)
			}
			results <- processResult{job: job, err: err, duration: duration}
		}()
	}
	waitGroup.Wait()
	close(results)
	processed := 0
	for result := range results {
		processed++
		if result.err != nil {
			if ctx.Err() != nil {
				return processed, ctx.Err()
			}
			continue
		}
		_ = level.Info(w.logger).Log("service", "financerecognitionworker", "action", "complete", "jobId", result.job.PublicID, "accountId", result.job.AccountID, "attempt", result.job.Attempt, "duration", result.duration)
	}
	return processed, nil
}

func (w *Worker) processLeasedJob(ctx context.Context, job types.FinanceIngestionJob) (err error) {
	if w.tracer != nil {
		ctx, span := w.tracer.Start(ctx, "financerecognitionworker.Process", trace.WithAttributes(
			attribute.Int64("account.id", int64(job.AccountID)),
			attribute.String("recognition.job_id", job.PublicID),
			attribute.Int("recognition.attempt", job.Attempt),
		))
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
	catalog, err := w.referenceResolver.ResolveReferences(ctx, job.AccountID, bookPublicID)
	if err != nil {
		return &processingError{Code: CodeReferenceResolutionFailed, Message: "识别引用读取失败", Retryable: true, Cause: err}
	}
	references, accountRefs, categoryRefs, categoriesByID, expenseCategoriesByName := buildProviderReferences(catalog)
	input := recognition.Input{MIMEType: detectedMIME(data)}
	input.References = references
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
	if len(result.Candidates) == 0 {
		return &processingError{Code: CodeNoTransactionCandidates, Message: "没有识别到可入账交易", Retryable: false}
	}
	draftInputs := make([]financeingestion.DraftInput, 0, len(result.Candidates))
	for _, candidate := range result.Candidates {
		if err := ctx.Err(); err != nil {
			return err
		}
		occurredAt := candidate.OccurredAt.UTC()
		accountPublicID := accountRefs[candidate.AccountRef]
		categoryPublicID, suggestedCategoryName, resolveErr := w.resolveCategory(ctx, job.AccountID, bookPublicID, candidate, categoryRefs, categoriesByID, expenseCategoriesByName)
		if resolveErr != nil {
			return &processingError{Code: CodeReferenceResolutionFailed, Message: "商户分类规则读取失败", Retryable: true, Cause: resolveErr}
		}
		draftInputs = append(draftInputs, financeingestion.DraftInput{
			Kind:                  types.FinanceTransactionKind(candidate.Kind),
			Merchant:              candidate.Merchant,
			Note:                  candidate.Note,
			AmountFen:             candidate.AmountFen,
			OccurredAt:            &occurredAt,
			AccountPublicID:       accountPublicID,
			CategoryPublicID:      categoryPublicID,
			SuggestedCategoryName: suggestedCategoryName,
			ConfidenceBPS:         candidate.ConfidenceBPS,
			Selected:              true,
		})
	}
	if _, err := w.repository.ReplaceDraftsAndMarkJobNeedsReview(ctx, job.AccountID, bookPublicID, job.PublicID, w.workerID, draftInputs, w.clock().UTC()); err != nil {
		return &processingError{Code: CodeDraftWriteFailed, Message: "识别草稿写入失败", Retryable: !errors.Is(err, financeingestion.ErrValidation), Cause: err}
	}
	if retention == recognition.RetentionDeleteAfterProcessing {
		if err := w.storage.Delete(ctx, job.AccountID, job.BookID, job.StorageKey); err != nil && !errors.Is(err, financestorage.ErrObjectNotFound) {
			_ = level.Warn(w.logger).Log("service", "financerecognitionworker", "action", "delete_source", "jobId", job.PublicID, "errorCode", CodeSourceCleanup)
		}
	}
	return nil
}

func buildProviderReferences(catalog ReferenceCatalog) (recognition.ReferenceContext, map[string]string, map[string]ReferenceCategory, map[string]ReferenceCategory, map[string]string) {
	references := recognition.ReferenceContext{
		Accounts:   make([]recognition.AccountReference, 0, min(len(catalog.Accounts), maxReferenceAccounts)),
		Categories: make([]recognition.CategoryReference, 0, min(len(catalog.Categories), maxReferenceCategories)),
	}
	accountRefs := make(map[string]string, min(len(catalog.Accounts), maxReferenceAccounts))
	for i, account := range catalog.Accounts[:min(len(catalog.Accounts), maxReferenceAccounts)] {
		ref := fmt.Sprintf("account_%d", i+1)
		references.Accounts = append(references.Accounts, recognition.AccountReference{
			Ref: ref, Name: account.Name, Institution: account.Institution, Type: account.Type, LastFour: account.LastFour, Aliases: append([]string(nil), account.Aliases...),
		})
		accountRefs[ref] = account.PublicID
	}
	categoryRefs := make(map[string]ReferenceCategory, min(len(catalog.Categories), maxReferenceCategories))
	categoriesByID := make(map[string]ReferenceCategory, len(catalog.Categories))
	expenseCategoriesByName := make(map[string]string, len(catalog.Categories))
	for i, category := range catalog.Categories {
		categoriesByID[category.PublicID] = category
		if category.Kind == "expense" {
			normalized := normalizeCategoryName(category.Name)
			if normalized != "" {
				if _, exists := expenseCategoriesByName[normalized]; !exists {
					expenseCategoriesByName[normalized] = category.PublicID
				}
			}
		}
		if i >= maxReferenceCategories {
			continue
		}
		ref := fmt.Sprintf("category_%d", i+1)
		references.Categories = append(references.Categories, recognition.CategoryReference{Ref: ref, Name: category.Name, Kind: category.Kind})
		categoryRefs[ref] = category
	}
	return references, accountRefs, categoryRefs, categoriesByID, expenseCategoriesByName
}

func (w *Worker) resolveCategory(ctx context.Context, accountID uint, bookPublicID string, candidate recognition.Candidate, categoryRefs, categoriesByID map[string]ReferenceCategory, expenseCategoriesByName map[string]string) (string, string, error) {
	kind := types.FinanceTransactionKind(candidate.Kind)
	if kind != types.FinanceTransactionKindExpense && kind != types.FinanceTransactionKindRefund && kind != types.FinanceTransactionKindIncome {
		return "", "", nil
	}
	wantedKind := "expense"
	if kind == types.FinanceTransactionKindIncome {
		wantedKind = "income"
	}
	if kind != types.FinanceTransactionKindIncome {
		matchedID, err := w.referenceResolver.MatchMerchantCategory(ctx, accountID, bookPublicID, candidate.Merchant)
		if err != nil {
			return "", "", err
		}
		if matchedID != "" {
			if category, ok := categoriesByID[matchedID]; ok && category.Kind == wantedKind {
				return category.PublicID, "", nil
			}
		}
	}
	if category, ok := categoryRefs[candidate.CategoryRef]; ok && category.Kind == wantedKind {
		return category.PublicID, "", nil
	}
	if kind == types.FinanceTransactionKindIncome {
		return "", "", nil
	}
	suggestion := strings.TrimSpace(candidate.SuggestedCategoryName)
	if suggestion == "" {
		return "", "", nil
	}
	normalized := normalizeCategoryName(suggestion)
	if categoryPublicID := expenseCategoriesByName[normalized]; categoryPublicID != "" {
		return categoryPublicID, "", nil
	}
	return "", suggestion, nil
}

func normalizeCategoryName(value string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(value)), ""))
}

func (w *Worker) handleFailure(ctx context.Context, job types.FinanceIngestionJob, err error, duration time.Duration) {
	var heartbeatErr *leaseHeartbeatError
	if errors.As(err, &heartbeatErr) {
		if errors.Is(heartbeatErr, financeingestion.ErrForbidden) {
			w.failRevokedJob(ctx, job, duration)
			return
		}
		_ = level.Warn(w.logger).Log("service", "financerecognitionworker", "action", "lease_heartbeat", "jobId", job.PublicID, "duration", duration, "errorCode", CodeJobUpdateFailed)
		return
	}
	if errors.Is(err, financeingestion.ErrForbidden) {
		w.failRevokedJob(ctx, job, duration)
		return
	}
	failure := asProcessingError(err)
	if failure.Retryable && job.Attempt < w.maxAttempts {
		bookPublicID, resolveErr := w.bookResolver.ResolveBookPublicID(ctx, job.AccountID, job.BookID)
		if resolveErr != nil {
			_ = level.Error(w.logger).Log("service", "financerecognitionworker", "action", "schedule_retry", "jobId", job.PublicID, "accountId", job.AccountID, "attempt", job.Attempt, "duration", duration, "errorCode", CodeJobUpdateFailed)
			return
		}
		now := w.clock().UTC()
		nextAttemptAt := now.Add(retryDelay(job.Attempt))
		if scheduleErr := w.repository.ScheduleJobRetry(ctx, job.AccountID, bookPublicID, job.PublicID, w.workerID, now, nextAttemptAt); scheduleErr != nil {
			_ = level.Error(w.logger).Log("service", "financerecognitionworker", "action", "schedule_retry", "jobId", job.PublicID, "accountId", job.AccountID, "attempt", job.Attempt, "duration", duration, "errorCode", CodeJobUpdateFailed)
			return
		}
		_ = level.Warn(w.logger).Log("service", "financerecognitionworker", "action", "retry", "jobId", job.PublicID, "accountId", job.AccountID, "attempt", job.Attempt, "duration", duration, "httpStatus", failure.HTTPStatus, "errorCode", failure.Code, "nextAttemptAt", nextAttemptAt)
		return
	}
	bookPublicID, resolveErr := w.bookResolver.ResolveBookPublicID(ctx, job.AccountID, job.BookID)
	if resolveErr != nil {
		_ = level.Error(w.logger).Log("service", "financerecognitionworker", "action", "fail_job", "jobId", job.PublicID, "accountId", job.AccountID, "duration", duration, "errorCode", CodeJobUpdateFailed)
		return
	}
	if failErr := w.repository.FailJob(ctx, job.AccountID, bookPublicID, job.PublicID, w.workerID, failure.Code, failure.Message, w.clock().UTC()); failErr != nil {
		_ = level.Error(w.logger).Log("service", "financerecognitionworker", "action", "fail_job", "jobId", job.PublicID, "accountId", job.AccountID, "duration", duration, "errorCode", CodeJobUpdateFailed)
		return
	}
	if deleteErr := w.storage.Delete(ctx, job.AccountID, job.BookID, job.StorageKey); deleteErr != nil && !errors.Is(deleteErr, financestorage.ErrObjectNotFound) {
		_ = level.Warn(w.logger).Log("service", "financerecognitionworker", "action", "delete_failed_source", "jobId", job.PublicID, "errorCode", CodeSourceCleanup)
	}
	_ = level.Warn(w.logger).Log("service", "financerecognitionworker", "action", "failed", "jobId", job.PublicID, "accountId", job.AccountID, "attempt", job.Attempt, "duration", duration, "httpStatus", failure.HTTPStatus, "errorCode", failure.Code)
}

func (w *Worker) failRevokedJob(ctx context.Context, job types.FinanceIngestionJob, duration time.Duration) {
	if err := w.repository.FailLeasedJob(ctx, job.AccountID, job.PublicID, w.workerID, CodeAccessRevoked, "识别任务权限已失效", w.clock().UTC()); err != nil {
		_ = level.Error(w.logger).Log("service", "financerecognitionworker", "action", "fail_revoked_job", "jobId", job.PublicID, "accountId", job.AccountID, "duration", duration, "errorCode", CodeJobUpdateFailed)
		return
	}
	if err := w.storage.Delete(ctx, job.AccountID, job.BookID, job.StorageKey); err != nil && !errors.Is(err, financestorage.ErrObjectNotFound) {
		_ = level.Warn(w.logger).Log("service", "financerecognitionworker", "action", "delete_failed_source", "jobId", job.PublicID, "errorCode", CodeSourceCleanup)
	}
	_ = level.Warn(w.logger).Log("service", "financerecognitionworker", "action", "failed", "jobId", job.PublicID, "accountId", job.AccountID, "duration", duration, "errorCode", CodeAccessRevoked)
}

type processingError struct {
	Code       string
	Message    string
	Retryable  bool
	HTTPStatus int
	Cause      error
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
		return &processingError{Code: providerErr.Code, Message: providerErr.Message, Retryable: providerErr.Retryable, HTTPStatus: providerErr.HTTPStatus, Cause: providerErr}
	}
	return &processingError{Code: CodeRecognitionFailed, Message: "识别处理失败", Retryable: true, Cause: err}
}

func retryDelay(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	if attempt > 4 {
		attempt = 4
	}
	return time.Duration(1<<attempt) * time.Second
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
