package wechatllm

import (
	"context"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"

	"github.com/icowan/cardbill/internal/pkg/wechatcallback"
)

type logging struct {
	logger  log.Logger
	next    wechatcallback.LLMHandler
	traceId string
}

func (l *logging) Process(ctx context.Context, openId string, input *wechatcallback.LLMInput) (response string, err error) {
	msgType := ""
	if input != nil {
		msgType = input.MsgType
	}
	defer func(begin time.Time) {
		_ = l.logger.Log(
			l.traceId, ctx.Value(l.traceId),
			"method", "Process",
			"openId", openId,
			"msgType", msgType,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.Process(ctx, openId, input)
}

// NewLogging 创建日志中间件
func NewLogging(logger log.Logger, traceId string) Middleware {
	logger = log.With(logger, "services.wechatllm", "logging")
	return func(next wechatcallback.LLMHandler) wechatcallback.LLMHandler {
		return &logging{
			logger:  level.Info(logger),
			next:    next,
			traceId: traceId,
		}
	}
}
