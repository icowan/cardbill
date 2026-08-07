package wechatcallback

import (
	"context"
	"net/http"

	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"
)

type tracing struct {
	tracer opentracing.Tracer
	next   Service
}

// NewTracing 创建链路追踪装饰器
func NewTracing(tracer opentracing.Tracer) func(Service) Service {
	return func(next Service) Service {
		return &tracing{
			tracer: tracer,
			next:   next,
		}
	}
}

func (t *tracing) VerifyServer(ctx context.Context, req ServerVerifyRequest) (string, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "pkg.wechatcallback.VerifyServer", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "pkg.wechatcallback",
	})
	defer func() {
		span.SetTag("timestamp", req.Timestamp)
		span.SetTag("nonce", req.Nonce)
		span.Finish()
	}()
	return t.next.VerifyServer(ctx, req)
}

func (t *tracing) HandleMessage(ctx context.Context, openId string, msg *WechatMessage, rawXML string) (*HandleMessageResponse, error) {
	msgType, eventType := "", ""
	if msg != nil {
		msgType = msg.MsgType
		eventType = msg.Event
	}
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "pkg.wechatcallback.HandleMessage", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "pkg.wechatcallback",
	})
	defer func() {
		span.SetTag("open_id", openId)
		span.SetTag("msg_type", msgType)
		span.SetTag("event_type", eventType)
		span.Finish()
	}()
	return t.next.HandleMessage(ctx, openId, msg, rawXML)
}

func (t *tracing) ServeHTTP(ctx context.Context, r *http.Request) (resp *http.Response, err error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "pkg.wechatcallback.ServeHTTP", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "pkg.wechatcallback",
	})
	defer func() {
		span.SetTag("http_method", r.Method)
		span.SetTag("path", r.URL.Path)
		span.SetTag(string(ext.Error), err != nil)
		span.Finish()
	}()
	return t.next.ServeHTTP(ctx, r)
}
