package streamcache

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

func (t *tracing) InitStream(ctx context.Context, messageUUID string, meta StreamMeta) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "streamcache.InitStream")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	return t.next.InitStream(ctx, messageUUID, meta)
}

func (t *tracing) AppendChunk(ctx context.Context, messageUUID string, chunk StreamChunk) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "streamcache.AppendChunk")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	span.SetTag("chunk_index", chunk.Index)
	return t.next.AppendChunk(ctx, messageUUID, chunk)
}

func (t *tracing) GetChunks(ctx context.Context, messageUUID string, fromIndex int) ([]StreamChunk, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "streamcache.GetChunks")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	span.SetTag("from_index", fromIndex)
	return t.next.GetChunks(ctx, messageUUID, fromIndex)
}

func (t *tracing) GetAllChunks(ctx context.Context, messageUUID string) ([]StreamChunk, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "streamcache.GetAllChunks")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	return t.next.GetAllChunks(ctx, messageUUID)
}

func (t *tracing) GetStatus(ctx context.Context, messageUUID string) (StreamStatus, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "streamcache.GetStatus")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	return t.next.GetStatus(ctx, messageUUID)
}

func (t *tracing) SetStatus(ctx context.Context, messageUUID string, status StreamStatus) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "streamcache.SetStatus")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	span.SetTag("status", string(status))
	return t.next.SetStatus(ctx, messageUUID, status)
}

func (t *tracing) GetMeta(ctx context.Context, messageUUID string) (*StreamMeta, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "streamcache.GetMeta")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	return t.next.GetMeta(ctx, messageUUID)
}

func (t *tracing) GetFullContent(ctx context.Context, messageUUID string) (string, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "streamcache.GetFullContent")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	return t.next.GetFullContent(ctx, messageUUID)
}

func (t *tracing) SetFullContent(ctx context.Context, messageUUID string, content string) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "streamcache.SetFullContent")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	return t.next.SetFullContent(ctx, messageUUID, content)
}

func (t *tracing) GetChunkCount(ctx context.Context, messageUUID string) (int64, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "streamcache.GetChunkCount")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	return t.next.GetChunkCount(ctx, messageUUID)
}

func (t *tracing) Exists(ctx context.Context, messageUUID string) (bool, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "streamcache.Exists")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	return t.next.Exists(ctx, messageUUID)
}

func (t *tracing) Delete(ctx context.Context, messageUUID string) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "streamcache.Delete")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	return t.next.Delete(ctx, messageUUID)
}

func (t *tracing) PublishStop(ctx context.Context, messageUUID string) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "streamcache.PublishStop")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	return t.next.PublishStop(ctx, messageUUID)
}

func (t *tracing) SubscribeStop(ctx context.Context) (<-chan string, func(), error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "streamcache.SubscribeStop")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	return t.next.SubscribeStop(ctx)
}

func (t *tracing) RefreshExpiration(ctx context.Context, messageUUID string) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "streamcache.RefreshExpiration")
	defer span.Finish()
	ext.DBType.Set(span, "redis")
	span.SetTag("message_uuid", messageUUID)
	return t.next.RefreshExpiration(ctx, messageUUID)
}
