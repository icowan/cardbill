package wechat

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

func (t *tracing) GetByOpenID(ctx context.Context, openID string) (*types.WechatOAuthBinding, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechat.GetByOpenID")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("open_id", openID)
	return t.next.GetByOpenID(ctx, openID)
}

func (t *tracing) GetByAccountID(ctx context.Context, accountID uint) (*types.WechatOAuthBinding, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechat.GetByAccountID")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("account_id", accountID)
	return t.next.GetByAccountID(ctx, accountID)
}

func (t *tracing) Create(ctx context.Context, binding *types.WechatOAuthBinding) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechat.Create")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("open_id", binding.OpenID)
	return t.next.Create(ctx, binding)
}

func (t *tracing) Update(ctx context.Context, binding *types.WechatOAuthBinding) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechat.Update")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("id", binding.ID)
	return t.next.Update(ctx, binding)
}

func (t *tracing) Delete(ctx context.Context, id uint) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechat.Delete")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("id", id)
	return t.next.Delete(ctx, id)
}
