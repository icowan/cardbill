package financeingestion

import (
	"context"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/icowan/cardbill/internal/repository/types"
)

type Middleware func(Repository) Repository

type logging struct {
	logger  log.Logger
	next    Repository
	traceID string
}

func NewLogging(logger log.Logger, traceID string) Middleware {
	if logger == nil {
		logger = log.NewNopLogger()
	}
	logger = level.Info(log.With(logger, "repository", "financeingestion"))
	return func(next Repository) Repository {
		return &logging{logger: logger, next: next, traceID: traceID}
	}
}

func (l *logging) record(ctx context.Context, begin time.Time, method string, err error, fields ...any) {
	args := []any{"trace_id", ctx.Value(l.traceID), "method", method}
	args = append(args, fields...)
	args = append(args, "took", time.Since(begin), "err", err)
	_ = l.logger.Log(args...)
}

func (l *logging) CreateObject(ctx context.Context, accountID uint, bookPublicID string, input ObjectInput) (object *types.FinanceIngestionObject, err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "CreateObject", err, "account_id", accountID, "book_public_id", bookPublicID, "size_bytes", input.SizeBytes, "mime_type", input.MIMEType)
	}(time.Now())
	return l.next.CreateObject(ctx, accountID, bookPublicID, input)
}

func (l *logging) GetObject(ctx context.Context, accountID uint, bookPublicID, publicID string) (object *types.FinanceIngestionObject, err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "GetObject", err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID)
	}(time.Now())
	return l.next.GetObject(ctx, accountID, bookPublicID, publicID)
}

func (l *logging) DeleteObject(ctx context.Context, accountID uint, bookPublicID, publicID string) (err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "DeleteObject", err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID)
	}(time.Now())
	return l.next.DeleteObject(ctx, accountID, bookPublicID, publicID)
}

func (l *logging) ListExpiredObjects(ctx context.Context, now time.Time, limit int) (objects []types.FinanceIngestionObject, err error) {
	defer func(begin time.Time) { l.record(ctx, begin, "ListExpiredObjects", err, "limit", limit) }(time.Now())
	return l.next.ListExpiredObjects(ctx, now, limit)
}

func (l *logging) DeleteObjectMetadata(ctx context.Context, accountID, bookID uint, publicID string) (err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "DeleteObjectMetadata", err, "account_id", accountID, "book_id", bookID, "public_id", publicID)
	}(time.Now())
	return l.next.DeleteObjectMetadata(ctx, accountID, bookID, publicID)
}

func (l *logging) CreateJob(ctx context.Context, accountID uint, bookPublicID string, input CreateJobInput) (job *types.FinanceIngestionJob, err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "CreateJob", err, "account_id", accountID, "book_public_id", bookPublicID, "kind", input.Kind)
	}(time.Now())
	return l.next.CreateJob(ctx, accountID, bookPublicID, input)
}

func (l *logging) GetJob(ctx context.Context, accountID uint, bookPublicID, publicID string) (job *types.FinanceIngestionJob, err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "GetJob", err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID)
	}(time.Now())
	return l.next.GetJob(ctx, accountID, bookPublicID, publicID)
}

func (l *logging) ListJobs(ctx context.Context, accountID uint, bookPublicID string, status *types.FinanceIngestionJobStatus) (jobs []types.FinanceIngestionJob, err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "ListJobs", err, "account_id", accountID, "book_public_id", bookPublicID, "status", status)
	}(time.Now())
	return l.next.ListJobs(ctx, accountID, bookPublicID, status)
}

func (l *logging) ListJobsByKind(ctx context.Context, accountID uint, bookPublicID string, filter JobListFilter) (jobs []types.FinanceIngestionJob, err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "ListJobsByKind", err, "account_id", accountID, "book_public_id", bookPublicID, "kind", filter.Kind, "status_count", len(filter.Statuses), "limit", filter.Limit)
	}(time.Now())
	return l.next.ListJobsByKind(ctx, accountID, bookPublicID, filter)
}

func (l *logging) LeaseJobs(ctx context.Context, workerID string, now, leaseUntil time.Time, limit int) (jobs []types.FinanceIngestionJob, err error) {
	defer func(begin time.Time) { l.record(ctx, begin, "LeaseJobs", err, "worker_id", workerID, "limit", limit) }(time.Now())
	return l.next.LeaseJobs(ctx, workerID, now, leaseUntil, limit)
}

func (l *logging) LeaseJobsByKind(ctx context.Context, kind types.FinanceIngestionJobKind, workerID string, now, leaseUntil time.Time, limit int) (jobs []types.FinanceIngestionJob, err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "LeaseJobsByKind", err, "kind", kind, "worker_id", workerID, "limit", limit)
	}(time.Now())
	return l.next.LeaseJobsByKind(ctx, kind, workerID, now, leaseUntil, limit)
}

