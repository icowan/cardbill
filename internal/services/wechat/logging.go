package wechat

import (
	"context"
	"net/http"
	"time"

	"github.com/ArtisanCloud/PowerWeChat/v3/src/officialAccount"
	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
)

type logging struct {
	logger  log.Logger
	next    Service
	traceId string
}

func (l *logging) GetOAuthURL(redirectURI, state, scope string) string {
	defer func(begin time.Time) {
		_ = l.logger.Log(
			"method", "GetOAuthURL",
			"redirectURI", redirectURI,
			"state", state,
			"scope", scope,
			"took", time.Since(begin),
		)
	}(time.Now())
	return l.next.GetOAuthURL(redirectURI, state, scope)
}

func (l *logging) GetUserByCode(ctx context.Context, code string) (user *UserInfo, err error) {
	defer func(begin time.Time) {
		openID := ""
		if user != nil {
			openID = user.OpenID
		}
		_ = l.logger.Log(
			l.traceId, ctx.Value(l.traceId),
			"method", "GetUserByCode",
			"code", code,
			"openID", openID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetUserByCode(ctx, code)
}

func (l *logging) GetApp() *officialAccount.OfficialAccount {
	return l.next.GetApp()
}

func (l *logging) HandleServerCallback(ctx context.Context, r *http.Request, handler MessageHandler) (resp *http.Response, err error) {
	defer func(begin time.Time) {
		_ = l.logger.Log(
			l.traceId, ctx.Value(l.traceId),
			"method", "HandleServerCallback",
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.HandleServerCallback(ctx, r, handler)
}

func (l *logging) SendTemplateMessage(ctx context.Context, openID, templateID string, data map[string]interface{}, jumpURL string) (err error) {
	defer func(begin time.Time) {
		_ = l.logger.Log(
			l.traceId, ctx.Value(l.traceId),
			"method", "SendTemplateMessage",
			"openID", openID,
			"templateID", templateID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.SendTemplateMessage(ctx, openID, templateID, data, jumpURL)
}

func (l *logging) GetJSSDKConfig(ctx context.Context, url string) (config *JSSDKConfig, err error) {
	defer func(begin time.Time) {
		_ = l.logger.Log(
			l.traceId, ctx.Value(l.traceId),
			"method", "GetJSSDKConfig",
			"url", url,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetJSSDKConfig(ctx, url)
}

func (l *logging) GenerateQRCode(ctx context.Context, sceneStr string, expireSeconds int) (result *QRCodeResult, err error) {
	defer func(begin time.Time) {
		_ = l.logger.Log(
			l.traceId, ctx.Value(l.traceId),
			"method", "GenerateQRCode",
			"sceneStr", sceneStr,
			"expireSeconds", expireSeconds,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GenerateQRCode(ctx, sceneStr, expireSeconds)
}

// NewLogging 创建日志中间件
func NewLogging(logger log.Logger, traceId string) Middleware {
	logger = log.With(logger, "services.wechat", "logging")
	return func(next Service) Service {
		return &logging{
			logger:  level.Info(logger),
			next:    next,
			traceId: traceId,
		}
	}
}
