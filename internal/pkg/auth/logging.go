package auth

import (
	"context"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"

	asdjwt "github.com/icowan/cardbill/internal/jwt"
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
			logger:     log.With(logger, "pkg", "auth"),
			traceIdKey: traceIdKey,
			next:       next,
		}
	}
}

func (l *logging) LoginByPassword(ctx context.Context, req LoginByPasswordRequest) (resp *LoginResponse, err error) {
	defer func(begin time.Time) {
		_ = level.Info(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "LoginByPassword",
			"username", req.Username,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.LoginByPassword(ctx, req)
}

func (l *logging) LoginByPhone(ctx context.Context, req LoginByPhoneRequest) (resp *LoginResponse, err error) {
	defer func(begin time.Time) {
		_ = level.Info(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "LoginByPhone",
			"phone", req.Phone,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.LoginByPhone(ctx, req)
}

func (l *logging) LoginByLDAP(ctx context.Context, req LoginByLDAPRequest) (resp *LoginResponse, err error) {
	defer func(begin time.Time) {
		_ = level.Info(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "LoginByLDAP",
			"username", req.Username,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.LoginByLDAP(ctx, req)
}

func (l *logging) SendSMSCode(ctx context.Context, req SendSMSCodeRequest) (resp *SendSMSCodeResponse, err error) {
	defer func(begin time.Time) {
		_ = level.Info(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "SendSMSCode",
			"phone", req.Phone,
			"purpose", req.Purpose,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.SendSMSCode(ctx, req)
}

func (l *logging) Logout(ctx context.Context, token string, accountID uint) (err error) {
	defer func(begin time.Time) {
		_ = level.Info(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "Logout",
			"accountId", accountID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.Logout(ctx, token, accountID)
}

func (l *logging) RefreshToken(ctx context.Context, claims *asdjwt.EasyOClaims) (resp *LoginResponse, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "RefreshToken",
			"accountId", claims.AccountID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.RefreshToken(ctx, claims)
}

func (l *logging) GetCurrentUser(ctx context.Context, claims *asdjwt.EasyOClaims) (resp *UserInfo, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetCurrentUser",
			"accountId", claims.AccountID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetCurrentUser(ctx, claims)
}

func (l *logging) SelectEntryMode(ctx context.Context, claims *asdjwt.EasyOClaims, req SelectEntryModeRequest) (resp *LoginResponse, err error) {
	defer func(begin time.Time) {
		_ = level.Info(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "SelectEntryMode",
			"accountId", claims.AccountID,
			"mode", req.Mode,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.SelectEntryMode(ctx, claims, req)
}

func (l *logging) SelectTenant(ctx context.Context, claims *asdjwt.EasyOClaims, req SelectTenantRequest) (resp *LoginResponse, err error) {
	defer func(begin time.Time) {
		_ = level.Info(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "SelectTenant",
			"accountId", claims.AccountID,
			"publicTenantId", req.PublicTenantID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.SelectTenant(ctx, claims, req)
}
