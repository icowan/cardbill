package financeprivacy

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
		return &loggingService{Service: next, logger: log.With(logger, "service", "financeprivacy")}
	}
}

func (l *loggingService) Get(ctx context.Context, accountID uint) (result *Preferences, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "Get", "accountId", accountID, "took", time.Since(begin), "err", err)
	}()
	return l.Service.Get(ctx, accountID)
}

func (l *loggingService) Update(ctx context.Context, accountID uint, req UpdateRequest) (result *Preferences, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "Update", "accountId", accountID, "took", time.Since(begin), "err", err)
	}()
	return l.Service.Update(ctx, accountID, req)
}
