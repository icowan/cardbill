package wechatllm

import (
	"context"

	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"

	"github.com/icowan/cardbill/internal/pkg/wechatcallback"
)

type tracing struct {
	next   wechatcallback.LLMHandler
	tracer opentracing.Tracer
}

func (t *tracing) Process(ctx context.Context, openId string, input *wechatcallback.LLMInput) (response string, err error) {
	msgType := ""
	if input != nil {
		msgType = input.MsgType
	}
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "Process", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "services.wechatllm",
	})
	defer func() {
		span.LogKV("openId", openId, "msgType", msgType, "err", err)
		span.SetTag(string(ext.Error), err != nil)
		span.Finish()
	}()
	return t.next.Process(ctx, openId, input)
}

// NewTracing 创建追踪中间件
func NewTracing(otTracer opentracing.Tracer) Middleware {
	return func(next wechatcallback.LLMHandler) wechatcallback.LLMHandler {
		return &tracing{
			next:   next,
			tracer: otTracer,
		}
	}
}
