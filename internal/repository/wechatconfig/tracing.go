package wechatconfig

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

// ========== 菜单配置追踪 ==========

func (t *tracing) CreateMenuConfig(ctx context.Context, config *types.WechatMenuConfig) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatconfig.CreateMenuConfig")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("app_id", config.AppID)
	span.SetTag("version", config.Version)
	return t.next.CreateMenuConfig(ctx, config)
}

func (t *tracing) GetActiveMenuConfig(ctx context.Context, appID string) (*types.WechatMenuConfig, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatconfig.GetActiveMenuConfig")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("app_id", appID)
	return t.next.GetActiveMenuConfig(ctx, appID)
}

func (t *tracing) GetMenuConfigByVersion(ctx context.Context, appID string, version int) (*types.WechatMenuConfig, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatconfig.GetMenuConfigByVersion")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("app_id", appID)
	span.SetTag("version", version)
	return t.next.GetMenuConfigByVersion(ctx, appID, version)
}

func (t *tracing) ListMenuConfigs(ctx context.Context, appID string, page, pageSize int) ([]*types.WechatMenuConfig, int64, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatconfig.ListMenuConfigs")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("app_id", appID)
	span.SetTag("page", page)
	span.SetTag("page_size", pageSize)
	return t.next.ListMenuConfigs(ctx, appID, page, pageSize)
}

func (t *tracing) UpdateMenuConfigStatus(ctx context.Context, id uint, status types.WechatMenuConfigStatus, publishedBy string) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatconfig.UpdateMenuConfigStatus")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("id", id)
	span.SetTag("status", status)
	return t.next.UpdateMenuConfigStatus(ctx, id, status, publishedBy)
}

func (t *tracing) GetNextMenuVersion(ctx context.Context, appID string) (int, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatconfig.GetNextMenuVersion")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("app_id", appID)
	return t.next.GetNextMenuVersion(ctx, appID)
}

func (t *tracing) ArchiveAllMenuConfigs(ctx context.Context, appID string) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatconfig.ArchiveAllMenuConfigs")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("app_id", appID)
	return t.next.ArchiveAllMenuConfigs(ctx, appID)
}

// ========== 回复配置追踪 ==========

func (t *tracing) CreateReplyConfig(ctx context.Context, config *types.WechatReplyConfig) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatconfig.CreateReplyConfig")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("app_id", config.AppID)
	span.SetTag("rule_type", config.RuleType)
	return t.next.CreateReplyConfig(ctx, config)
}

func (t *tracing) UpdateReplyConfig(ctx context.Context, config *types.WechatReplyConfig) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatconfig.UpdateReplyConfig")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("id", config.ID)
	return t.next.UpdateReplyConfig(ctx, config)
}

func (t *tracing) DeleteReplyConfig(ctx context.Context, id uint) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatconfig.DeleteReplyConfig")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("id", id)
	return t.next.DeleteReplyConfig(ctx, id)
}

func (t *tracing) GetReplyConfigByID(ctx context.Context, id uint) (*types.WechatReplyConfig, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatconfig.GetReplyConfigByID")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("id", id)
	return t.next.GetReplyConfigByID(ctx, id)
}

func (t *tracing) ListReplyConfigs(ctx context.Context, appID string, ruleType string, page, pageSize int) ([]*types.WechatReplyConfig, int64, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatconfig.ListReplyConfigs")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("app_id", appID)
	span.SetTag("rule_type", ruleType)
	span.SetTag("page", page)
	span.SetTag("page_size", pageSize)
	return t.next.ListReplyConfigs(ctx, appID, ruleType, page, pageSize)
}

func (t *tracing) GetEnabledReplyConfigs(ctx context.Context, appID string) ([]*types.WechatReplyConfig, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatconfig.GetEnabledReplyConfigs")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("app_id", appID)
	return t.next.GetEnabledReplyConfigs(ctx, appID)
}

func (t *tracing) BatchCreateReplyConfigs(ctx context.Context, configs []*types.WechatReplyConfig) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.wechatconfig.BatchCreateReplyConfigs")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("count", len(configs))
	return t.next.BatchCreateReplyConfigs(ctx, configs)
}
