package referral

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
			logger:     log.With(logger, "repository", "referral"),
			traceIdKey: traceIdKey,
			next:       next,
		}
	}
}

func (l *logging) GetCodeByAccountID(ctx context.Context, accountID uint) (code *types.ReferralCode, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetCodeByAccountID",
			"accountID", accountID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetCodeByAccountID(ctx, accountID)
}

func (l *logging) GetCodeByCode(ctx context.Context, code string) (rc *types.ReferralCode, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetCodeByCode",
			"code", code,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetCodeByCode(ctx, code)
}

func (l *logging) CreateCode(ctx context.Context, code *types.ReferralCode) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "CreateCode",
			"accountID", code.AccountID,
			"code", code.Code,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.CreateCode(ctx, code)
}

func (l *logging) IncrementUsedCount(ctx context.Context, id uint) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "IncrementUsedCount",
			"id", id,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.IncrementUsedCount(ctx, id)
}

func (l *logging) GetByAccountID(ctx context.Context, accountID uint) (ref *types.AccountReferral, err error) {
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

func (l *logging) CreateReferral(ctx context.Context, referral *types.AccountReferral) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "CreateReferral",
			"accountID", referral.AccountID,
			"referrerID", referral.ReferrerID,
			"referralCode", referral.ReferralCode,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.CreateReferral(ctx, referral)
}

func (l *logging) CountByReferrerID(ctx context.Context, referrerID uint) (count int64, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "CountByReferrerID",
			"referrerID", referrerID,
			"count", count,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.CountByReferrerID(ctx, referrerID)
}

func (l *logging) ListByReferrerID(ctx context.Context, referrerID uint, offset, limit int) (referrals []types.AccountReferral, total int64, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "ListByReferrerID",
			"referrerID", referrerID,
			"offset", offset,
			"limit", limit,
			"total", total,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.ListByReferrerID(ctx, referrerID, offset, limit)
}

func (l *logging) CreatePendingReferral(ctx context.Context, referral *types.AccountReferral) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "CreatePendingReferral",
			"referrerID", referral.ReferrerID,
			"openID", referral.OpenID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.CreatePendingReferral(ctx, referral)
}

func (l *logging) GetPendingByOpenID(ctx context.Context, openID string) (ref *types.AccountReferral, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetPendingByOpenID",
			"openID", openID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetPendingByOpenID(ctx, openID)
}

func (l *logging) GetReferralByOpenID(ctx context.Context, openID string) (ref *types.AccountReferral, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetReferralByOpenID",
			"openID", openID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetReferralByOpenID(ctx, openID)
}

func (l *logging) ActivateReferralByOpenID(ctx context.Context, openID string, accountID uint) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "ActivateReferralByOpenID",
			"openID", openID,
			"accountID", accountID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.ActivateReferralByOpenID(ctx, openID, accountID)
}

func (l *logging) CountPendingByReferrerID(ctx context.Context, referrerID uint) (count int64, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "CountPendingByReferrerID",
			"referrerID", referrerID,
			"count", count,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.CountPendingByReferrerID(ctx, referrerID)
}

func (l *logging) CountMonthlyByReferrerID(ctx context.Context, referrerID uint) (count int64, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "CountMonthlyByReferrerID",
			"referrerID", referrerID,
			"count", count,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.CountMonthlyByReferrerID(ctx, referrerID)
}

func (l *logging) ListByAccountIDs(ctx context.Context, accountIDs []uint) (referrals []types.AccountReferral, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "ListByAccountIDs",
			"count", len(accountIDs),
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.ListByAccountIDs(ctx, accountIDs)
}
