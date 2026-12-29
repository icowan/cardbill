package financeingestion

import (
	"context"
	"time"

	"github.com/icowan/cardbill/internal/repository/types"
	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"
)

type tracing struct {
	next   Repository
	tracer opentracing.Tracer
}

func NewTracing(tracer opentracing.Tracer) Middleware {
	return func(next Repository) Repository {
		if tracer == nil {
			return next
		}
		return &tracing{next: next, tracer: tracer}
	}
}

func (t *tracing) start(ctx context.Context, operation string) (opentracing.Span, context.Context) {
	return opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, operation, opentracing.Tag{Key: string(ext.Component), Value: "repository.financeingestion"})
}

func finishSpan(span opentracing.Span, err error, fields ...any) {
	args := append(fields, "err", err)
	span.LogKV(args...)
	span.Finish()
}

func (t *tracing) CreateObject(ctx context.Context, accountID uint, bookPublicID string, input ObjectInput) (object *types.FinanceIngestionObject, err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.CreateObject")
	defer func() {
		finishSpan(span, err, "account_id", accountID, "book_public_id", bookPublicID, "size_bytes", input.SizeBytes)
	}()
	return t.next.CreateObject(spanCtx, accountID, bookPublicID, input)
}

func (t *tracing) GetObject(ctx context.Context, accountID uint, bookPublicID, publicID string) (object *types.FinanceIngestionObject, err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.GetObject")
	defer func() {
		finishSpan(span, err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID)
	}()
	return t.next.GetObject(spanCtx, accountID, bookPublicID, publicID)
}

func (t *tracing) DeleteObject(ctx context.Context, accountID uint, bookPublicID, publicID string) (err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.DeleteObject")
	defer func() {
		finishSpan(span, err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID)
	}()
	return t.next.DeleteObject(spanCtx, accountID, bookPublicID, publicID)
}

func (t *tracing) ListExpiredObjects(ctx context.Context, now time.Time, limit int) (objects []types.FinanceIngestionObject, err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.ListExpiredObjects")
	defer func() { finishSpan(span, err, "limit", limit) }()
	return t.next.ListExpiredObjects(spanCtx, now, limit)
}

func (t *tracing) DeleteObjectMetadata(ctx context.Context, accountID, bookID uint, publicID string) (err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.DeleteObjectMetadata")
	defer func() { finishSpan(span, err, "account_id", accountID, "book_id", bookID, "public_id", publicID) }()
	return t.next.DeleteObjectMetadata(spanCtx, accountID, bookID, publicID)
}

func (t *tracing) CreateJob(ctx context.Context, accountID uint, bookPublicID string, input CreateJobInput) (job *types.FinanceIngestionJob, err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.CreateJob")
	defer func() {
		finishSpan(span, err, "account_id", accountID, "book_public_id", bookPublicID, "kind", input.Kind)
	}()
	return t.next.CreateJob(spanCtx, accountID, bookPublicID, input)
}

func (t *tracing) GetJob(ctx context.Context, accountID uint, bookPublicID, publicID string) (job *types.FinanceIngestionJob, err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.GetJob")
	defer func() {
		finishSpan(span, err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID)
	}()
	return t.next.GetJob(spanCtx, accountID, bookPublicID, publicID)
}

func (t *tracing) ListJobs(ctx context.Context, accountID uint, bookPublicID string, status *types.FinanceIngestionJobStatus) (jobs []types.FinanceIngestionJob, err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.ListJobs")
	defer func() { finishSpan(span, err, "account_id", accountID, "book_public_id", bookPublicID) }()
	return t.next.ListJobs(spanCtx, accountID, bookPublicID, status)
}

func (t *tracing) ListJobsByKind(ctx context.Context, accountID uint, bookPublicID string, filter JobListFilter) (jobs []types.FinanceIngestionJob, err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.ListJobsByKind")
	defer func() {
		finishSpan(span, err, "account_id", accountID, "book_public_id", bookPublicID, "kind", filter.Kind, "status_count", len(filter.Statuses), "limit", filter.Limit)
	}()
	return t.next.ListJobsByKind(spanCtx, accountID, bookPublicID, filter)
}

func (t *tracing) LeaseJobs(ctx context.Context, workerID string, now, leaseUntil time.Time, limit int) (jobs []types.FinanceIngestionJob, err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.LeaseJobs")
	defer func() { finishSpan(span, err, "worker_id", workerID, "limit", limit) }()
	return t.next.LeaseJobs(spanCtx, workerID, now, leaseUntil, limit)
}

func (t *tracing) LeaseJobsByKind(ctx context.Context, kind types.FinanceIngestionJobKind, workerID string, now, leaseUntil time.Time, limit int) (jobs []types.FinanceIngestionJob, err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.LeaseJobsByKind")
	defer func() { finishSpan(span, err, "kind", kind, "worker_id", workerID, "limit", limit) }()
	return t.next.LeaseJobsByKind(spanCtx, kind, workerID, now, leaseUntil, limit)
}

