package financeexport

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	repexport "github.com/icowan/cardbill/internal/repository/financeexport"
	"github.com/icowan/cardbill/internal/repository/types"
)

type serviceRepositoryStub struct {
	repexport.Repository
	task              *types.FinanceExportTask
	markFailedCalls   int
	markFailedMessage string
}

func (r *serviceRepositoryStub) Create(context.Context, uint, repexport.CreateInput, time.Time) (*types.FinanceExportTask, error) {
	return r.task, nil
}

func (r *serviceRepositoryStub) MarkFailed(_ context.Context, _ string, message string, _ time.Time) error {
	r.markFailedCalls++
	r.markFailedMessage = message
	return nil
}

type recordingEnqueuer struct {
	ctx      context.Context
	exportID string
	err      error
}

func (e *recordingEnqueuer) Enqueue(ctx context.Context, exportID string) error {
	e.ctx = ctx
	e.exportID = exportID
	return e.err
}

func TestCreateEnqueuesWithDetachedContext(t *testing.T) {
	now := time.Now().UTC()
	repository := &serviceRepositoryStub{task: &types.FinanceExportTask{PublicID: "export-detached", Status: StatusPreparing, ExpiresAt: now.Add(24 * time.Hour)}}
	enqueuer := &recordingEnqueuer{}
	service := NewService(repository, WithEnqueuer(enqueuer))
	requestCtx, cancel := context.WithCancel(context.WithValue(context.Background(), "traceId", "trace-export"))

	response, err := service.Create(requestCtx, 9, CreateRequest{Scope: ScopeProfile})
	require.NoError(t, err)
	cancel()
	require.Equal(t, "export-detached", response.ExportID)
	require.Equal(t, "export-detached", enqueuer.exportID)
	require.NoError(t, enqueuer.ctx.Err())
	require.Nil(t, enqueuer.ctx.Done())
	require.Equal(t, "trace-export", enqueuer.ctx.Value("traceId"))
	require.Zero(t, repository.markFailedCalls)
}

func TestCreateMarksTaskFailedWhenEnqueueCannotStart(t *testing.T) {
	now := time.Now().UTC()
	for _, test := range []struct {
		name     string
		enqueuer Enqueuer
	}{
		{name: "missing enqueuer"},
		{name: "enqueue rejected", enqueuer: &recordingEnqueuer{err: errors.New("queue secret must not leak")}},
	} {
		t.Run(test.name, func(t *testing.T) {
			repository := &serviceRepositoryStub{task: &types.FinanceExportTask{PublicID: "export-start-failed", Status: StatusPreparing, ExpiresAt: now.Add(24 * time.Hour)}}
			options := []CreationOption{}
			if test.enqueuer != nil {
				options = append(options, WithEnqueuer(test.enqueuer))
			}
			response, err := NewService(repository, options...).Create(context.Background(), 9, CreateRequest{Scope: ScopeProfile})
			require.Nil(t, response)
			require.ErrorContains(t, err, "导出任务启动失败")
			require.NotContains(t, err.Error(), "queue secret")
			require.Equal(t, 1, repository.markFailedCalls)
			require.Equal(t, "导出任务启动失败", repository.markFailedMessage)
		})
	}
}
