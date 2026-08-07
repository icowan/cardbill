package cronjob

import (
	"context"

	"github.com/opentracing/opentracing-go"

	"github.com/icowan/cardbill/internal/repository/types"
)

type tracing struct {
	tracer opentracing.Tracer
	next   Manager
}

func (t *tracing) Init(ctx context.Context) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "Manager.Init")
	defer span.Finish()
	return t.next.Init(ctx)
}

func (t *tracing) Start() {
	span := t.tracer.StartSpan("Manager.Start")
	defer span.Finish()
	t.next.Start()
}

func (t *tracing) Stop() {
	span := t.tracer.StartSpan("Manager.Stop")
	defer span.Finish()
	t.next.Stop()
}

func (t *tracing) Reload(ctx context.Context) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "Manager.Reload")
	defer span.Finish()
	return t.next.Reload(ctx)
}

func (t *tracing) RunNow(ctx context.Context, name string) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "Manager.RunNow",
		opentracing.Tag{Key: "job.name", Value: name})
	defer span.Finish()
	return t.next.RunNow(ctx, name)
}

func (t *tracing) GetStatus(name string) (*JobStatus, error) {
	span := t.tracer.StartSpan("Manager.GetStatus",
		opentracing.Tag{Key: "job.name", Value: name})
	defer span.Finish()
	return t.next.GetStatus(name)
}

func (t *tracing) RegisterHandler(jobType string, handler interface{}) {
	t.next.RegisterHandler(jobType, handler)
}

func (t *tracing) RegisterHandlers(handlers map[string]interface{}) {
	t.next.RegisterHandlers(handlers)
}

// NewTracing 创建追踪中间件
func NewTracing(tracer opentracing.Tracer) func(Manager) Manager {
	return func(next Manager) Manager {
		if tracer == nil {
			return next
		}
		return &tracing{
			tracer: tracer,
			next:   next,
		}
	}
}

// HandlerTracing Handler 追踪装饰器
type HandlerTracing struct {
	tracer opentracing.Tracer
	next   JobHandler
}

func (t *HandlerTracing) Type() string {
	return t.next.Type()
}

func (t *HandlerTracing) Run(ctx context.Context, config *types.CronjobConfig) (*ExecutionResult, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "JobHandler.Run",
		opentracing.Tag{Key: "job.type", Value: config.JobType},
		opentracing.Tag{Key: "job.name", Value: config.Name},
		opentracing.Tag{Key: "component", Value: "cronjob"})
	defer func() {
		span.Finish()
	}()
	return t.next.Run(ctx, config)
}

// NewHandlerTracing 创建 Handler 追踪装饰器
func NewHandlerTracing(tracer opentracing.Tracer) func(JobHandler) JobHandler {
	return func(next JobHandler) JobHandler {
		if tracer == nil {
			return next
		}
		return &HandlerTracing{
			tracer: tracer,
			next:   next,
		}
	}
}
