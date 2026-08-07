package email

import (
	"context"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
)

type logging struct {
	logger  log.Logger
	next    Service
	traceId string
}

func (l *logging) Send(ctx context.Context, req SendRequest) (err error) {
	defer func(begin time.Time) {
		_ = l.logger.Log(
			l.traceId, ctx.Value(l.traceId),
			"method", "Send",
			"to", req.To,
			"subject", req.Subject,
			"attachments", len(req.Attachments),
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.Send(ctx, req)
}

func (l *logging) SendBatch(ctx context.Context, req BatchSendRequest) (res *BatchSendResult, err error) {
	defer func(begin time.Time) {
		var success, failed int
		if res != nil {
			success = res.Success
			failed = res.Failed
		}
		_ = l.logger.Log(
			l.traceId, ctx.Value(l.traceId),
			"method", "SendBatch",
			"total", len(req.Recipients),
			"concurrency", req.Concurrency,
			"success", success,
			"failed", failed,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.SendBatch(ctx, req)
}

// NewLogging 创建日志中间件
func NewLogging(logger log.Logger, traceId string) Middleware {
	logger = log.With(logger, "api.email", "logging")
	return func(next Service) Service {
		return &logging{
			logger:  level.Info(logger),
			next:    next,
			traceId: traceId,
		}
	}
}
