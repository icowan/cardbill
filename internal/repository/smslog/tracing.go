package smslog

import (
	"context"
	"time"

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

func (t *tracing) Create(ctx context.Context, smsLog *types.SmsLog) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.smslog.Create")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	return t.next.Create(ctx, smsLog)
}

func (t *tracing) GetByID(ctx context.Context, id uint) (*types.SmsLog, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.smslog.GetByID")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("id", id)
	return t.next.GetByID(ctx, id)
}

func (t *tracing) GetLatest(ctx context.Context, areaCode, phone string, within time.Duration) (*types.SmsLog, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.smslog.GetLatest")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("area_code", areaCode)
	return t.next.GetLatest(ctx, areaCode, phone, within)
}

func (t *tracing) GetValid(ctx context.Context, areaCode, phone, code string) (*types.SmsLog, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.smslog.GetValid")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("area_code", areaCode)
	return t.next.GetValid(ctx, areaCode, phone, code)
}

func (t *tracing) Update(ctx context.Context, smsLog *types.SmsLog) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.smslog.Update")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("id", smsLog.ID)
	return t.next.Update(ctx, smsLog)
}

func (t *tracing) CleanExpired(ctx context.Context) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.smslog.CleanExpired")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	return t.next.CleanExpired(ctx)
}
