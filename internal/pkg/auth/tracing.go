package auth

import (
	"context"

	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"

	asdjwt "github.com/icowan/cardbill/internal/jwt"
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

func (t *tracing) LoginByPassword(ctx context.Context, req LoginByPasswordRequest) (*LoginResponse, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "auth.LoginByPassword")
	defer span.Finish()
	ext.SpanKindRPCServer.Set(span)
	span.SetTag("username", req.Username)
	return t.next.LoginByPassword(ctx, req)
}

func (t *tracing) LoginByPhone(ctx context.Context, req LoginByPhoneRequest) (*LoginResponse, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "auth.LoginByPhone")
	defer span.Finish()
	ext.SpanKindRPCServer.Set(span)
	return t.next.LoginByPhone(ctx, req)
}

func (t *tracing) LoginByLDAP(ctx context.Context, req LoginByLDAPRequest) (*LoginResponse, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "auth.LoginByLDAP")
	defer span.Finish()
	ext.SpanKindRPCServer.Set(span)
	span.SetTag("username", req.Username)
	return t.next.LoginByLDAP(ctx, req)
}

func (t *tracing) SendSMSCode(ctx context.Context, req SendSMSCodeRequest) (*SendSMSCodeResponse, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "auth.SendSMSCode")
	defer span.Finish()
	ext.SpanKindRPCServer.Set(span)
	span.SetTag("purpose", req.Purpose)
	return t.next.SendSMSCode(ctx, req)
}

func (t *tracing) Logout(ctx context.Context, token string, accountID uint) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "auth.Logout")
	defer span.Finish()
	ext.SpanKindRPCServer.Set(span)
	span.SetTag("account_id", accountID)
	return t.next.Logout(ctx, token, accountID)
}

func (t *tracing) RefreshToken(ctx context.Context, claims *asdjwt.EasyOClaims) (*LoginResponse, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "auth.RefreshToken")
	defer span.Finish()
	ext.SpanKindRPCServer.Set(span)
	span.SetTag("account_id", claims.AccountID)
	return t.next.RefreshToken(ctx, claims)
}

func (t *tracing) GetCurrentUser(ctx context.Context, claims *asdjwt.EasyOClaims) (*UserInfo, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "auth.GetCurrentUser")
	defer span.Finish()
	ext.SpanKindRPCServer.Set(span)
	span.SetTag("account_id", claims.AccountID)
	return t.next.GetCurrentUser(ctx, claims)
}

func (t *tracing) SelectEntryMode(ctx context.Context, claims *asdjwt.EasyOClaims, req SelectEntryModeRequest) (*LoginResponse, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "auth.SelectEntryMode")
	defer span.Finish()
	ext.SpanKindRPCServer.Set(span)
	span.SetTag("account_id", claims.AccountID)
	span.SetTag("mode", req.Mode)
	return t.next.SelectEntryMode(ctx, claims, req)
}

func (t *tracing) SelectTenant(ctx context.Context, claims *asdjwt.EasyOClaims, req SelectTenantRequest) (*LoginResponse, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "auth.SelectTenant")
	defer span.Finish()
	ext.SpanKindRPCServer.Set(span)
	span.SetTag("account_id", claims.AccountID)
	span.SetTag("public_tenant_id", req.PublicTenantID)
	return t.next.SelectTenant(ctx, claims, req)
}
