package wechatcallback

import (
	"context"
	"net/http"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
)

type logging struct {
	logger     log.Logger
	traceIdKey string
	next       Service
}

// NewLogging 创建日志装饰器
func NewLogging(logger log.Logger, traceIdKey string) func(Service) Service {
	return func(next Service) Service {
		return &logging{
			logger:     log.With(logger, "pkg", "wechatcallback"),
			traceIdKey: traceIdKey,
			next:       next,
		}
	}
}

func (l *logging) VerifyServer(ctx context.Context, req ServerVerifyRequest) (echostr string, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "VerifyServer",
			"timestamp", req.Timestamp,
			"nonce", req.Nonce,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.VerifyServer(ctx, req)
}

func (l *logging) HandleMessage(ctx context.Context, openId string, msg *WechatMessage, rawXML string) (res *HandleMessageResponse, err error) {
	msgType, eventType := "", ""
	if msg != nil {
		msgType = msg.MsgType
		eventType = msg.Event
	}
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "HandleMessage",
			"openId", openId,
			"msgType", msgType,
			"eventType", eventType,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.HandleMessage(ctx, openId, msg, rawXML)
}

func (l *logging) ServeHTTP(ctx context.Context, r *http.Request) (resp *http.Response, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "ServeHTTP",
			"httpMethod", r.Method,
			"path", r.URL.Path,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.ServeHTTP(ctx, r)
}
