package wechatmsg

import (
	"context"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"

	"github.com/icowan/cardbill/internal/repository/types"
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
			logger:     log.With(logger, "repository", "wechatmsg"),
			traceIdKey: traceIdKey,
			next:       next,
		}
	}
}

func (l *logging) Create(ctx context.Context, msg *types.WechatMessage) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "Create",
			"msgType", msg.MsgType,
			"fromUserName", msg.FromUserName,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.Create(ctx, msg)
}

func (l *logging) GetByID(ctx context.Context, id uint) (msg *types.WechatMessage, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetByID",
			"id", id,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetByID(ctx, id)
}

func (l *logging) GetByMsgId(ctx context.Context, msgId string) (msg *types.WechatMessage, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetByMsgId",
			"msgId", msgId,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetByMsgId(ctx, msgId)
}

func (l *logging) GetByOpenID(ctx context.Context, openID string, limit int) (msgs []*types.WechatMessage, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetByOpenID",
			"openID", openID,
			"limit", limit,
			"count", len(msgs),
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetByOpenID(ctx, openID, limit)
}

func (l *logging) GetRecentCompletedLLMRounds(ctx context.Context, openID string, limit int) (msgs []*types.WechatMessage, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetRecentCompletedLLMRounds",
			"openID", openID,
			"limit", limit,
			"count", len(msgs),
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetRecentCompletedLLMRounds(ctx, openID, limit)
}

func (l *logging) UpdateProcessStatus(ctx context.Context, id uint, status string) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "UpdateProcessStatus",
			"id", id,
			"status", status,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.UpdateProcessStatus(ctx, id, status)
}

func (l *logging) UpdateReply(ctx context.Context, id uint, replyContent, replyType, status string) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "UpdateReply",
			"id", id,
			"replyType", replyType,
			"status", status,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.UpdateReply(ctx, id, replyContent, replyType, status)
}

func (l *logging) UpdateForwardStatus(ctx context.Context, id uint, forwarded bool) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "UpdateForwardStatus",
			"id", id,
			"forwarded", forwarded,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.UpdateForwardStatus(ctx, id, forwarded)
}

func (l *logging) UpdateLLMResponse(ctx context.Context, id uint, response string) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "UpdateLLMResponse",
			"id", id,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.UpdateLLMResponse(ctx, id, response)
}

func (l *logging) List(ctx context.Context, msgType, eventType string, page, pageSize int) (msgs []*types.WechatMessage, total int64, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "List",
			"msgType", msgType,
			"eventType", eventType,
			"page", page,
			"pageSize", pageSize,
			"total", total,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.List(ctx, msgType, eventType, page, pageSize)
}
