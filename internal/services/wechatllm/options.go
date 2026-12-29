package wechatllm

import (
	"time"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/go-kit/log"

	"github.com/icowan/cardbill/internal/pkg/wechatcallback"
	"github.com/icowan/cardbill/internal/repository"
)

// Middleware LLMHandler 中间件
type Middleware func(wechatcallback.LLMHandler) wechatcallback.LLMHandler

const (
	defaultTimeout   = 3500 * time.Millisecond
	defaultMaxTokens = 300
	defaultTemp      = 0.7
)

// CreationOptions 创建选项
type CreationOptions struct {
	logger       log.Logger
	traceIdKey   string
	repository   repository.Repository
	baseURL      string
	apiKey       string
	modelName    string
	systemPrompt string
	temperature  float64
	maxTokens    int
	timeout      time.Duration
	clientOpts   []kithttp.ClientOption
}

// CreationOption 创建选项函数
type CreationOption func(*CreationOptions)

func WithLogger(logger log.Logger) CreationOption {
	return func(o *CreationOptions) {
		o.logger = log.With(logger, "services", "wechatllm")
	}
}

func WithTraceIdKey(key string) CreationOption {
	return func(o *CreationOptions) {
		o.traceIdKey = key
	}
}

func WithBaseURL(baseURL string) CreationOption {
	return func(o *CreationOptions) {
		o.baseURL = baseURL
	}
}

func WithAPIKey(apiKey string) CreationOption {
	return func(o *CreationOptions) {
		o.apiKey = apiKey
	}
}

func WithRepository(repo repository.Repository) CreationOption {
	return func(o *CreationOptions) {
		o.repository = repo
	}
}

func WithModelName(name string) CreationOption {
	return func(o *CreationOptions) {
		o.modelName = name
	}
}

func WithSystemPrompt(prompt string) CreationOption {
	return func(o *CreationOptions) {
		o.systemPrompt = prompt
	}
}

func WithTemperature(temp float64) CreationOption {
	return func(o *CreationOptions) {
		o.temperature = temp
	}
}

func WithMaxTokens(tokens int) CreationOption {
	return func(o *CreationOptions) {
		o.maxTokens = tokens
	}
}

func WithTimeout(timeout time.Duration) CreationOption {
	return func(o *CreationOptions) {
		o.timeout = timeout
	}
}

func WithClientOptions(opts ...kithttp.ClientOption) CreationOption {
	return func(o *CreationOptions) {
		o.clientOpts = append([]kithttp.ClientOption(nil), opts...)
	}
}
