package financeonboarding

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
		return &loggingService{Service: next, logger: log.With(logger, "service", "financeonboarding")}
	}
}

func (l *loggingService) Complete(ctx context.Context, accountID uint, idempotencyKey, bodyHash string, req CompleteRequest) (result *CompleteResponse, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "Complete", "accountId", accountID, "took", time.Since(begin), "err", err)
	}()
	return l.Service.Complete(ctx, accountID, idempotencyKey, bodyHash, req)
}
