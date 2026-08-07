package financerecognitionworker

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/icowan/cardbill/internal/repository/financeingestion"
	"github.com/icowan/cardbill/internal/repository/types"
)

type leaseHeartbeatError struct {
	err error
}

func (e *leaseHeartbeatError) Error() string {
	return "finance recognition lease heartbeat failed: " + e.err.Error()
}
func (e *leaseHeartbeatError) Unwrap() error { return e.err }

type leaseHeartbeat struct {
	repository    financeingestion.Repository
	job           types.FinanceIngestionJob
	bookPublicID  string
	workerID      string
	leaseDuration time.Duration
	clock         func() time.Time
	interval      time.Duration
	cancel        context.CancelFunc
	stopRequested atomic.Bool
	done          chan struct{}
	errMu         sync.Mutex
	err           error
}

func newLeaseHeartbeat(ctx context.Context, cancel context.CancelFunc, repository financeingestion.Repository, job types.FinanceIngestionJob, bookPublicID, workerID string, leaseDuration time.Duration, clock func() time.Time) *leaseHeartbeat {
	interval := leaseDuration / 3
	if interval <= 0 {
		interval = time.Nanosecond
	}
	heartbeat := &leaseHeartbeat{
		repository:    repository,
		job:           job,
		bookPublicID:  bookPublicID,
		workerID:      workerID,
		leaseDuration: leaseDuration,
		clock:         clock,
		interval:      interval,
		cancel:        cancel,
		done:          make(chan struct{}),
	}
	go heartbeat.run(ctx)
	return heartbeat
}

func (h *leaseHeartbeat) run(ctx context.Context) {
	defer close(h.done)
	ticker := time.NewTicker(h.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			now := h.clock().UTC()
			if err := h.repository.RenewJobLease(ctx, h.job.AccountID, h.bookPublicID, h.job.PublicID, h.workerID, now, now.Add(h.leaseDuration)); err != nil {
				if h.stopRequested.Load() || ctx.Err() != nil {
					return
				}
				h.errMu.Lock()
				h.err = &leaseHeartbeatError{err: err}
				h.errMu.Unlock()
				h.cancel()
				return
			}
		}
	}
}

func (h *leaseHeartbeat) stop() error {
	h.stopRequested.Store(true)
	h.cancel()
	<-h.done
	h.errMu.Lock()
	defer h.errMu.Unlock()
	return h.err
}
