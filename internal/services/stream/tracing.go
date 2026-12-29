package stream

import (
	"context"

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

func (t *tracing) Publish(ctx context.Context, messageUUID string, event Event) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "stream.Publish")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	span.SetTag("event_index", event.Index)
	span.SetTag("event_type", event.Type)
	return t.next.Publish(ctx, messageUUID, event)
}

func (t *tracing) Subscribe(ctx context.Context, messageUUID string, fromIndex int) (<-chan Event, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "stream.Subscribe")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	span.SetTag("from_index", fromIndex)
	return t.next.Subscribe(ctx, messageUUID, fromIndex)
}

func (t *tracing) GetEvents(ctx context.Context, messageUUID string, fromIndex int) ([]Event, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "stream.GetEvents")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	span.SetTag("from_index", fromIndex)
	return t.next.GetEvents(ctx, messageUUID, fromIndex)
}

func (t *tracing) Close(ctx context.Context, messageUUID string, fullContent string) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "stream.Close")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	return t.next.Close(ctx, messageUUID, fullContent)
}

func (t *tracing) SetFullContent(ctx context.Context, messageUUID string, content string) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "stream.SetFullContent")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	return t.next.SetFullContent(ctx, messageUUID, content)
}

func (t *tracing) GetFullContent(ctx context.Context, messageUUID string) (string, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "stream.GetFullContent")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	return t.next.GetFullContent(ctx, messageUUID)
}

func (t *tracing) PublishStop(ctx context.Context, messageUUID string) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "stream.PublishStop")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	return t.next.PublishStop(ctx, messageUUID)
}

func (t *tracing) SubscribeStop(ctx context.Context) (<-chan string, func(), error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "stream.SubscribeStop")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	return t.next.SubscribeStop(ctx)
}

func (t *tracing) Delete(ctx context.Context, messageUUID string) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "stream.Delete")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	return t.next.Delete(ctx, messageUUID)
}

func (t *tracing) Exists(ctx context.Context, messageUUID string) (bool, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "stream.Exists")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	return t.next.Exists(ctx, messageUUID)
}
