package financebook

import (
	"context"
	"github.com/go-kit/log"
	"time"
)

type loggingService struct {
	Service
	logger log.Logger
}

func NewLogging(logger log.Logger) func(Service) Service {
	return func(next Service) Service {
		return &loggingService{Service: next, logger: log.With(logger, "service", "financebook")}
	}
}
func (l *loggingService) List(ctx context.Context, accountID uint) (res []BookResponse, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "List", "accountId", accountID, "took", time.Since(begin), "err", err)
	}()
	return l.Service.List(ctx, accountID)
}
