package financeimport

import (
	"context"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/icowan/cardbill/internal/repository/types"
)

type loggingService struct {
	Service
	logger log.Logger
}

func NewLogging(logger log.Logger) func(Service) Service {
	return func(next Service) Service {
		if logger == nil {
			logger = log.NewNopLogger()
		}
		return &loggingService{Service: next, logger: level.Info(log.With(logger, "service", "financeimport"))}
	}
}

func (l *loggingService) record(begin time.Time, method string, accountID uint, bookID string, err error, fields ...any) {
	args := []any{"method", method, "account_id", accountID, "book_public_id", bookID, "took", time.Since(begin), "error", err != nil}
	args = append(args, fields...)
	_ = l.logger.Log(args...)
}

func (l *loggingService) Create(ctx context.Context, accountID uint, bookID string, request CreateRequest) (result *JobResponse, err error) {
	begin := time.Now()
	defer func() { l.record(begin, "Create", accountID, bookID, err) }()
	return l.Service.Create(ctx, accountID, bookID, request)
}

func (l *loggingService) GetJob(ctx context.Context, accountID uint, bookID, jobID string) (result *JobResponse, err error) {
	begin := time.Now()
	defer func() { l.record(begin, "GetJob", accountID, bookID, err, "job_public_id", jobID) }()
	return l.Service.GetJob(ctx, accountID, bookID, jobID)
}

func (l *loggingService) Preview(ctx context.Context, accountID uint, bookID, jobID string) (result *PreviewResponse, err error) {
	begin := time.Now()
	defer func() { l.record(begin, "Preview", accountID, bookID, err, "job_public_id", jobID) }()
	return l.Service.Preview(ctx, accountID, bookID, jobID)
}

func (l *loggingService) UpdateMapping(ctx context.Context, accountID uint, bookID, jobID string, request MappingRequest) (result *PreviewResponse, err error) {
	begin := time.Now()
	defer func() { l.record(begin, "UpdateMapping", accountID, bookID, err, "job_public_id", jobID) }()
	return l.Service.UpdateMapping(ctx, accountID, bookID, jobID, request)
}

func (l *loggingService) Confirm(ctx context.Context, accountID uint, bookID, jobID string, request ConfirmRequest) (result *ConfirmResponse, err error) {
	begin := time.Now()
	defer func() {
		l.record(begin, "Confirm", accountID, bookID, err, "job_public_id", jobID, "requested_drafts", len(request.DraftIDs), "imported", resultCount(result))
	}()
	return l.Service.Confirm(ctx, accountID, bookID, jobID, request)
}

func (l *loggingService) Cancel(ctx context.Context, accountID uint, bookID, jobID string) (err error) {
	begin := time.Now()
	defer func() { l.record(begin, "Cancel", accountID, bookID, err, "job_public_id", jobID) }()
	return l.Service.Cancel(ctx, accountID, bookID, jobID)
}

func (l *loggingService) ProcessLeasedJob(ctx context.Context, job types.FinanceIngestionJob, book BookSettings, workerID string) (err error) {
	begin := time.Now()
	defer func() {
		l.record(begin, "ProcessLeasedJob", job.AccountID, book.PublicID, err, "job_public_id", job.PublicID, "worker_id", workerID)
	}()
	return l.Service.ProcessLeasedJob(ctx, job, book, workerID)
}

func (l *loggingService) FailLeasedJob(ctx context.Context, job types.FinanceIngestionJob, book BookSettings, workerID, errorCode, errorMessage string) (err error) {
	begin := time.Now()
	defer func() {
		l.record(begin, "FailLeasedJob", job.AccountID, book.PublicID, err, "job_public_id", job.PublicID, "worker_id", workerID, "error_code", errorCode)
	}()
	return l.Service.FailLeasedJob(ctx, job, book, workerID, errorCode, errorMessage)
}

func resultCount(result *ConfirmResponse) int {
	if result == nil {
		return 0
	}
	return result.Imported
}
