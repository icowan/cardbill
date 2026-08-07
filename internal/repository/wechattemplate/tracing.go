package wechattemplate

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

// NewTracing 创建追踪装饰器
func NewTracing(tracer opentracing.Tracer) func(Service) Service {
	return func(next Service) Service {
		return &tracing{
			tracer: tracer,
			next:   next,
		}
	}
}

// GetByCode 根据业务编码获取模板配置
func (t *tracing) GetByCode(ctx context.Context, code string) (config *types.WechatTemplateConfig, err error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "GetByCode", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "repository.wechattemplate",
	})
	defer func() {
		span.LogKV("code", code, "err", err)
		span.SetTag(string(ext.Error), err != nil)
		span.Finish()
	}()
	return t.next.GetByCode(ctx, code)
}

// List 获取所有启用的模板配置
func (t *tracing) List(ctx context.Context) (configs []types.WechatTemplateConfig, err error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "List", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "repository.wechattemplate",
	})
	defer func() {
		span.LogKV("count", len(configs), "err", err)
		span.SetTag(string(ext.Error), err != nil)
		span.Finish()
	}()
	return t.next.List(ctx)
}

// CreateTask 创建通知任务
func (t *tracing) CreateTask(ctx context.Context, task *types.WechatNotifyTask) (err error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "CreateTask", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "repository.wechattemplate",
	})
	defer func() {
		span.LogKV("taskType", task.TaskType, "templateCode", task.TemplateCode, "err", err)
		span.SetTag(string(ext.Error), err != nil)
		span.Finish()
	}()
	return t.next.CreateTask(ctx, task)
}

// UpdateTask 更新通知任务
func (t *tracing) UpdateTask(ctx context.Context, task *types.WechatNotifyTask) (err error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "UpdateTask", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "repository.wechattemplate",
	})
	defer func() {
		span.LogKV("taskId", task.ID, "err", err)
		span.SetTag(string(ext.Error), err != nil)
		span.Finish()
	}()
	return t.next.UpdateTask(ctx, task)
}

// GetTaskByID 根据ID获取任务
func (t *tracing) GetTaskByID(ctx context.Context, id uint) (task *types.WechatNotifyTask, err error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "GetTaskByID", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "repository.wechattemplate",
	})
	defer func() {
		span.LogKV("id", id, "err", err)
		span.SetTag(string(ext.Error), err != nil)
		span.Finish()
	}()
	return t.next.GetTaskByID(ctx, id)
}

// GetPendingTasks 获取待处理任务
func (t *tracing) GetPendingTasks(ctx context.Context, limit int) (tasks []types.WechatNotifyTask, err error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "GetPendingTasks", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "repository.wechattemplate",
	})
	defer func() {
		span.LogKV("limit", limit, "count", len(tasks), "err", err)
		span.SetTag(string(ext.Error), err != nil)
		span.Finish()
	}()
	return t.next.GetPendingTasks(ctx, limit)
}

// MarkTaskSent 标记任务为已发送
func (t *tracing) MarkTaskSent(ctx context.Context, id uint) (err error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "MarkTaskSent", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "repository.wechattemplate",
	})
	defer func() {
		span.LogKV("id", id, "err", err)
		span.SetTag(string(ext.Error), err != nil)
		span.Finish()
	}()
	return t.next.MarkTaskSent(ctx, id)
}

// MarkTaskFailed 标记任务为失败
func (t *tracing) MarkTaskFailed(ctx context.Context, id uint, errMsg string, nextRetryAt *time.Time) (err error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "MarkTaskFailed", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "repository.wechattemplate",
	})
	defer func() {
		span.LogKV("id", id, "errMsg", errMsg, "err", err)
		span.SetTag(string(ext.Error), err != nil)
		span.Finish()
	}()
	return t.next.MarkTaskFailed(ctx, id, errMsg, nextRetryAt)
}