func (l *logging) RenewJobLease(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, now, leaseUntil time.Time) (err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "RenewJobLease", err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID, "worker_id", workerID)
	}(time.Now())
	return l.next.RenewJobLease(ctx, accountID, bookPublicID, publicID, workerID, now, leaseUntil)
}

func (l *logging) ScheduleJobRetry(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, now, nextAttemptAt time.Time) (err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "ScheduleJobRetry", err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID, "worker_id", workerID, "next_attempt_at", nextAttemptAt)
	}(time.Now())
	return l.next.ScheduleJobRetry(ctx, accountID, bookPublicID, publicID, workerID, now, nextAttemptAt)
}

func (l *logging) UpdateJobProgress(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, progress int, now time.Time) (err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "UpdateJobProgress", err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID, "worker_id", workerID, "progress", progress)
	}(time.Now())
	return l.next.UpdateJobProgress(ctx, accountID, bookPublicID, publicID, workerID, progress, now)
}

func (l *logging) MarkJobNeedsReview(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, now time.Time) (err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "MarkJobNeedsReview", err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID, "worker_id", workerID)
	}(time.Now())
	return l.next.MarkJobNeedsReview(ctx, accountID, bookPublicID, publicID, workerID, now)
}

func (l *logging) CompleteJob(ctx context.Context, accountID uint, bookPublicID, publicID, workerID string, now time.Time) (err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "CompleteJob", err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID, "worker_id", workerID)
	}(time.Now())
	return l.next.CompleteJob(ctx, accountID, bookPublicID, publicID, workerID, now)
}

func (l *logging) FailJob(ctx context.Context, accountID uint, bookPublicID, publicID, workerID, errorCode, errorMessage string, now time.Time) (err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "FailJob", err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID, "worker_id", workerID, "error_code", errorCode)
	}(time.Now())
	return l.next.FailJob(ctx, accountID, bookPublicID, publicID, workerID, errorCode, errorMessage, now)
}

func (l *logging) FailLeasedJob(ctx context.Context, accountID uint, publicID, workerID, errorCode, errorMessage string, now time.Time) (err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "FailLeasedJob", err, "account_id", accountID, "public_id", publicID, "worker_id", workerID, "error_code", errorCode)
	}(time.Now())
	return l.next.FailLeasedJob(ctx, accountID, publicID, workerID, errorCode, errorMessage, now)
}

func (l *logging) CancelJob(ctx context.Context, accountID uint, bookPublicID, publicID string, now time.Time) (err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "CancelJob", err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID)
	}(time.Now())
	return l.next.CancelJob(ctx, accountID, bookPublicID, publicID, now)
}

func (l *logging) CreateDraft(ctx context.Context, accountID uint, bookPublicID, jobPublicID, workerID string, input DraftInput) (draft *types.FinanceIngestionDraft, err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "CreateDraft", err, "account_id", accountID, "book_public_id", bookPublicID, "job_public_id", jobPublicID, "worker_id", workerID)
	}(time.Now())
	return l.next.CreateDraft(ctx, accountID, bookPublicID, jobPublicID, workerID, input)
}

func (l *logging) ReplaceDraftsAndMarkJobNeedsReview(ctx context.Context, accountID uint, bookPublicID, jobPublicID, workerID string, inputs []DraftInput, now time.Time) (drafts []types.FinanceIngestionDraft, err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "ReplaceDraftsAndMarkJobNeedsReview", err, "account_id", accountID, "book_public_id", bookPublicID, "job_public_id", jobPublicID, "worker_id", workerID, "draft_count", len(inputs))
	}(time.Now())
	return l.next.ReplaceDraftsAndMarkJobNeedsReview(ctx, accountID, bookPublicID, jobPublicID, workerID, inputs, now)
}

func (l *logging) GetDraft(ctx context.Context, accountID uint, bookPublicID, publicID string) (draft *types.FinanceIngestionDraft, err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "GetDraft", err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID)
	}(time.Now())
	return l.next.GetDraft(ctx, accountID, bookPublicID, publicID)
}

func (l *logging) ListDrafts(ctx context.Context, accountID uint, bookPublicID, jobPublicID string) (drafts []types.FinanceIngestionDraft, err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "ListDrafts", err, "account_id", accountID, "book_public_id", bookPublicID, "job_public_id", jobPublicID)
	}(time.Now())
	return l.next.ListDrafts(ctx, accountID, bookPublicID, jobPublicID)
}

func (l *logging) UpdateDraft(ctx context.Context, accountID uint, bookPublicID, publicID string, expectedVersion int64, input DraftInput) (draft *types.FinanceIngestionDraft, err error) {
	defer func(begin time.Time) {
		l.record(ctx, begin, "UpdateDraft", err, "account_id", accountID, "book_public_id", bookPublicID, "public_id", publicID, "expected_version", expectedVersion)
	}(time.Now())
	return l.next.UpdateDraft(ctx, accountID, bookPublicID, publicID, expectedVersion, input)
}
