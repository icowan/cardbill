package services

import (
	"context"
	"net/http"
	"net/url"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/go-kit/log"
	"github.com/opentracing/opentracing-go"
	"github.com/pkg/errors"
	"github.com/redis/go-redis/v9"

	"github.com/icowan/cardbill/internal/services/email"
	stream2 "github.com/icowan/cardbill/internal/services/stream"
	"github.com/icowan/cardbill/internal/services/wechat"
)

type Config struct {
	Namespace, ServiceName string
	StorageType            string
	RuntimePlatform        string
	OnlyOpenAI             bool
	// Wechat 微信服务配置
	WechatClientOptions []wechat.CreationOption
	// Email 邮件服务配置
	EmailClientOptions []email.CreationOption
}

type ProviderName string

type ContextKey string

const (
	// ContextKeyS3ClientInstance s3 client instance context key
	ContextKeyS3ClientInstance ContextKey = "ctx-s3-client-instance"
)

// Service 所有调用外部服务在API聚合
type Service interface {
	// Wechat 微信公众号服务
	Wechat() wechat.Service
	// Stream 返回流服务（用于 SSE 实时推送）
	Stream() stream2.Service
	// Email 邮件服务
	Email() email.Service
}

type api struct {
	logger    log.Logger
	traceId   string
	wechatSvc wechat.Service
	streamSvc stream2.Service // 流服务
	emailSvc  email.Service   // 邮件服务
}

func (s *api) Wechat() wechat.Service {
	return s.wechatSvc
}

// Stream 返回流服务
func (s *api) Stream() stream2.Service {
	return s.streamSvc
}

// Email 返回邮件服务
func (s *api) Email() email.Service {
	return s.emailSvc
}

// NewApi 中间件有顺序,在后面的会最先执行
func NewApi(_ context.Context, logger log.Logger, traceId string, debug bool, tracer opentracing.Tracer, cfg *Config, rdb redis.UniversalClient, opts []kithttp.ClientOption) (Service, error) {
	if cfg == nil {
		return nil, errors.New("services configuration is required")
	}
	logger = log.With(logger, "api", "Api")

	// 初始化微信服务（可选，配置为空时不初始化）
	var wechatSvc wechat.Service
	if len(cfg.WechatClientOptions) > 0 {
		var err error
		wechatSvc, err = wechat.New(cfg.WechatClientOptions...)
		if err != nil {
			return nil, errors.Wrap(err, "initialize wechat service")
		}
	}

	// 初始化流服务（可选，需要 Redis）
	var streamSvc stream2.Service
	if rdb != nil {
		streamSvc = stream2.New(rdb)
	}

	// 初始化邮件服务（可选，配置为空时不初始化）
	var emailSvc email.Service
	if len(cfg.EmailClientOptions) > 0 {
		emailSvc = email.New(cfg.EmailClientOptions...)
	}

	if logger != nil {
		// 流服务
		if streamSvc != nil {
			streamSvc = stream2.NewLogging(logger, traceId)(streamSvc)
		}
		// 邮件服务
		if emailSvc != nil {
			emailSvc = email.NewLogging(logger, traceId)(emailSvc)
		}
	}

	// 如果tracer有的话
	if tracer != nil {
		if wechatSvc != nil {
			wechatSvc = wechat.NewTracing(tracer)(wechatSvc)
		}
		// 流服务
		if streamSvc != nil {
			streamSvc = stream2.NewTracing(tracer)(streamSvc)
		}
		// 邮件服务
		if emailSvc != nil {
			emailSvc = email.NewTracing(tracer)(emailSvc)
		}
	}

	if rdb != nil {
		//weatherSvc = weather.NewCache(rdb, 0)(weatherSvc)
	}

	return &api{
		wechatSvc: wechatSvc,
		streamSvc: streamSvc,
		emailSvc:  emailSvc,
	}, nil
}

// ServerTransport 是一个自定义的 http.RoundTripper，用于输出调试信息
type ServerTransport struct {
	Transport http.RoundTripper
	before    []kithttp.RequestFunc
	after     []kithttp.ClientResponseFunc
	debug     bool
	Proxy     func(*http.Request) (*url.URL, error)
}

// RoundTrip 实现 http.RoundTripper 接口
func (t *ServerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()

	for _, option := range t.before {
		ctx = option(ctx, req)
	}
	req = req.WithContext(ctx)

	if t.Transport != nil && t.Proxy != nil {
		proxyURL, err := t.Proxy(req)
		if err != nil {
			return nil, err
		}
		if proxyURL != nil {
			transport := &http.Transport{
				Proxy: http.ProxyURL(proxyURL),
			}
			t.Transport = transport
		}
	}
	// 使用嵌套的 Transport 执行请求
	resp, err := t.Transport.RoundTrip(req)
	if err != nil {
		return nil, errors.WithMessagef(err, "ServerTransport.RoundTrip: %s %s", req.Method, req.URL.String())
	}

	for _, f := range t.after {
		ctx = f(ctx, resp)
	}

	return resp, nil
}
