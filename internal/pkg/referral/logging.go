package referral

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
			logger:     log.With(logger, "pkg", "referral"),
			traceIdKey: traceIdKey,
			next:       next,
		}
	}
}

func (l *logging) GetOrCreateCode(ctx context.Context, accountId uint) (resp *CodeResponse, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetOrCreateCode",
			"accountId", accountId,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetOrCreateCode(ctx, accountId)
}

func (l *logging) GetStats(ctx context.Context, accountId uint) (resp *StatsResponse, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetStats",
			"accountId", accountId,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetStats(ctx, accountId)
}

func (l *logging) GetReferralList(ctx context.Context, accountId uint, req ListRequest) (resp *ListResponse, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetReferralList",
			"accountId", accountId,
			"page", req.Page,
			"pageSize", req.PageSize,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetReferralList(ctx, accountId, req)
}

func (l *logging) GetWechatShareConfig(ctx context.Context, accountId uint, req ShareConfigRequest) (resp *ShareConfigResponse, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetWechatShareConfig",
			"accountId", accountId,
			"url", req.URL,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetWechatShareConfig(ctx, accountId, req)
}

func (l *logging) GetQRCode(ctx context.Context, accountId uint, req QRCodeRequest) (resp *QRCodeResponse, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetQRCode",
			"accountId", accountId,
			"type", req.Type,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetQRCode(ctx, accountId, req)
}
