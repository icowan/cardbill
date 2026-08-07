package email

import (
	"context"

	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"
)

type tracing struct {
	next   Service
	tracer opentracing.Tracer
}

func (t *tracing) Send(ctx context.Context, req SendRequest) (err error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "Send", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "services.email",
	})
	defer func() {
		span.LogKV("to", req.To, "subject", req.Subject, "attachments", len(req.Attachments), "err", err)
		span.SetTag(string(ext.Error), err != nil)
		span.Finish()
	}()
	return t.next.Send(ctx, req)
}

func (t *tracing) SendBatch(ctx context.Context, req BatchSendRequest) (res *BatchSendResult, err error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "SendBatch", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "services.email",
	})
	defer func() {
		var success, failed int
		if res != nil {
			success = res.Success
			failed = res.Failed
		}
		span.LogKV("total", len(req.Recipients), "concurrency", req.Concurrency, "success", success, "failed", failed, "err", err)
		span.SetTag(string(ext.Error), err != nil)
		span.Finish()
	}()
	return t.next.SendBatch(ctx, req)
}

// NewTracing 创建追踪中间件
func NewTracing(otTracer opentracing.Tracer) Middleware {
	return func(next Service) Service {
		return &tracing{
			next:   next,
			tracer: otTracer,
		}
	}
}
