package email

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/icowan/cardbill/internal/repository"
	"github.com/icowan/cardbill/internal/repository/types"
)

// Redis 队列 Key
const (
	EmailQueueKey       = "email:send:queue"
	EmailFailedQueueKey = "email:send:failed"
)

// QueueMessage 队列消息
type QueueMessage struct {
	TaskID      uint     `json:"task_id"`
	Email       string   `json:"email"`
	Subject     string   `json:"subject"`
	Body        string   `json:"body"`
	Attachments []string `json:"attachments"`
	BatchID     string   `json:"batch_id"`
	CreatedAt   int64    `json:"created_at"`
}

// QueueService 邮件队列服务接口
type QueueService interface {
	// EnqueueEmail 单封邮件入队
	EnqueueEmail(ctx context.Context, req SendRequest) error
	// EnqueueBatch 批量邮件入队
	EnqueueBatch(ctx context.Context, req BatchSendRequest) (string, error)
	// GetQueueLength 获取队列长度
	GetQueueLength(ctx context.Context) (int64, error)
	// GetBatchSummary 获取批次统计
	GetBatchSummary(ctx context.Context, batchID string) (*BatchQueueSummary, error)
}

// BatchQueueSummary 批次队列统计
type BatchQueueSummary struct {
	BatchID string `json:"batch_id"`
	Total   int64  `json:"total"`
	Pending int64  `json:"pending"`
	Sent    int64  `json:"sent"`
	Failed  int64  `json:"failed"`
}

// QueueOptions 队列服务配置选项
type QueueOptions struct {
	logger     log.Logger
	traceIdKey string
	rdb        redis.UniversalClient
	repository repository.Repository
}

// QueueOption 配置选项函数
type QueueOption func(*QueueOptions)

// WithQueueLogger 设置日志
func WithQueueLogger(logger log.Logger) QueueOption {
	return func(o *QueueOptions) {
		o.logger = log.With(logger, "services", "email.queue")
	}
}

// WithQueueTraceIdKey 设置追踪ID键
func WithQueueTraceIdKey(traceIdKey string) QueueOption {
	return func(o *QueueOptions) {
		o.traceIdKey = traceIdKey
	}
}

// WithQueueRedis 设置 Redis 客户端
func WithQueueRedis(rdb redis.UniversalClient) QueueOption {
	return func(o *QueueOptions) {
		o.rdb = rdb
	}
}

// WithQueueRepository 设置仓储
func WithQueueRepository(repo repository.Repository) QueueOption {
	return func(o *QueueOptions) {
		o.repository = repo
	}
}

type queueService struct {
	opts *QueueOptions
}

// NewQueueService 创建邮件队列服务
func NewQueueService(opts ...QueueOption) QueueService {
	options := &QueueOptions{
		logger:     log.NewNopLogger(),
		traceIdKey: "traceId",
	}
	for _, opt := range opts {
		opt(options)
	}
	return &queueService{opts: options}
}

// EnqueueEmail 单封邮件入队
func (s *queueService) EnqueueEmail(ctx context.Context, req SendRequest) error {
	logger := log.With(s.opts.logger, s.opts.traceIdKey, ctx.Value(s.opts.traceIdKey))

	if s.opts.rdb == nil {
		_ = level.Warn(logger).Log("action", "邮件入队", "err", "Redis 客户端未配置")
		return nil
	}

	batchID := uuid.New().String()

	for _, email := range req.To {
		if err := s.enqueueOne(ctx, email, req.Subject, req.Body, req.Attachments, batchID); err != nil {
			return err
		}
	}

	return nil
}

