package wechatconfig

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
	return func(next Service) Service {
		return &logging{
			logger:     log.With(logger, "repository", "wechatconfig"),
			traceIdKey: traceIdKey,
			next:       next,
		}
	}
}

// ========== 菜单配置日志 ==========

func (l *logging) CreateMenuConfig(ctx context.Context, config *types.WechatMenuConfig) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "CreateMenuConfig",
			"appId", config.AppID,
			"version", config.Version,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.CreateMenuConfig(ctx, config)
}

func (l *logging) GetActiveMenuConfig(ctx context.Context, appID string) (config *types.WechatMenuConfig, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetActiveMenuConfig",
			"appId", appID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetActiveMenuConfig(ctx, appID)
}

func (l *logging) GetMenuConfigByVersion(ctx context.Context, appID string, version int) (config *types.WechatMenuConfig, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetMenuConfigByVersion",
			"appId", appID,
			"version", version,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetMenuConfigByVersion(ctx, appID, version)
}

func (l *logging) ListMenuConfigs(ctx context.Context, appID string, page, pageSize int) (configs []*types.WechatMenuConfig, total int64, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "ListMenuConfigs",
			"appId", appID,
			"page", page,
			"pageSize", pageSize,
			"total", total,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.ListMenuConfigs(ctx, appID, page, pageSize)
}

func (l *logging) UpdateMenuConfigStatus(ctx context.Context, id uint, status types.WechatMenuConfigStatus, publishedBy string) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "UpdateMenuConfigStatus",
			"id", id,
			"status", status,
			"publishedBy", publishedBy,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.UpdateMenuConfigStatus(ctx, id, status, publishedBy)
}

func (l *logging) GetNextMenuVersion(ctx context.Context, appID string) (version int, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetNextMenuVersion",
			"appId", appID,
			"version", version,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetNextMenuVersion(ctx, appID)
}

func (l *logging) ArchiveAllMenuConfigs(ctx context.Context, appID string) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "ArchiveAllMenuConfigs",
			"appId", appID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.ArchiveAllMenuConfigs(ctx, appID)
}

// ========== 回复配置日志 ==========

func (l *logging) CreateReplyConfig(ctx context.Context, config *types.WechatReplyConfig) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "CreateReplyConfig",
			"appId", config.AppID,
			"ruleType", config.RuleType,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.CreateReplyConfig(ctx, config)
}

func (l *logging) UpdateReplyConfig(ctx context.Context, config *types.WechatReplyConfig) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "UpdateReplyConfig",
			"id", config.ID,
			"ruleType", config.RuleType,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.UpdateReplyConfig(ctx, config)
}

func (l *logging) DeleteReplyConfig(ctx context.Context, id uint) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "DeleteReplyConfig",
			"id", id,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.DeleteReplyConfig(ctx, id)
}

func (l *logging) GetReplyConfigByID(ctx context.Context, id uint) (config *types.WechatReplyConfig, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetReplyConfigByID",
			"id", id,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetReplyConfigByID(ctx, id)
}

func (l *logging) ListReplyConfigs(ctx context.Context, appID string, ruleType string, page, pageSize int) (configs []*types.WechatReplyConfig, total int64, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "ListReplyConfigs",
			"appId", appID,
			"ruleType", ruleType,
			"page", page,
			"pageSize", pageSize,
			"total", total,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.ListReplyConfigs(ctx, appID, ruleType, page, pageSize)
}

func (l *logging) GetEnabledReplyConfigs(ctx context.Context, appID string) (configs []*types.WechatReplyConfig, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetEnabledReplyConfigs",
			"appId", appID,
			"count", len(configs),
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetEnabledReplyConfigs(ctx, appID)
}

func (l *logging) BatchCreateReplyConfigs(ctx context.Context, configs []*types.WechatReplyConfig) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "BatchCreateReplyConfigs",
			"count", len(configs),
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.BatchCreateReplyConfigs(ctx, configs)
}
