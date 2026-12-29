package wechattemplate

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
	logger = log.With(logger, "repository", "wechattemplate")
	return func(next Service) Service {
		return &logging{
			logger:     logger,
			traceIdKey: traceIdKey,
			next:       next,
		}
	}
}

// GetByCode 根据业务编码获取模板配置
func (l *logging) GetByCode(ctx context.Context, code string) (config *types.WechatTemplateConfig, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetByCode",
			"code", code,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetByCode(ctx, code)
}

// List 获取所有启用的模板配置
func (l *logging) List(ctx context.Context) (configs []types.WechatTemplateConfig, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "List",
			"count", len(configs),
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.List(ctx)
}

// CreateTask 创建通知任务
func (l *logging) CreateTask(ctx context.Context, task *types.WechatNotifyTask) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "CreateTask",
			"taskType", task.TaskType,
			"templateCode", task.TemplateCode,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.CreateTask(ctx, task)
}

// UpdateTask 更新通知任务
func (l *logging) UpdateTask(ctx context.Context, task *types.WechatNotifyTask) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "UpdateTask",
			"taskId", task.ID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.UpdateTask(ctx, task)
}

// GetTaskByID 根据ID获取任务
func (l *logging) GetTaskByID(ctx context.Context, id uint) (task *types.WechatNotifyTask, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetTaskByID",
			"id", id,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetTaskByID(ctx, id)
}

// GetPendingTasks 获取待处理任务
func (l *logging) GetPendingTasks(ctx context.Context, limit int) (tasks []types.WechatNotifyTask, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetPendingTasks",
			"limit", limit,
			"count", len(tasks),
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetPendingTasks(ctx, limit)
}

// MarkTaskSent 标记任务为已发送
func (l *logging) MarkTaskSent(ctx context.Context, id uint) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "MarkTaskSent",
			"id", id,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.MarkTaskSent(ctx, id)
}

// MarkTaskFailed 标记任务为失败
func (l *logging) MarkTaskFailed(ctx context.Context, id uint, errMsg string, nextRetryAt *time.Time) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "MarkTaskFailed",
			"id", id,
			"errMsg", errMsg,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.MarkTaskFailed(ctx, id, errMsg, nextRetryAt)
}
