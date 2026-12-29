package financereporting

import (
	"context"
	"github.com/go-kit/log"
	"time"
)

type loggingService struct {
	Service
	logger log.Logger
}

func NewLogging(l log.Logger) func(Service) Service {
	return func(n Service) Service {
		return &loggingService{Service: n, logger: log.With(l, "service", "financereporting")}
	}
}
func (l *loggingService) Home(c context.Context, id uint, b string) (v *HomeSnapshot, e error) {
	start := time.Now()
	defer func() {
		_ = l.logger.Log("method", "Home", "accountId", id, "bookId", b, "took", time.Since(start), "err", e)
	}()
	return l.Service.Home(c, id, b)
}
