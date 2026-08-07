package financeexportmaintenance

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/icowan/cardbill/internal/repository/financeexport"
	"github.com/icowan/cardbill/internal/repository/types"
)

const (
	defaultBatchSize    = 100
	defaultPollInterval = time.Minute
)

type Repository interface {
	ListExpired(ctx context.Context, now time.Time, limit int) ([]types.FinanceExportTask, error)
	MarkExpired(ctx context.Context, publicID string, expiredAt time.Time) error
}

type ArchiveStorage interface {
	Delete(ctx context.Context, objectKey string) error
}

type Option func(*Cleaner)

func WithBatchSize(size int) Option {
	return func(cleaner *Cleaner) { cleaner.batchSize = size }
}

func WithPollInterval(interval time.Duration) Option {
	return func(cleaner *Cleaner) { cleaner.pollInterval = interval }
}

func WithClock(clock func() time.Time) Option {
	return func(cleaner *Cleaner) { cleaner.clock = clock }
}

func WithLogger(logger log.Logger) Option {
	return func(cleaner *Cleaner) {
		if logger == nil {
			cleaner.logger = log.NewNopLogger()
			return
		}
		cleaner.logger = logger
	}
}

type Cleaner struct {
	repository   Repository
	storage      ArchiveStorage
	batchSize    int
	pollInterval time.Duration
	clock        func() time.Time
	logger       log.Logger
}

func New(repository Repository, storage ArchiveStorage, options ...Option) (*Cleaner, error) {
	cleaner := &Cleaner{
		repository:   repository,
		storage:      storage,
		batchSize:    defaultBatchSize,
		pollInterval: defaultPollInterval,
		clock:        time.Now,
		logger:       log.NewNopLogger(),
	}
	for _, option := range options {
		if option != nil {
			option(cleaner)
		}
	}
	if cleaner.repository == nil || cleaner.storage == nil {
		return nil, fmt.Errorf("finance export maintenance dependencies are incomplete")
	}
	if cleaner.batchSize < 1 || cleaner.batchSize > 100 {
		return nil, fmt.Errorf("finance export maintenance batch size is invalid")
	}
	if cleaner.pollInterval <= 0 {
		return nil, fmt.Errorf("finance export maintenance poll interval must be positive")
	}
	if cleaner.clock == nil {
		return nil, fmt.Errorf("finance export maintenance clock is not configured")
	}
	if cleaner.logger == nil {
		cleaner.logger = log.NewNopLogger()
	}
	return cleaner, nil
}

// RunOnce deletes one bounded page before clearing its durable object reference.
func (cleaner *Cleaner) RunOnce(ctx context.Context) (int, error) {
	if ctx == nil {
		return 0, fmt.Errorf("finance export maintenance context is nil")
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	now := cleaner.clock().UTC()
	tasks, err := cleaner.repository.ListExpired(ctx, now, cleaner.batchSize)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return 0, ctxErr
		}
		return 0, err
	}
	processed := 0
	var firstErr error
	for _, task := range tasks {
		if err := ctx.Err(); err != nil {
			return processed, err
		}
		if task.ObjectKey != "" {
			if err := cleaner.storage.Delete(ctx, task.ObjectKey); err != nil && !errors.Is(err, os.ErrNotExist) {
				cleaner.logItemFailure(task, "archive_delete_failed")
				if firstErr == nil {
					firstErr = err
				}
				continue
			}
		}
		if err := cleaner.repository.MarkExpired(ctx, task.PublicID, now); err != nil {
			cleaner.logItemFailure(task, "task_expire_failed")
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		processed++
	}
	return processed, firstErr
}

// Run scans expired exports until the context is cancelled.
func (cleaner *Cleaner) Run(ctx context.Context) error {
	if ctx == nil {
		return fmt.Errorf("finance export maintenance context is nil")
	}
	ticker := time.NewTicker(cleaner.pollInterval)
	defer ticker.Stop()
	for {
		if _, err := cleaner.RunOnce(ctx); err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			_ = level.Error(cleaner.logger).Log("service", "financeexportmaintenance", "action", "cleanup_batch", "err", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (cleaner *Cleaner) logItemFailure(task types.FinanceExportTask, action string) {
	_ = level.Warn(cleaner.logger).Log(
		"service", "financeexportmaintenance",
		"action", action,
		"exportId", task.PublicID,
	)
}

var _ Repository = financeexport.Repository(nil)
