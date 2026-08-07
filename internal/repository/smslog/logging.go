package smslog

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
			logger:     log.With(logger, "repository", "smslog"),
			traceIdKey: traceIdKey,
			next:       next,
		}
	}
}

func (l *logging) Create(ctx context.Context, smsLog *types.SmsLog) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "Create",
			"phone", smsLog.Phone,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.Create(ctx, smsLog)
}

func (l *logging) GetByID(ctx context.Context, id uint) (smsLog *types.SmsLog, err error) {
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

func (l *logging) GetLatest(ctx context.Context, areaCode, phone string, within time.Duration) (smsLog *types.SmsLog, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetLatest",
			"areaCode", areaCode,
			"phone", phone,
			"within", within,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetLatest(ctx, areaCode, phone, within)
}

func (l *logging) GetValid(ctx context.Context, areaCode, phone, code string) (smsLog *types.SmsLog, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetValid",
			"areaCode", areaCode,
			"phone", phone,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetValid(ctx, areaCode, phone, code)
}

func (l *logging) Update(ctx context.Context, smsLog *types.SmsLog) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "Update",
			"id", smsLog.ID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.Update(ctx, smsLog)
}

func (l *logging) CleanExpired(ctx context.Context) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "CleanExpired",
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.CleanExpired(ctx)
}