// EnqueueBatch 批量邮件入队
func (s *queueService) EnqueueBatch(ctx context.Context, req BatchSendRequest) (string, error) {
	logger := log.With(s.opts.logger, s.opts.traceIdKey, ctx.Value(s.opts.traceIdKey))

	if s.opts.rdb == nil {
		_ = level.Warn(logger).Log("action", "批量邮件入队", "err", "Redis 客户端未配置")
		return "", nil
	}

	batchID := uuid.New().String()

	// 创建数据库任务记录
	if s.opts.repository != nil {
		tasks := make([]*types.EmailSendTask, 0, len(req.Recipients))
		for _, email := range req.Recipients {
			attachmentsJSON := ""
			if len(req.Attachments) > 0 {
				attachmentsJSON = strings.Join(req.Attachments, ",")
			}
			tasks = append(tasks, &types.EmailSendTask{
				Email:       email,
				Subject:     req.Subject,
				Body:        req.Body,
				Attachments: attachmentsJSON,
				Status:      types.EmailTaskStatusPending,
				MaxRetry:    3,
				BatchID:     batchID,
			})
		}

		if err := s.opts.repository.EmailTask().CreateBatch(ctx, tasks); err != nil {
			_ = level.Error(logger).Log("action", "创建任务记录", "err", err)
			return "", err
		}

		// 将任务推入 Redis 队列
		for _, task := range tasks {
			msg := QueueMessage{
				TaskID:      task.ID,
				Email:       task.Email,
				Subject:     task.Subject,
				Body:        task.Body,
				Attachments: req.Attachments,
				BatchID:     batchID,
				CreatedAt:   time.Now().Unix(),
			}

			data, err := json.Marshal(msg)
			if err != nil {
				_ = level.Error(logger).Log("action", "序列化消息", "email", task.Email, "err", err)
				continue
			}

			if err := s.opts.rdb.RPush(ctx, EmailQueueKey, data).Err(); err != nil {
				_ = level.Error(logger).Log("action", "推入队列", "email", task.Email, "err", err)
				continue
			}
		}
	}

	_ = level.Info(logger).Log(
		"action", "批量邮件入队",
		"batchId", batchID,
		"count", len(req.Recipients),
	)

	return batchID, nil
}

// enqueueOne 单封邮件入队（内部方法）
func (s *queueService) enqueueOne(ctx context.Context, email, subject, body string, attachments []string, batchID string) error {
	logger := log.With(s.opts.logger, s.opts.traceIdKey, ctx.Value(s.opts.traceIdKey))

	// 创建数据库任务记录
	var taskID uint
	if s.opts.repository != nil {
		attachmentsJSON := ""
		if len(attachments) > 0 {
			attachmentsJSON = strings.Join(attachments, ",")
		}
		task := &types.EmailSendTask{
			Email:       email,
			Subject:     subject,
			Body:        body,
			Attachments: attachmentsJSON,
			Status:      types.EmailTaskStatusPending,
			MaxRetry:    3,
			BatchID:     batchID,
		}

		if err := s.opts.repository.EmailTask().Create(ctx, task); err != nil {
			_ = level.Error(logger).Log("action", "创建任务记录", "email", email, "err", err)
			return err
		}
		taskID = task.ID
	}

	// 推入 Redis 队列
	msg := QueueMessage{
		TaskID:      taskID,
		Email:       email,
		Subject:     subject,
		Body:        body,
		Attachments: attachments,
		BatchID:     batchID,
		CreatedAt:   time.Now().Unix(),
	}

	data, err := json.Marshal(msg)
	if err != nil {
		_ = level.Error(logger).Log("action", "序列化消息", "email", email, "err", err)
		return err
	}

	if err := s.opts.rdb.RPush(ctx, EmailQueueKey, data).Err(); err != nil {
		_ = level.Error(logger).Log("action", "推入队列", "email", email, "err", err)
		return err
	}

	_ = level.Debug(logger).Log("action", "邮件入队", "email", email, "taskId", taskID)
	return nil
}

// GetQueueLength 获取队列长度
func (s *queueService) GetQueueLength(ctx context.Context) (int64, error) {
	if s.opts.rdb == nil {
		return 0, nil
	}
	return s.opts.rdb.LLen(ctx, EmailQueueKey).Result()
}

// GetBatchSummary 获取批次统计
func (s *queueService) GetBatchSummary(ctx context.Context, batchID string) (*BatchQueueSummary, error) {
	if s.opts.repository == nil {
		return nil, nil
	}

	summary, err := s.opts.repository.EmailTask().GetBatchSummary(ctx, batchID)
	if err != nil {
		return nil, err
	}

	return &BatchQueueSummary{
		BatchID: summary.BatchID,
		Total:   summary.Total,
		Pending: summary.Pending,
		Sent:    summary.Sent,
		Failed:  summary.Failed,
	}, nil
}
