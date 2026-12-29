package streamcache

import (
	"context"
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
			logger:     log.With(logger, "service", "streamcache"),
			traceIdKey: traceIdKey,
			next:       next,
		}
	}
}

func (l *logging) InitStream(ctx context.Context, messageUUID string, meta StreamMeta) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "InitStream",
			"messageUUID", messageUUID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.InitStream(ctx, messageUUID, meta)
}

func (l *logging) AppendChunk(ctx context.Context, messageUUID string, chunk StreamChunk) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "AppendChunk",
			"messageUUID", messageUUID,
			"chunkIndex", chunk.Index,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.AppendChunk(ctx, messageUUID, chunk)
}

func (l *logging) GetChunks(ctx context.Context, messageUUID string, fromIndex int) (chunks []StreamChunk, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetChunks",
			"messageUUID", messageUUID,
			"fromIndex", fromIndex,
			"count", len(chunks),
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetChunks(ctx, messageUUID, fromIndex)
}

func (l *logging) GetAllChunks(ctx context.Context, messageUUID string) (chunks []StreamChunk, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetAllChunks",
			"messageUUID", messageUUID,
			"count", len(chunks),
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetAllChunks(ctx, messageUUID)
}

func (l *logging) GetStatus(ctx context.Context, messageUUID string) (status StreamStatus, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetStatus",
			"messageUUID", messageUUID,
			"status", status,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetStatus(ctx, messageUUID)
}

func (l *logging) SetStatus(ctx context.Context, messageUUID string, status StreamStatus) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "SetStatus",
			"messageUUID", messageUUID,
			"status", status,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.SetStatus(ctx, messageUUID, status)
}

func (l *logging) GetMeta(ctx context.Context, messageUUID string) (meta *StreamMeta, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetMeta",
			"messageUUID", messageUUID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetMeta(ctx, messageUUID)
}

func (l *logging) GetFullContent(ctx context.Context, messageUUID string) (content string, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetFullContent",
			"messageUUID", messageUUID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetFullContent(ctx, messageUUID)
}

func (l *logging) SetFullContent(ctx context.Context, messageUUID string, content string) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "SetFullContent",
			"messageUUID", messageUUID,
			"contentLen", len(content),
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.SetFullContent(ctx, messageUUID, content)
}

func (l *logging) GetChunkCount(ctx context.Context, messageUUID string) (count int64, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetChunkCount",
			"messageUUID", messageUUID,
			"count", count,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetChunkCount(ctx, messageUUID)
}

func (l *logging) Exists(ctx context.Context, messageUUID string) (exists bool, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "Exists",
			"messageUUID", messageUUID,
			"exists", exists,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.Exists(ctx, messageUUID)
}

func (l *logging) Delete(ctx context.Context, messageUUID string) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "Delete",
			"messageUUID", messageUUID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.Delete(ctx, messageUUID)
}

func (l *logging) PublishStop(ctx context.Context, messageUUID string) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "PublishStop",
			"messageUUID", messageUUID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.PublishStop(ctx, messageUUID)
}

func (l *logging) SubscribeStop(ctx context.Context) (ch <-chan string, cleanup func(), err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "SubscribeStop",
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.SubscribeStop(ctx)
}

func (l *logging) RefreshExpiration(ctx context.Context, messageUUID string) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "RefreshExpiration",
			"messageUUID", messageUUID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.RefreshExpiration(ctx, messageUUID)
}
