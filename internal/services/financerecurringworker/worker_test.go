package financerecurringworker

import (
	"context"
	"testing"
	"time"

	"github.com/go-kit/log"
	recurringrepo "github.com/icowan/cardbill/internal/repository/financerecurring"
	"github.com/stretchr/testify/require"
)

func TestRunOnceLeasesAndGeneratesWithStableOwner(t *testing.T) {
	spy := &workerRepositorySpy{}
	worker := New(spy, "worker-1", log.NewNopLogger(), time.Second, time.Minute, 4)
	now := time.Date(2024, 1, 31, 2, 0, 0, 0, time.UTC)

	generated, err := worker.RunOnce(context.Background(), now)
	require.NoError(t, err)
	require.Equal(t, 2, generated)
	require.Equal(t, "worker-1", spy.owner)
	require.Equal(t, now, spy.now)
	require.Equal(t, "rule-1", spy.ruleID)
}

func TestRunStopsOnRootContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	spy := &workerRepositorySpy{cancelAfterGenerate: cancel}
	worker := New(spy, "worker-1", log.NewNopLogger(), time.Hour, time.Minute, 1)

	err := worker.Run(ctx)
	require.ErrorIs(t, err, context.Canceled)
	require.Equal(t, 1, spy.generateCalls)
}

func TestWorkerRejectsInvalidConfiguration(t *testing.T) {
	spy := &workerRepositorySpy{}
	_, err := New(spy, "worker", log.NewNopLogger(), 0, time.Minute, 1).RunOnce(context.Background(), time.Now())
	require.Error(t, err)
	_, err = New(spy, "worker", log.NewNopLogger(), time.Second, 0, 1).RunOnce(context.Background(), time.Now())
	require.Error(t, err)
	_, err = New(spy, "worker", log.NewNopLogger(), time.Second, time.Minute, 0).RunOnce(context.Background(), time.Now())
	require.Error(t, err)
}

type workerRepositorySpy struct {
	recurringrepo.Repository
	owner               string
	now                 time.Time
	ruleID              string
	generateCalls       int
	cancelAfterGenerate context.CancelFunc
}

func (s *workerRepositorySpy) LeaseDueRecurringRules(_ context.Context, owner string, now, _ time.Time, _ int) ([]recurringrepo.RecurringRule, error) {
	s.owner = owner
	s.now = now
	return []recurringrepo.RecurringRule{{ID: "rule-1"}}, nil
}

func (s *workerRepositorySpy) GeneratePendingOccurrences(_ context.Context, _ string, ruleID string, _ time.Time) (int, error) {
	s.ruleID = ruleID
	s.generateCalls++
	if s.cancelAfterGenerate != nil {
		s.cancelAfterGenerate()
	}
	return 2, nil
}
