package financesession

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
		return &loggingService{Service: next, logger: log.With(logger, "service", "financesession")}
	}
}
func (l *loggingService) Login(ctx context.Context, req LoginRequest) (res *SessionResponse, err error) {
	begin := time.Now()
	defer func() { _ = l.logger.Log("method", "Login", "took", time.Since(begin), "err", err) }()
	return l.Service.Login(ctx, req)
}
