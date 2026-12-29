package email

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/redis/go-redis/v9"

	"github.com/icowan/cardbill/internal/repository"
	"github.com/icowan/cardbill/internal/repository/types"
)

// Worker 邮件发送 Worker 接口
type Worker interface {
	// Start 启动消费者（阻塞直到停止）
	Start(ctx context.Context) error
	// Stop 停止消费者
	Stop() error
}

// WorkerOptions Worker 创建选项
type WorkerOptions struct {
	logger     log.Logger
	traceIdKey string
	rdb        redis.UniversalClient
	repository repository.Repository
	email      Service       // 邮件发送服务
	interval   time.Duration // 发送间隔，默认 3 分钟
}

// WorkerOption Worker 选项函数
type WorkerOption func(*WorkerOptions)

// WithWorkerLogger 设置日志
func WithWorkerLogger(logger log.Logger) WorkerOption {
	return func(opts *WorkerOptions) {
		opts.logger = log.With(logger, "services", "email.worker")
	}
}

// WithWorkerTraceIdKey 设置追踪ID键
func WithWorkerTraceIdKey(traceIdKey string) WorkerOption {
	return func(opts *WorkerOptions) {
		opts.traceIdKey = traceIdKey
	}
}

// WithWorkerRedis 设置 Redis 客户端
func WithWorkerRedis(rdb redis.UniversalClient) WorkerOption {
	return func(opts *WorkerOptions) {
		opts.rdb = rdb
	}
}

// WithWorkerRepository 设置仓储
func WithWorkerRepository(repo repository.Repository) WorkerOption {
	return func(opts *WorkerOptions) {
		opts.repository = repo
	}
}

// WithWorkerEmail 设置邮件发送服务
func WithWorkerEmail(email Service) WorkerOption {
	return func(opts *WorkerOptions) {
		opts.email = email
	}
}

// WithWorkerInterval 设置发送间隔
func WithWorkerInterval(interval time.Duration) WorkerOption {
	return func(opts *WorkerOptions) {
		opts.interval = interval
	}
}

type worker struct {
	opts     *WorkerOptions
	stopCh   chan struct{}
	stopOnce sync.Once
	wg       sync.WaitGroup
}

// NewWorker 创建邮件发送 Worker
func NewWorker(opts ...WorkerOption) Worker {
	options := &WorkerOptions{
		logger:     log.NewNopLogger(),
		traceIdKey: "traceId",
		interval:   3 * time.Minute, // 默认 3 分钟一封
	}
	for _, opt := range opts {
		opt(options)
	}
	return &worker{
		opts:   options,
		stopCh: make(chan struct{}),
	}
}

// Start 启动消费者（阻塞直到停止）
func (w *worker) Start(ctx context.Context) error {
	logger := w.opts.logger

	if w.opts.rdb == nil {
		_ = level.Warn(logger).Log("msg", "Redis 客户端未配置，Worker 不启动")
		<-w.stopCh
		return nil
	}

	if w.opts.email == nil {
		_ = level.Warn(logger).Log("msg", "邮件服务未配置，Worker 不启动")
		<-w.stopCh
		return nil
	}

	_ = level.Info(logger).Log("msg", "邮件 Worker 启动", "interval", w.opts.interval)

	w.wg.Add(1)
	go w.consumeLoop(ctx)

	// 阻塞等待停止信号
	<-w.stopCh
	w.wg.Wait()

	return nil
}

// Stop 停止消费者
func (w *worker) Stop() error {
	w.stopOnce.Do(func() {
		close(w.stopCh)
	})
	_ = level.Info(w.opts.logger).Log("msg", "邮件 Worker 已停止")
	return nil
}

// consumeLoop 消费循环
func (w *worker) consumeLoop(ctx context.Context) {
	defer w.wg.Done()

	ticker := time.NewTicker(w.opts.interval)
	defer ticker.Stop()

	// 启动时立即尝试处理一条
	w.processOne(ctx)

	for {
		select {
		case <-w.stopCh:
			return
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.processOne(ctx)
		}
	}
}

// processOne 处理一封邮件
func (w *worker) processOne(ctx context.Context) {
	logger := w.opts.logger

	// 从队列取一封邮件（非阻塞）
	result, err := w.opts.rdb.LPop(ctx, EmailQueueKey).Result()
	if err != nil {
		if err == redis.Nil {
			// 队列为空，正常情况
			return
		}
		_ = level.Error(logger).Log("action", "从队列获取邮件", "err", err)
		return
	}

	// 解析消息
	var msg QueueMessage
	if err := json.Unmarshal([]byte(result), &msg); err != nil {
		_ = level.Error(logger).Log("action", "解析消息", "err", err, "data", result)
		return
	}

	_ = level.Info(logger).Log(
		"action", "开始发送邮件",
		"taskId", msg.TaskID,
		"email", msg.Email,
		"subject", msg.Subject,
		"batchId", msg.BatchID,
	)

	// 发送邮件
	sendErr := w.opts.email.Send(ctx, SendRequest{
		To:          []string{msg.Email},
		Subject:     msg.Subject,
		Body:        msg.Body,
		Attachments: msg.Attachments,
	})

	// 更新数据库状态
	if w.opts.repository != nil && msg.TaskID > 0 {
		if sendErr != nil {
			// 发送失败
			_ = w.opts.repository.EmailTask().UpdateStatus(ctx, msg.TaskID, types.EmailTaskStatusFailed, sendErr.Error())

			// 检查是否需要重试
			task, err := w.opts.repository.EmailTask().GetByID(ctx, msg.TaskID)
			if err == nil && task.RetryCount < task.MaxRetry {
				// 重试：重新入队
				task.RetryCount++
				_ = w.opts.repository.EmailTask().Update(ctx, task)

				// 更新状态为 pending 并重新入队
				_ = w.opts.repository.EmailTask().UpdateStatus(ctx, msg.TaskID, types.EmailTaskStatusPending, "")

				data, _ := json.Marshal(msg)
				_ = w.opts.rdb.RPush(ctx, EmailQueueKey, data).Err()

				_ = level.Warn(logger).Log(
					"action", "邮件发送失败，重新入队",
					"taskId", msg.TaskID,
					"email", msg.Email,
					"retryCount", task.RetryCount,
					"err", sendErr,
				)
			} else {
				// 超过重试次数，放入失败队列
				data, _ := json.Marshal(msg)
				_ = w.opts.rdb.RPush(ctx, EmailFailedQueueKey, data).Err()

				_ = level.Error(logger).Log(
					"action", "邮件发送失败，超过重试次数",
					"taskId", msg.TaskID,
					"email", msg.Email,
					"err", sendErr,
				)
			}
		} else {
			// 发送成功
			_ = w.opts.repository.EmailTask().UpdateStatus(ctx, msg.TaskID, types.EmailTaskStatusSent, "")

			_ = level.Info(logger).Log(
				"action", "邮件发送成功",
				"taskId", msg.TaskID,
				"email", msg.Email,
			)
		}
	} else if sendErr != nil {
		_ = level.Error(logger).Log(
			"action", "邮件发送失败",
			"email", msg.Email,
			"err", sendErr,
		)
	} else {
		_ = level.Info(logger).Log(
			"action", "邮件发送成功",
			"email", msg.Email,
		)
	}
}
