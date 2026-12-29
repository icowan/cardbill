package cronjob

import (
	"context"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"

	"github.com/icowan/cardbill/internal/repository/types"
)

type logging struct {
	logger log.Logger
	next   Manager
}

func (l *logging) Init(ctx context.Context) error {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			"method", "Init",
			"took", time.Since(begin),
		)
	}(time.Now())
	return l.next.Init(ctx)
}

func (l *logging) Start() {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			"method", "Start",
			"took", time.Since(begin),
		)
	}(time.Now())
	l.next.Start()
}

func (l *logging) Stop() {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			"method", "Stop",
			"took", time.Since(begin),
		)
	}(time.Now())
	l.next.Stop()
}

func (l *logging) Reload(ctx context.Context) error {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			"method", "Reload",
			"took", time.Since(begin),
		)
	}(time.Now())
	return l.next.Reload(ctx)
}

func (l *logging) RunNow(ctx context.Context, name string) error {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			"method", "RunNow",
			"name", name,
			"took", time.Since(begin),
		)
	}(time.Now())
	return l.next.RunNow(ctx, name)
}

func (l *logging) GetStatus(name string) (*JobStatus, error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			"method", "GetStatus",
			"name", name,
			"took", time.Since(begin),
		)
	}(time.Now())
	return l.next.GetStatus(name)
}

func (l *logging) RegisterHandler(jobType string, handler interface{}) {
	l.next.RegisterHandler(jobType, handler)
}

func (l *logging) RegisterHandlers(handlers map[string]interface{}) {
	l.next.RegisterHandlers(handlers)
}

// NewLogging 创建日志中间件
func NewLogging(logger log.Logger) func(Manager) Manager {
	return func(next Manager) Manager {
		return &logging{
			logger: logger,
			next:   next,
		}
	}
}

// HandlerLogging Handler 日志装饰器
type HandlerLogging struct {
	logger log.Logger
	next   JobHandler
}

func (l *HandlerLogging) Type() string {
	return l.next.Type()
}

func (l *HandlerLogging) Run(ctx context.Context, config *types.CronjobConfig) (*ExecutionResult, error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			"method", "Run",
			"job_type", config.JobType,
			"job_name", config.Name,
			"took", time.Since(begin),
		)
	}(time.Now())
	return l.next.Run(ctx, config)
}

// NewHandlerLogging 创建 Handler 日志装饰器
func NewHandlerLogging(logger log.Logger) func(JobHandler) JobHandler {
	return func(next JobHandler) JobHandler {
		return &HandlerLogging{
			logger: logger,
			next:   next,
		}
	}
}
