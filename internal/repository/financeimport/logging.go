package financeimport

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
		return &loggingRepository{Repository: next, logger: log.With(logger, "repository", "financeimport")}
	}
}

func (r *loggingRepository) FindDuplicate(ctx context.Context, request DuplicateRequest) (duplicateID string, err error) {
	begin := time.Now()
	defer func() {
		_ = r.logger.Log("method", "FindDuplicate", "account_id", request.AccountID, "book_public_id", request.BookID, "amount_fen", request.AmountFen, "took", time.Since(begin), "error", err != nil)
	}()
	return r.Repository.FindDuplicate(ctx, request)
}
