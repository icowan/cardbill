package financecapability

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
		return &loggingService{Service: next, logger: log.With(logger, "service", "financecapability")}
	}
}

func (s *loggingService) Get(ctx context.Context) (response *Response, err error) {
	startedAt := time.Now()
	defer func() {
		_ = s.logger.Log("method", "Get", "took", time.Since(startedAt), "err", err)
	}()
	return s.Service.Get(ctx)
}
