package financetimeline

import (
	"context"
	"time"

	"github.com/go-kit/log"
)

type loggingService struct {
	Service
	logger log.Logger
}

func NewLogging(logger log.Logger) func(Service) Service {
	return func(next Service) Service {
		return &loggingService{Service: next, logger: log.With(logger, "service", "financetimeline")}
	}
}

func (l *loggingService) Calendar(ctx context.Context, accountID uint, bookPublicID, month string) (res *CalendarResponse, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "Calendar", "accountId", accountID, "bookId", bookPublicID, "month", month, "took", time.Since(begin), "err", err)
	}()
	return l.Service.Calendar(ctx, accountID, bookPublicID, month)
}

func (l *loggingService) Timeline(ctx context.Context, accountID uint, bookPublicID, from, to string, types []string) (res *TimelineResponse, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "Timeline", "accountId", accountID, "bookId", bookPublicID, "from", from, "to", to, "took", time.Since(begin), "err", err)
	}()
	return l.Service.Timeline(ctx, accountID, bookPublicID, from, to, types)
}
