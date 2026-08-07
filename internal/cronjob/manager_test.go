package cronjob

import (
	"context"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/go-kit/log"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/icowan/cardbill/internal/repository"
	"github.com/icowan/cardbill/internal/repository/types"
)

type testHandler struct{}

func (testHandler) Type() string {
	return "test"
}

func (testHandler) Run(context.Context, *types.CronjobConfig) (*ExecutionResult, error) {
	return &ExecutionResult{Success: true, ProcessedCnt: 3, CreatedCnt: 2, UpdatedCnt: 1}, nil
}

func TestManagerRunNowRecordsExecution(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:cronjob_manager?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&types.CronjobConfig{}, &types.CronjobExecution{}))

	config := types.CronjobConfig{
		Name:     "test_job",
		JobType:  "test",
		CronExpr: "0 0 0 1 1 *",
		Enabled:  true,
		Status:   types.JobStatusIdle,
	}
	require.NoError(t, db.Create(&config).Error)

	repo := repository.New(
		repository.WithGormDB(db),
		repository.WithLogger(log.NewNopLogger()),
	)
	manager := NewManager(
		WithRepository(repo),
		WithLogger(log.NewNopLogger()),
	)
	manager.RegisterHandler("test", testHandler{})
	require.NoError(t, manager.Init(context.Background()))
	require.NoError(t, manager.RunNow(context.Background(), config.Name))

	var execution types.CronjobExecution
	require.NoError(t, db.Where("job_name = ?", config.Name).First(&execution).Error)
	require.Equal(t, types.ExecutionStatusSuccess, execution.Status)
	require.Equal(t, 3, execution.ProcessedCnt)
	require.Equal(t, 2, execution.CreatedCnt)
	require.Equal(t, 1, execution.UpdatedCnt)
	require.NotNil(t, execution.FinishedAt)

	status, err := manager.GetStatus(config.Name)
	require.NoError(t, err)
	require.Equal(t, types.JobStatusIdle, status.Status)
	require.NotNil(t, status.LastRunAt)
	require.False(t, status.IsRunning)
}
