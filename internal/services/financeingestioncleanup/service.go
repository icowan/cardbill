package financeingestioncleanup

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/icowan/cardbill/internal/repository/financeingestion"
	"github.com/icowan/cardbill/internal/repository/types"
	"github.com/icowan/cardbill/internal/services/financestorage"
)

const (
	defaultBatchSize    = 100
	defaultPollInterval = time.Minute
)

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
	repository   financeingestion.Repository
	storage      financestorage.Service
	batchSize    int
	pollInterval time.Duration
	clock        func() time.Time
	logger       log.Logger
}

func New(repository financeingestion.Repository, storage financestorage.Service, options ...Option) (*Cleaner, error) {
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
		return nil, fmt.Errorf("finance ingestion cleanup dependencies are incomplete")
	}
	if cleaner.batchSize < 1 || cleaner.batchSize > 1000 {
		return nil, fmt.Errorf("finance ingestion cleanup batch size is invalid")
	}
	if cleaner.pollInterval <= 0 {
		return nil, fmt.Errorf("finance ingestion cleanup poll interval must be positive")
	}
	if cleaner.clock == nil {
		return nil, fmt.Errorf("finance ingestion cleanup clock is not configured")
	}
	if cleaner.logger == nil {
		cleaner.logger = log.NewNopLogger()
	}
	return cleaner, nil
}

// RunOnce deletes one bounded batch. Item failures are logged and left for a later run.
func (cleaner *Cleaner) RunOnce(ctx context.Context) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	objects, err := cleaner.repository.ListExpiredObjects(ctx, cleaner.clock().UTC(), cleaner.batchSize)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return 0, ctxErr
		}
		return 0, err
	}
	processed := 0
	for _, object := range objects {
		if err := ctx.Err(); err != nil {
			return processed, err
		}
		if err := cleaner.deleteObject(ctx, object); err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return processed, ctxErr
			}
			continue
		}
		if err := cleaner.repository.DeleteObjectMetadata(ctx, object.AccountID, object.BookID, object.PublicID); err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return processed, ctxErr
			}
			cleaner.logItemFailure(object, "metadata_delete_failed")
			continue
		}
		processed++
	}
	return processed, nil
}

func (cleaner *Cleaner) deleteObject(ctx context.Context, object types.FinanceIngestionObject) error {
	err := cleaner.storage.Delete(ctx, object.AccountID, object.BookID, object.StorageKey)
	if err == nil || errors.Is(err, financestorage.ErrObjectNotFound) {
		return nil
	}
	cleaner.logItemFailure(object, "object_delete_failed")
	return err
}

func (cleaner *Cleaner) logItemFailure(object types.FinanceIngestionObject, errorCode string) {
	_ = level.Warn(cleaner.logger).Log(
		"service", "financeingestioncleanup",
		"action", "cleanup_object",
		"account_id", object.AccountID,
		"book_id", object.BookID,
		"public_id", object.PublicID,
		"error_code", errorCode,
	)
}

// Run keeps polling until the context is cancelled. Repository errors are retried on the next tick.
func (cleaner *Cleaner) Run(ctx context.Context) error {
	if ctx == nil {
		return fmt.Errorf("finance ingestion cleanup context is nil")
	}
	ticker := time.NewTicker(cleaner.pollInterval)
	defer ticker.Stop()
	for {
		if _, err := cleaner.RunOnce(ctx); err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			_ = level.Error(cleaner.logger).Log(
				"service", "financeingestioncleanup",
				"action", "cleanup_batch",
				"error_code", "cleanup_batch_failed",
			)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
