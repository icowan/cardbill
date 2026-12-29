package repository

import (
	"github.com/go-kit/log"
	"github.com/opentracing/opentracing-go"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/icowan/cardbill/internal/repository/auth"
	"github.com/icowan/cardbill/internal/repository/cronjob"
	"github.com/icowan/cardbill/internal/repository/emailtask"
	"github.com/icowan/cardbill/internal/repository/referral"
	"github.com/icowan/cardbill/internal/repository/smslog"
	"github.com/icowan/cardbill/internal/repository/wechat"
	"github.com/icowan/cardbill/internal/repository/wechatconfig"
	"github.com/icowan/cardbill/internal/repository/wechatmsg"
	"github.com/icowan/cardbill/internal/repository/wechattemplate"
)

// CreationOptions defines the options for creating a serapi service.
type CreationOptions struct {
	// logger is the logger for the serapi service.
	logger log.Logger
	// traceIdKey is the key for the trace ID in the context.
	traceIdKey string
	// rdb is the redis client.
	rdb redis.UniversalClient
	// db is the gorm db client.
	db *gorm.DB
	// tracer is the opentracing tracer.
	tracer opentracing.Tracer
}

// CreationOption is a function that modifies the CreationOptions.
type CreationOption func(*CreationOptions)

// WithLogger sets the logger for the serapi service.
func WithLogger(logger log.Logger) CreationOption {
	return func(opts *CreationOptions) {
		opts.logger = log.With(logger, "internal", "repository")
	}
}

// WithTraceIdKey sets the key for the trace ID in the context.
func WithTraceIdKey(traceIdKey string) CreationOption {
	return func(opts *CreationOptions) {
		opts.traceIdKey = traceIdKey
	}
}

// WithGormDB sets the gorm db client.
func WithGormDB(db *gorm.DB) CreationOption {
	return func(opts *CreationOptions) {
		opts.db = db
	}
}

// WithRedisClient sets the redis client.
func WithRedisClient(rdb redis.UniversalClient) CreationOption {
	return func(opts *CreationOptions) {
		opts.rdb = rdb
	}
}

type Repository interface {
	// DB 获取数据库连接
	DB() *gorm.DB
	// Auth 认证模块
	Auth() auth.Service
	// Cronjob 定时任务模块
	Cronjob() cronjob.Service

	// Wechat 微信绑定模块
	Wechat() wechat.Service
	// SmsLog 短信日志模块
	SmsLog() smslog.Service
	// WechatMsg 微信消息模块
	WechatMsg() wechatmsg.Service
	// WechatConfig 微信配置模块（菜单、回复规则）
	WechatConfig() wechatconfig.Service
	// WechatTemplate 微信模板消息模块
	WechatTemplate() wechattemplate.Service
	// EmailTask 邮件发送任务模块
	EmailTask() emailtask.Service
	// Referral 推荐系统模块
	Referral() referral.Service
}

type repository struct {
	authSvc           auth.Service
	cronjobSvc        cronjob.Service
	wechatSvc         wechat.Service
	smslogSvc         smslog.Service
	wechatmsgSvc      wechatmsg.Service
	wechatconfigSvc   wechatconfig.Service
	wechattemplateSvc wechattemplate.Service
	emailtaskSvc      emailtask.Service
	referralSvc       referral.Service
	options           *CreationOptions
}

func (r *repository) DB() *gorm.DB {
	return r.options.db
}

func (r *repository) Auth() auth.Service {
	return r.authSvc
}

func (r *repository) Cronjob() cronjob.Service {
	return r.cronjobSvc
}

func (r *repository) Wechat() wechat.Service {
	return r.wechatSvc
}

func (r *repository) SmsLog() smslog.Service {
	return r.smslogSvc
}

func (r *repository) WechatMsg() wechatmsg.Service {
	return r.wechatmsgSvc
}

func (r *repository) WechatConfig() wechatconfig.Service {
	return r.wechatconfigSvc
}

func (r *repository) WechatTemplate() wechattemplate.Service {
	return r.wechattemplateSvc
}

func (r *repository) EmailTask() emailtask.Service {
	return r.emailtaskSvc
}

func (r *repository) Referral() referral.Service {
	return r.referralSvc
}

var _ Repository = (*repository)(nil)

func New(opts ...CreationOption) Repository {
	options := &CreationOptions{
		traceIdKey: "traceId",
		logger:     log.NewNopLogger(),
	}
	for _, o := range opts {
		o(options)
	}

	logger := options.logger
	traceId := options.traceIdKey
	rdb := options.rdb
	db := options.db
	tracer := options.tracer

	authSvc := auth.New(db)
	cronjobSvc := cronjob.New(db)
	// Wechat 服务
	wechatSvc := wechat.New(db)
	// SmsLog 服务
	smslogSvc := smslog.New(db)
	// WechatMsg 服务
	wechatmsgSvc := wechatmsg.New(db)
	// WechatConfig 服务
	wechatconfigSvc := wechatconfig.New(db)
	// WechatTemplate 服务
	wechattemplateSvc := wechattemplate.New(db)
	// EmailTask 服务
	emailtaskSvc := emailtask.New(db)
	// Referral 服务
	referralSvc := referral.New(db)

	if logger != nil {
		authSvc = auth.NewLogging(logger, traceId)(authSvc)
		cronjobSvc = cronjob.NewLogging(logger, traceId)(cronjobSvc)
		wechatSvc = wechat.NewLogging(logger, traceId)(wechatSvc)
		smslogSvc = smslog.NewLogging(logger, traceId)(smslogSvc)
		wechatmsgSvc = wechatmsg.NewLogging(logger, traceId)(wechatmsgSvc)
		wechatconfigSvc = wechatconfig.NewLogging(logger, traceId)(wechatconfigSvc)
		referralSvc = referral.NewLogging(logger, traceId)(referralSvc)
		emailtaskSvc = emailtask.NewLogging(logger, traceId)(emailtaskSvc)
		wechattemplateSvc = wechattemplate.NewLogging(logger, traceId)(wechattemplateSvc)
	}
	if tracer != nil {
		authSvc = auth.NewTracing(tracer)(authSvc)
		cronjobSvc = cronjob.NewTracing(tracer)(cronjobSvc)
		wechatSvc = wechat.NewTracing(tracer)(wechatSvc)
		smslogSvc = smslog.NewTracing(tracer)(smslogSvc)
		wechatmsgSvc = wechatmsg.NewTracing(tracer)(wechatmsgSvc)
		wechatconfigSvc = wechatconfig.NewTracing(tracer)(wechatconfigSvc)
		referralSvc = referral.NewTracing(tracer)(referralSvc)
		emailtaskSvc = emailtask.NewTracing(tracer)(emailtaskSvc)
		wechattemplateSvc = wechattemplate.NewTracing(tracer)(wechattemplateSvc)
	}

	if rdb != nil {
	}

	return &repository{
		authSvc:           authSvc,
		cronjobSvc:        cronjobSvc,
		wechatSvc:         wechatSvc,
		smslogSvc:         smslogSvc,
		wechatmsgSvc:      wechatmsgSvc,
		wechatconfigSvc:   wechatconfigSvc,
		wechattemplateSvc: wechattemplateSvc,
		emailtaskSvc:      emailtaskSvc,
		referralSvc:       referralSvc,
		options:           options,
	}
}
