package financerecognition

import (
	"context"
	"strings"
	"time"

	"github.com/go-kit/log"
	"github.com/icowan/cardbill/internal/encode"
	"github.com/pkg/errors"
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
		return &loggingService{Service: next, logger: log.With(logger, "service", "financerecognition")}
	}
}

func (l *loggingService) CreateJob(ctx context.Context, accountID uint, bookID string, input CreateInput) (result *JobResponse, err error) {
	begin := time.Now()
	defer func() {
		l.record("CreateJob", accountID, bookID, "", begin, err, "source", input.Source, "source_bytes", len(input.Data), "has_text", strings.TrimSpace(input.Text) != "")
	}()
	return l.Service.CreateJob(ctx, accountID, bookID, input)
}

func (l *loggingService) ListJobs(ctx context.Context, accountID uint, bookID string, request ListJobsRequest) (result []JobSummaryResponse, err error) {
	begin := time.Now()
	defer func() {
		l.record("ListJobs", accountID, bookID, "", begin, err, "status_count", len(request.Statuses), "limit", request.Limit, "result_count", len(result))
	}()
	return l.Service.ListJobs(ctx, accountID, bookID, request)
}

func (l *loggingService) GetJob(ctx context.Context, accountID uint, bookID, jobID string) (result *JobResponse, err error) {
	begin := time.Now()
	defer func() { l.record("GetJob", accountID, bookID, jobID, begin, err) }()
	return l.Service.GetJob(ctx, accountID, bookID, jobID)
}

func (l *loggingService) CancelJob(ctx context.Context, accountID uint, bookID, jobID string) (result *JobResponse, err error) {
	begin := time.Now()
	defer func() { l.record("CancelJob", accountID, bookID, jobID, begin, err) }()
	return l.Service.CancelJob(ctx, accountID, bookID, jobID)
}

func (l *loggingService) UpdateDraft(ctx context.Context, accountID uint, bookID, jobID, draftID string, patch DraftPatchRequest) (result *DraftResponse, err error) {
	begin := time.Now()
	defer func() { l.record("UpdateDraft", accountID, bookID, jobID, begin, err, "draft_id", draftID) }()
	return l.Service.UpdateDraft(ctx, accountID, bookID, jobID, draftID, patch)
}

func (l *loggingService) Confirm(ctx context.Context, accountID uint, bookID, jobID string, request ConfirmRequest) (result *ConfirmResponse, err error) {
	begin := time.Now()
	defer func() {
		l.record("Confirm", accountID, bookID, jobID, begin, err, "draft_count", len(request.DraftIDs))
	}()
	return l.Service.Confirm(ctx, accountID, bookID, jobID, request)
}

func (l *loggingService) record(method string, accountID uint, bookID, jobID string, begin time.Time, err error, fields ...interface{}) {
	args := []interface{}{"method", method, "accountId", accountID, "bookId", bookID, "took", time.Since(begin), "errorCode", errorCode(err)}
	if jobID != "" {
		args = append(args, "jobId", jobID)
	}
	args = append(args, fields...)
	_ = l.logger.Log(args...)
}

func errorCode(err error) string {
	if err == nil {
		return ""
	}
	var financeErr *encode.FinanceError
	if errors.As(err, &financeErr) {
		return string(financeErr.Code)
	}
	return string(encode.FinanceInternal)
}
