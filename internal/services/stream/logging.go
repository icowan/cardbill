package stream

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
			logger:     log.With(logger, "service", "stream"),
			traceIdKey: traceIdKey,
			next:       next,
		}
	}
}

func (l *logging) Publish(ctx context.Context, messageUUID string, event Event) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "Publish",
			"messageUUID", messageUUID,
			"eventIndex", event.Index,
			"eventType", event.Type,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.Publish(ctx, messageUUID, event)
}

func (l *logging) Subscribe(ctx context.Context, messageUUID string, fromIndex int) (ch <-chan Event, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "Subscribe",
			"messageUUID", messageUUID,
			"fromIndex", fromIndex,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.Subscribe(ctx, messageUUID, fromIndex)
}

func (l *logging) GetEvents(ctx context.Context, messageUUID string, fromIndex int) (events []Event, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetEvents",
			"messageUUID", messageUUID,
			"fromIndex", fromIndex,
			"count", len(events),
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetEvents(ctx, messageUUID, fromIndex)
}

func (l *logging) Close(ctx context.Context, messageUUID string, fullContent string) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "Close",
			"messageUUID", messageUUID,
			"contentLen", len(fullContent),
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.Close(ctx, messageUUID, fullContent)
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
