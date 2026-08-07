package wechat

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
			logger:     log.With(logger, "repository", "wechat"),
			traceIdKey: traceIdKey,
			next:       next,
		}
	}
}

func (l *logging) GetByOpenID(ctx context.Context, openID string) (binding *types.WechatOAuthBinding, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetByOpenID",
			"openID", openID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetByOpenID(ctx, openID)
}

func (l *logging) GetByAccountID(ctx context.Context, accountID uint) (binding *types.WechatOAuthBinding, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetByAccountID",
			"accountID", accountID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetByAccountID(ctx, accountID)
}

func (l *logging) Create(ctx context.Context, binding *types.WechatOAuthBinding) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "Create",
			"openID", binding.OpenID,
			"accountID", binding.AccountID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.Create(ctx, binding)
}

func (l *logging) Update(ctx context.Context, binding *types.WechatOAuthBinding) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "Update",
			"id", binding.ID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.Update(ctx, binding)
}

func (l *logging) Delete(ctx context.Context, id uint) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "Delete",
			"id", id,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.Delete(ctx, id)
}
