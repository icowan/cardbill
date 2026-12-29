package financetimeline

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
		return &loggingRepository{Repository: next, logger: log.With(logger, "repository", "financetimeline")}
	}
}

func (l *loggingRepository) ListCalendar(ctx context.Context, accountID uint, bookPublicID, month string) (res *Result, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "ListCalendar", "accountId", accountID, "bookId", bookPublicID, "month", month, "took", time.Since(begin), "err", err)
	}()
	return l.Repository.ListCalendar(ctx, accountID, bookPublicID, month)
}

func (l *loggingRepository) ListTimeline(ctx context.Context, accountID uint, bookPublicID, from, to string, types []string) (res *Result, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "ListTimeline", "accountId", accountID, "bookId", bookPublicID, "from", from, "to", to, "took", time.Since(begin), "err", err)
	}()
	return l.Repository.ListTimeline(ctx, accountID, bookPublicID, from, to, types)
}
