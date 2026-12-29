package wechat

import (
	"context"
	"net/http"

	"github.com/ArtisanCloud/PowerWeChat/v3/src/officialAccount"
	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"
)

type tracing struct {
	next   Service
	tracer opentracing.Tracer
}

func (t *tracing) GetOAuthURL(redirectURI, state, scope string) string {
	return t.next.GetOAuthURL(redirectURI, state, scope)
}

func (t *tracing) GetUserByCode(ctx context.Context, code string) (user *UserInfo, err error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "GetUserByCode", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "services.wechat",
	})
	defer func() {
		openID := ""
		if user != nil {
			openID = user.OpenID
		}
		span.LogKV("code", code, "openID", openID, "err", err)
		span.SetTag(string(ext.Error), err != nil)
		span.Finish()
	}()
	return t.next.GetUserByCode(ctx, code)
}

func (t *tracing) GetApp() *officialAccount.OfficialAccount {
	return t.next.GetApp()
}

func (t *tracing) HandleServerCallback(ctx context.Context, r *http.Request, handler MessageHandler) (resp *http.Response, err error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "HandleServerCallback", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "services.wechat",
	})
	defer func() {
		span.SetTag(string(ext.Error), err != nil)
		span.Finish()
	}()
	return t.next.HandleServerCallback(ctx, r, handler)
}

func (t *tracing) SendTemplateMessage(ctx context.Context, openID, templateID string, data map[string]interface{}, jumpURL string) (err error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "SendTemplateMessage", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "services.wechat",
	})
	defer func() {
		span.LogKV("openID", openID, "templateID", templateID, "err", err)
		span.SetTag(string(ext.Error), err != nil)
		span.Finish()
	}()
	return t.next.SendTemplateMessage(ctx, openID, templateID, data, jumpURL)
}

func (t *tracing) GetJSSDKConfig(ctx context.Context, url string) (config *JSSDKConfig, err error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "GetJSSDKConfig", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "services.wechat",
	})
	defer func() {
		span.LogKV("url", url, "err", err)
		span.SetTag(string(ext.Error), err != nil)
		span.Finish()
	}()
	return t.next.GetJSSDKConfig(ctx, url)
}

func (t *tracing) GenerateQRCode(ctx context.Context, sceneStr string, expireSeconds int) (result *QRCodeResult, err error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "GenerateQRCode", opentracing.Tag{
		Key:   string(ext.Component),
		Value: "services.wechat",
	})
	defer func() {
		span.LogKV("sceneStr", sceneStr, "expireSeconds", expireSeconds, "err", err)
		span.SetTag(string(ext.Error), err != nil)
		span.Finish()
	}()
	return t.next.GenerateQRCode(ctx, sceneStr, expireSeconds)
}

// NewTracing 创建追踪中间件
func NewTracing(otTracer opentracing.Tracer) Middleware {
	return func(next Service) Service {
		return &tracing{
			next:   next,
			tracer: otTracer,
		}
	}
}
