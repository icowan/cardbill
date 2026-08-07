package cronjob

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

// ListAllConfigs 获取所有任务配置
func (t *tracing) ListAllConfigs(ctx context.Context) ([]types.CronjobConfig, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.cronjob.ListAllConfigs",
		opentracing.Tag{Key: string(ext.Component), Value: "repository.cronjob"},
	)
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	return t.next.ListAllConfigs(ctx)
}

// ListEnabledConfigs 获取所有启用的任务配置
func (t *tracing) ListEnabledConfigs(ctx context.Context) ([]types.CronjobConfig, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.cronjob.ListEnabledConfigs",
		opentracing.Tag{Key: string(ext.Component), Value: "repository.cronjob"},
	)
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	return t.next.ListEnabledConfigs(ctx)
}

// GetConfigByName 根据名称获取任务配置
func (t *tracing) GetConfigByName(ctx context.Context, name string) (*types.CronjobConfig, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.cronjob.GetConfigByName",
		opentracing.Tag{Key: string(ext.Component), Value: "repository.cronjob"},
	)
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("name", name)
	return t.next.GetConfigByName(ctx, name)
}

// UpdateConfigStatus 更新任务状态
func (t *tracing) UpdateConfigStatus(ctx context.Context, name string, status string) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.cronjob.UpdateConfigStatus",
		opentracing.Tag{Key: string(ext.Component), Value: "repository.cronjob"},
	)
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("name", name)
	span.SetTag("status", status)
	return t.next.UpdateConfigStatus(ctx, name, status)
}

// UpdateConfigLastRunAt 更新任务最后执行时间和状态
func (t *tracing) UpdateConfigLastRunAt(ctx context.Context, id uint, lastRunAt time.Time, status string) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.cronjob.UpdateConfigLastRunAt",
		opentracing.Tag{Key: string(ext.Component), Value: "repository.cronjob"},
	)
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("id", id)
	span.SetTag("status", status)
	return t.next.UpdateConfigLastRunAt(ctx, id, lastRunAt, status)
}

// CreateExecution 创建执行记录
func (t *tracing) CreateExecution(ctx context.Context, exec *types.CronjobExecution) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.cronjob.CreateExecution",
		opentracing.Tag{Key: string(ext.Component), Value: "repository.cronjob"},
	)
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("job_name", exec.JobName)
	return t.next.CreateExecution(ctx, exec)
}

// SaveExecution 保存执行记录
func (t *tracing) SaveExecution(ctx context.Context, exec *types.CronjobExecution) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.cronjob.SaveExecution",
		opentracing.Tag{Key: string(ext.Component), Value: "repository.cronjob"},
	)
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("id", exec.ID)
	span.SetTag("status", exec.Status)
	return t.next.SaveExecution(ctx, exec)
}

// GetOrCreateSyncState 获取或创建同步状态
func (t *tracing) GetOrCreateSyncState(ctx context.Context, jobName string) (*types.SyncState, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.cronjob.GetOrCreateSyncState",
		opentracing.Tag{Key: string(ext.Component), Value: "repository.cronjob"},
	)
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("job_name", jobName)
	return t.next.GetOrCreateSyncState(ctx, jobName)
}

// UpdateSyncState 更新同步状态
func (t *tracing) UpdateSyncState(ctx context.Context, jobName string, updates map[string]interface{}) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.cronjob.UpdateSyncState",
		opentracing.Tag{Key: string(ext.Component), Value: "repository.cronjob"},
	)
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("job_name", jobName)
	return t.next.UpdateSyncState(ctx, jobName, updates)
}
