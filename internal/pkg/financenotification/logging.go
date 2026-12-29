package financenotification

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
		return &loggingService{Service: next, logger: log.With(logger, "service", "financenotification")}
	}
}

func (l *loggingService) Get(ctx context.Context, accountID uint, bookID string) (result *PreferencesResponse, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "Get", "accountId", accountID, "bookId", bookID, "took", time.Since(begin), "err", err)
	}()
	return l.Service.Get(ctx, accountID, bookID)
}
func (l *loggingService) Update(ctx context.Context, accountID uint, bookID string, req PreferencesRequest) (result *PreferencesResponse, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "Update", "accountId", accountID, "bookId", bookID, "took", time.Since(begin), "err", err)
	}()
	return l.Service.Update(ctx, accountID, bookID, req)
}
func (l *loggingService) Authorize(ctx context.Context, accountID uint, req AuthorizeRequest) (result *AuthorizationResponse, err error) {
	begin := time.Now()
	defer func() {
		_ = l.logger.Log("method", "Authorize", "accountId", accountID, "decisionCount", len(req.Decisions), "took", time.Since(begin), "err", err)
	}()
	return l.Service.Authorize(ctx, accountID, req)
}
