package financerecurringworker

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-kit/log"
	"github.com/google/uuid"
	recurringrepo "github.com/icowan/cardbill/internal/repository/financerecurring"
)

type Worker struct {
	repository    recurringrepo.Repository
	owner         string
	logger        log.Logger
	pollInterval  time.Duration
	leaseDuration time.Duration
	batchSize     int
}

// LedgerWriter is re-exported for the application adapter that bridges to ledger.
type LedgerWriter = recurringrepo.LedgerWriter
type LedgerWriteRequest = recurringrepo.LedgerWriteRequest
type LedgerWriteResult = recurringrepo.LedgerWriteResult

// New creates a recurring occurrence generator.
func New(repository recurringrepo.Repository, owner string, logger log.Logger, pollInterval, leaseDuration time.Duration, batchSize int) *Worker {
	if strings.TrimSpace(owner) == "" {
		owner = uuid.NewString()
	}
	return &Worker{repository: repository, owner: owner, logger: log.With(logger, "worker", "financerecurringworker"), pollInterval: pollInterval, leaseDuration: leaseDuration, batchSize: batchSize}
}

// Run starts the worker with the caller's process-root context.
func (w *Worker) Run(ctx context.Context) error {
	if err := w.validate(); err != nil {
		return err
	}
	if ctx == nil {
		return fmt.Errorf("worker context is required")
	}
	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()
	for {
		if _, err := w.RunOnce(ctx, time.Now().UTC()); err != nil {
			_ = w.logger.Log("method", "RunOnce", "owner", w.owner, "err", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

// RunOnce claims due rules and creates their pending occurrences.
func (w *Worker) RunOnce(ctx context.Context, now time.Time) (generated int, err error) {
	if err := w.validate(); err != nil {
		return 0, err
	}
	now = now.UTC()
	rules, err := w.repository.LeaseDueRecurringRules(ctx, w.owner, now, now.Add(w.leaseDuration), w.batchSize)
	if err != nil {
		return 0, err
	}
	for _, rule := range rules {
		count, generateErr := w.repository.GeneratePendingOccurrences(ctx, w.owner, rule.ID, now)
		generated += count
		if generateErr != nil {
			if err == nil {
				err = generateErr
			}
			_ = w.logger.Log("method", "GeneratePendingOccurrences", "ruleId", rule.ID, "err", generateErr)
		}
	}
	return generated, err
}

func (w *Worker) validate() error {
	if w == nil || w.repository == nil {
		return fmt.Errorf("recurring repository is required")
	}
	if strings.TrimSpace(w.owner) == "" {
		return fmt.Errorf("worker owner is required")
	}
	if w.pollInterval <= 0 {
		return fmt.Errorf("poll interval must be positive")
	}
	if w.leaseDuration <= 0 {
		return fmt.Errorf("lease duration must be positive")
	}
	if w.batchSize <= 0 {
		return fmt.Errorf("batch size must be positive")
	}
	return nil
}
