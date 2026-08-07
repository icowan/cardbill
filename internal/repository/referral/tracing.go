package referral

import (
	"context"

	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"

	"github.com/icowan/cardbill/internal/repository/types"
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

func (t *tracing) GetCodeByAccountID(ctx context.Context, accountID uint) (*types.ReferralCode, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.referral.GetCodeByAccountID")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("account_id", accountID)
	return t.next.GetCodeByAccountID(ctx, accountID)
}

func (t *tracing) GetCodeByCode(ctx context.Context, code string) (*types.ReferralCode, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.referral.GetCodeByCode")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("code", code)
	return t.next.GetCodeByCode(ctx, code)
}

func (t *tracing) CreateCode(ctx context.Context, code *types.ReferralCode) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.referral.CreateCode")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("account_id", code.AccountID)
	return t.next.CreateCode(ctx, code)
}

func (t *tracing) IncrementUsedCount(ctx context.Context, id uint) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.referral.IncrementUsedCount")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("id", id)
	return t.next.IncrementUsedCount(ctx, id)
}

func (t *tracing) GetByAccountID(ctx context.Context, accountID uint) (*types.AccountReferral, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.referral.GetByAccountID")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("account_id", accountID)
	return t.next.GetByAccountID(ctx, accountID)
}

func (t *tracing) CreateReferral(ctx context.Context, referral *types.AccountReferral) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.referral.CreateReferral")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("account_id", referral.AccountID)
	span.SetTag("referrer_id", referral.ReferrerID)
	return t.next.CreateReferral(ctx, referral)
}

func (t *tracing) CountByReferrerID(ctx context.Context, referrerID uint) (int64, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.referral.CountByReferrerID")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("referrer_id", referrerID)
	return t.next.CountByReferrerID(ctx, referrerID)
}

func (t *tracing) ListByReferrerID(ctx context.Context, referrerID uint, offset, limit int) ([]types.AccountReferral, int64, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.referral.ListByReferrerID")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("referrer_id", referrerID)
	span.SetTag("offset", offset)
	span.SetTag("limit", limit)
	return t.next.ListByReferrerID(ctx, referrerID, offset, limit)
}

func (t *tracing) CreatePendingReferral(ctx context.Context, referral *types.AccountReferral) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.referral.CreatePendingReferral")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("referrer_id", referral.ReferrerID)
	span.SetTag("open_id", referral.OpenID)
	return t.next.CreatePendingReferral(ctx, referral)
}

func (t *tracing) GetPendingByOpenID(ctx context.Context, openID string) (*types.AccountReferral, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.referral.GetPendingByOpenID")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("open_id", openID)
	return t.next.GetPendingByOpenID(ctx, openID)
}

func (t *tracing) GetReferralByOpenID(ctx context.Context, openID string) (*types.AccountReferral, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.referral.GetReferralByOpenID")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("open_id", openID)
	return t.next.GetReferralByOpenID(ctx, openID)
}

func (t *tracing) ActivateReferralByOpenID(ctx context.Context, openID string, accountID uint) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.referral.ActivateReferralByOpenID")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("open_id", openID)
	span.SetTag("account_id", accountID)
	return t.next.ActivateReferralByOpenID(ctx, openID, accountID)
}

func (t *tracing) CountPendingByReferrerID(ctx context.Context, referrerID uint) (int64, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.referral.CountPendingByReferrerID")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("referrer_id", referrerID)
	return t.next.CountPendingByReferrerID(ctx, referrerID)
}

func (t *tracing) CountMonthlyByReferrerID(ctx context.Context, referrerID uint) (int64, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.referral.CountMonthlyByReferrerID")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("referrer_id", referrerID)
	return t.next.CountMonthlyByReferrerID(ctx, referrerID)
}

func (t *tracing) ListByAccountIDs(ctx context.Context, accountIDs []uint) ([]types.AccountReferral, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.referral.ListByAccountIDs")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("count", len(accountIDs))
	return t.next.ListByAccountIDs(ctx, accountIDs)
}
