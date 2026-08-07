package emailtask

import (
	"context"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"

	"github.com/icowan/cardbill/internal/repository/types"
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
			logger:     log.With(logger, "repository", "emailtask"),
			traceIdKey: traceIdKey,
			next:       next,
		}
	}
}

func (l *logging) Create(ctx context.Context, task *types.EmailSendTask) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "Create",
			"email", task.Email,
			"batchId", task.BatchID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.Create(ctx, task)
}

func (l *logging) CreateBatch(ctx context.Context, tasks []*types.EmailSendTask) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "CreateBatch",
			"count", len(tasks),
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.CreateBatch(ctx, tasks)
}

func (l *logging) GetByID(ctx context.Context, id uint) (task *types.EmailSendTask, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetByID",
			"id", id,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetByID(ctx, id)
}

func (l *logging) GetPendingTasks(ctx context.Context, limit int) (tasks []*types.EmailSendTask, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetPendingTasks",
			"limit", limit,
			"count", len(tasks),
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetPendingTasks(ctx, limit)
}

func (l *logging) GetByBatchID(ctx context.Context, batchID string) (tasks []*types.EmailSendTask, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetByBatchID",
			"batchId", batchID,
			"count", len(tasks),
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetByBatchID(ctx, batchID)
}

func (l *logging) Update(ctx context.Context, task *types.EmailSendTask) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "Update",
			"id", task.ID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.Update(ctx, task)
}

func (l *logging) UpdateStatus(ctx context.Context, id uint, status string, errorMsg string) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "UpdateStatus",
			"id", id,
			"status", status,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.UpdateStatus(ctx, id, status, errorMsg)
}

func (l *logging) GetBatchSummary(ctx context.Context, batchID string) (summary *BatchSummary, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetBatchSummary",
			"batchId", batchID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetBatchSummary(ctx, batchID)
}
