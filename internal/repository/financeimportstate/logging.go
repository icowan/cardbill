package financeimportstate

import (
	"context"
	"time"

	"github.com/go-kit/log"
)

type loggingRepository struct {
	Repository
	logger log.Logger
}

func NewLogging(logger log.Logger) func(Repository) Repository {
	return func(next Repository) Repository {
		if logger == nil {
			logger = log.NewNopLogger()
		}
		return &loggingRepository{Repository: next, logger: logger}
	}
}

func (r *loggingRepository) Load(ctx context.Context, accountID uint, bookID, jobID string) (state State, err error) {
	begin := time.Now()
	defer func() { r.record("Load", accountID, bookID, jobID, len(state.Payload), begin, err) }()
	return r.Repository.Load(ctx, accountID, bookID, jobID)
}

func (r *loggingRepository) Save(ctx context.Context, accountID uint, bookID, jobID string, state State) (err error) {
	begin := time.Now()
	defer func() { r.record("Save", accountID, bookID, jobID, len(state.Payload), begin, err) }()
	return r.Repository.Save(ctx, accountID, bookID, jobID, state)
}

func (r *loggingRepository) Delete(ctx context.Context, accountID uint, bookID, jobID string) (err error) {
	begin := time.Now()
	defer func() { r.record("Delete", accountID, bookID, jobID, 0, begin, err) }()
	return r.Repository.Delete(ctx, accountID, bookID, jobID)
}

func (r *loggingRepository) record(method string, accountID uint, bookID, jobID string, payloadBytes int, begin time.Time, err error) {
	_ = r.logger.Log("repository", "financeimportstate", "method", method, "account_id", accountID, "book_public_id", bookID, "job_public_id", jobID, "payload_bytes", payloadBytes, "took", time.Since(begin), "error", err != nil)
}
