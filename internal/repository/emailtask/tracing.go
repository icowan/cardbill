package emailtask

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

func (t *tracing) Create(ctx context.Context, task *types.EmailSendTask) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.emailtask.Create")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("email", task.Email)
	span.SetTag("batchId", task.BatchID)
	return t.next.Create(ctx, task)
}

func (t *tracing) CreateBatch(ctx context.Context, tasks []*types.EmailSendTask) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.emailtask.CreateBatch")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("count", len(tasks))
	return t.next.CreateBatch(ctx, tasks)
}

func (t *tracing) GetByID(ctx context.Context, id uint) (*types.EmailSendTask, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.emailtask.GetByID")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("id", id)
	return t.next.GetByID(ctx, id)
}

func (t *tracing) GetPendingTasks(ctx context.Context, limit int) ([]*types.EmailSendTask, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.emailtask.GetPendingTasks")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("limit", limit)
	return t.next.GetPendingTasks(ctx, limit)
}

func (t *tracing) GetByBatchID(ctx context.Context, batchID string) ([]*types.EmailSendTask, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.emailtask.GetByBatchID")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("batchId", batchID)
	return t.next.GetByBatchID(ctx, batchID)
}

func (t *tracing) Update(ctx context.Context, task *types.EmailSendTask) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.emailtask.Update")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("id", task.ID)
	return t.next.Update(ctx, task)
}

func (t *tracing) UpdateStatus(ctx context.Context, id uint, status string, errorMsg string) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.emailtask.UpdateStatus")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("id", id)
	span.SetTag("status", status)
	return t.next.UpdateStatus(ctx, id, status, errorMsg)
}

func (t *tracing) GetBatchSummary(ctx context.Context, batchID string) (*BatchSummary, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.emailtask.GetBatchSummary")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("batchId", batchID)
	return t.next.GetBatchSummary(ctx, batchID)
}
