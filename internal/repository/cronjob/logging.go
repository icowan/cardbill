package cronjob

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
	logger = log.With(logger, "repository", "cronjob")
	return func(next Service) Service {
		return &logging{
			logger:     logger,
			traceIdKey: traceIdKey,
			next:       next,
		}
	}
}

// ListAllConfigs 获取所有任务配置
func (l *logging) ListAllConfigs(ctx context.Context) (configs []types.CronjobConfig, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "ListAllConfigs",
			"count", len(configs),
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.ListAllConfigs(ctx)
}

// ListEnabledConfigs 获取所有启用的任务配置
func (l *logging) ListEnabledConfigs(ctx context.Context) (configs []types.CronjobConfig, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "ListEnabledConfigs",
			"count", len(configs),
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.ListEnabledConfigs(ctx)
}

// GetConfigByName 根据名称获取任务配置
func (l *logging) GetConfigByName(ctx context.Context, name string) (config *types.CronjobConfig, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetConfigByName",
			"name", name,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetConfigByName(ctx, name)
}

// UpdateConfigStatus 更新任务状态
func (l *logging) UpdateConfigStatus(ctx context.Context, name string, status string) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "UpdateConfigStatus",
			"name", name,
			"status", status,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.UpdateConfigStatus(ctx, name, status)
}

// UpdateConfigLastRunAt 更新任务最后执行时间和状态
func (l *logging) UpdateConfigLastRunAt(ctx context.Context, id uint, lastRunAt time.Time, status string) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "UpdateConfigLastRunAt",
			"id", id,
			"lastRunAt", lastRunAt,
			"status", status,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.UpdateConfigLastRunAt(ctx, id, lastRunAt, status)
}

// CreateExecution 创建执行记录
func (l *logging) CreateExecution(ctx context.Context, exec *types.CronjobExecution) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "CreateExecution",
			"jobName", exec.JobName,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.CreateExecution(ctx, exec)
}

// SaveExecution 保存执行记录
func (l *logging) SaveExecution(ctx context.Context, exec *types.CronjobExecution) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "SaveExecution",
			"id", exec.ID,
			"status", exec.Status,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.SaveExecution(ctx, exec)
}

// GetOrCreateSyncState 获取或创建同步状态
func (l *logging) GetOrCreateSyncState(ctx context.Context, jobName string) (state *types.SyncState, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetOrCreateSyncState",
			"jobName", jobName,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetOrCreateSyncState(ctx, jobName)
}

// UpdateSyncState 更新同步状态
func (l *logging) UpdateSyncState(ctx context.Context, jobName string, updates map[string]interface{}) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "UpdateSyncState",
			"jobName", jobName,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.UpdateSyncState(ctx, jobName, updates)
}
