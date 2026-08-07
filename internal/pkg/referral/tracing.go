package referral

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

func (t *tracing) GetOrCreateCode(ctx context.Context, accountId uint) (*CodeResponse, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "GetOrCreateCode", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "pkg.referral",
	})
	defer func() {
		span.LogKV("accountId", accountId)
		span.Finish()
	}()
	return t.next.GetOrCreateCode(ctx, accountId)
}

func (t *tracing) GetStats(ctx context.Context, accountId uint) (*StatsResponse, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "GetStats", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "pkg.referral",
	})
	defer func() {
		span.LogKV("accountId", accountId)
		span.Finish()
	}()
	return t.next.GetStats(ctx, accountId)
}

func (t *tracing) GetReferralList(ctx context.Context, accountId uint, req ListRequest) (*ListResponse, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "GetReferralList", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "pkg.referral",
	})
	defer func() {
		span.LogKV("accountId", accountId, "page", req.Page, "pageSize", req.PageSize)
		span.Finish()
	}()
	return t.next.GetReferralList(ctx, accountId, req)
}

func (t *tracing) GetWechatShareConfig(ctx context.Context, accountId uint, req ShareConfigRequest) (*ShareConfigResponse, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "GetWechatShareConfig", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "pkg.referral",
	})
	defer func() {
		span.LogKV("accountId", accountId, "url", req.URL)
		span.Finish()
	}()
	return t.next.GetWechatShareConfig(ctx, accountId, req)
}

func (t *tracing) GetQRCode(ctx context.Context, accountId uint, req QRCodeRequest) (*QRCodeResponse, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "GetQRCode", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "pkg.referral",
	})
	defer func() {
		span.LogKV("accountId", accountId, "type", req.Type)
		span.Finish()
	}()
	return t.next.GetQRCode(ctx, accountId, req)
}