func (t *tracing) RenewJobLease(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, now, leaseUntil time.Time) (err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.RenewJobLease")
	defer func() {
		finishSpan(span, err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID, "worker_id", workerID)
	}()
	return t.next.RenewJobLease(spanCtx, accountID, bookPublicID, publicID, workerID, now, leaseUntil)
}

func (t *tracing) ScheduleJobRetry(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, now, nextAttemptAt time.Time) (err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.ScheduleJobRetry")
	defer func() {
		finishSpan(span, err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID, "worker_id", workerID, "next_attempt_at", nextAttemptAt)
	}()
	return t.next.ScheduleJobRetry(spanCtx, accountID, bookPublicID, publicID, workerID, now, nextAttemptAt)
}

func (t *tracing) UpdateJobProgress(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, progress int, now time.Time) (err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.UpdateJobProgress")
	defer func() {
		finishSpan(span, err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID, "progress", progress)
	}()
	return t.next.UpdateJobProgress(spanCtx, accountID, bookPublicID, publicID, workerID, progress, now)
}

func (t *tracing) MarkJobNeedsReview(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, now time.Time) (err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.MarkJobNeedsReview")
	defer func() {
		finishSpan(span, err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID)
	}()
	return t.next.MarkJobNeedsReview(spanCtx, accountID, bookPublicID, publicID, workerID, now)
}

func (t *tracing) CompleteJob(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, now time.Time) (err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.CompleteJob")
	defer func() {
		finishSpan(span, err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID)
	}()
	return t.next.CompleteJob(spanCtx, accountID, bookPublicID, publicID, workerID, now)
}

func (t *tracing) FailJob(ctx context.Context, accountID uint, bookPublicID, publicID, workerID, errorCode, errorMessage string, now time.Time) (err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.FailJob")
	defer func() {
		finishSpan(span, err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID, "error_code", errorCode)
	}()
	return t.next.FailJob(spanCtx, accountID, bookPublicID, publicID, workerID, errorCode, errorMessage, now)
}

func (t *tracing) FailLeasedJob(ctx context.Context, accountID uint, publicID, workerID, errorCode, errorMessage string, now time.Time) (err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.FailLeasedJob")
	defer func() {
		finishSpan(span, err, "account_id", accountID, "public_id", publicID, "error_code", errorCode)
	}()
	return t.next.FailLeasedJob(spanCtx, accountID, publicID, workerID, errorCode, errorMessage, now)
}

func (t *tracing) CancelJob(ctx context.Context, accountID uint, bookPublicID, publicID string, now time.Time) (err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.CancelJob")
	defer func() {
		finishSpan(span, err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID)
	}()
	return t.next.CancelJob(spanCtx, accountID, bookPublicID, publicID, now)
}

func (t *tracing) CreateDraft(ctx context.Context, accountID uint, bookPublicID, jobPublicID, workerID string, input DraftInput) (draft *types.FinanceIngestionDraft, err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.CreateDraft")
	defer func() {
		finishSpan(span, err, "account_id", accountID, "book_public_id", bookPublicID, "job_public_id", jobPublicID, "worker_id", workerID)
	}()
	return t.next.CreateDraft(spanCtx, accountID, bookPublicID, jobPublicID, workerID, input)
}

func (t *tracing) ReplaceDraftsAndMarkJobNeedsReview(ctx context.Context, accountID uint, bookPublicID, jobPublicID, workerID string, inputs []DraftInput, now time.Time) (drafts []types.FinanceIngestionDraft, err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.ReplaceDraftsAndMarkJobNeedsReview")
	defer func() {
		finishSpan(span, err, "account_id", accountID, "book_public_id", bookPublicID, "job_public_id", jobPublicID, "worker_id", workerID, "draft_count", len(inputs))
	}()
	return t.next.ReplaceDraftsAndMarkJobNeedsReview(spanCtx, accountID, bookPublicID, jobPublicID, workerID, inputs, now)
}

func (t *tracing) GetDraft(ctx context.Context, accountID uint, bookPublicID, publicID string) (draft *types.FinanceIngestionDraft, err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.GetDraft")
	defer func() {
		finishSpan(span, err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID)
	}()
	return t.next.GetDraft(spanCtx, accountID, bookPublicID, publicID)
}

func (t *tracing) ListDrafts(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) (drafts []types.FinanceIngestionDraft, err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.ListDrafts")
	defer func() {
		finishSpan(span, err, "account_id", accountID, "book_public_id", bookPublicID, "job_public_id", jobPublicID)
	}()
	return t.next.ListDrafts(spanCtx, accountID, bookPublicID, jobPublicID)
}

func (t *tracing) UpdateDraft(ctx context.Context, accountID uint, bookPublicID, publicID string, expectedVersion int64, input DraftInput) (draft *types.FinanceIngestionDraft, err error) {
	span, spanCtx := t.start(ctx, "repository.financeingestion.UpdateDraft")
	defer func() {
		finishSpan(span, err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID, "expected_version", expectedVersion)
	}()
	return t.next.UpdateDraft(spanCtx, accountID, bookPublicID, publicID, expectedVersion, input)
}
