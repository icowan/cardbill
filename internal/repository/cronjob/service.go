package cronjob

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/icowan/cardbill/internal/repository/types"
)

// Service cronjob 仓库接口
type Service interface {
	// ListAllConfigs 获取所有任务配置
	ListAllConfigs(ctx context.Context) ([]types.CronjobConfig, error)
	// ListEnabledConfigs 获取所有启用的任务配置
	ListEnabledConfigs(ctx context.Context) ([]types.CronjobConfig, error)
	// GetConfigByName 根据名称获取任务配置
	GetConfigByName(ctx context.Context, name string) (*types.CronjobConfig, error)
	// UpdateConfigStatus 更新任务状态
	UpdateConfigStatus(ctx context.Context, name string, status string) error
	// UpdateConfigLastRunAt 更新任务最后执行时间和状态
	UpdateConfigLastRunAt(ctx context.Context, id uint, lastRunAt time.Time, status string) error

	// CreateExecution 创建执行记录
	CreateExecution(ctx context.Context, exec *types.CronjobExecution) error
	// SaveExecution 保存执行记录
	SaveExecution(ctx context.Context, exec *types.CronjobExecution) error

	// GetOrCreateSyncState 获取或创建同步状态
	GetOrCreateSyncState(ctx context.Context, jobName string) (*types.SyncState, error)
	// UpdateSyncState 更新同步状态
	UpdateSyncState(ctx context.Context, jobName string, updates map[string]interface{}) error
}

type repository struct {
	db *gorm.DB
}

// New 创建 cronjob 仓库
func New(db *gorm.DB) Service {
	return &repository{
		db: db,
	}
}

// ListAllConfigs 获取所有任务配置
func (r *repository) ListAllConfigs(ctx context.Context) ([]types.CronjobConfig, error) {
	var configs []types.CronjobConfig
	err := r.db.WithContext(ctx).Find(&configs).Error
	return configs, err
}

// ListEnabledConfigs 获取所有启用的任务配置
func (r *repository) ListEnabledConfigs(ctx context.Context) ([]types.CronjobConfig, error) {
	var configs []types.CronjobConfig
	err := r.db.WithContext(ctx).Where("enabled = ?", true).Find(&configs).Error
	return configs, err
}

// GetConfigByName 根据名称获取任务配置
func (r *repository) GetConfigByName(ctx context.Context, name string) (*types.CronjobConfig, error) {
	var config types.CronjobConfig
	err := r.db.WithContext(ctx).Where("name = ?", name).First(&config).Error
	if err != nil {
		return nil, err
	}
	return &config, nil
}

// UpdateConfigStatus 更新任务状态
func (r *repository) UpdateConfigStatus(ctx context.Context, name string, status string) error {
	return r.db.WithContext(ctx).
		Model(&types.CronjobConfig{}).
		Where("name = ?", name).
		Update("status", status).Error
}

// UpdateConfigLastRunAt 更新任务最后执行时间和状态
func (r *repository) UpdateConfigLastRunAt(ctx context.Context, id uint, lastRunAt time.Time, status string) error {
	return r.db.WithContext(ctx).
		Model(&types.CronjobConfig{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"last_run_at": lastRunAt,
			"status":      status,
		}).Error
}

// CreateExecution 创建执行记录
func (r *repository) CreateExecution(ctx context.Context, exec *types.CronjobExecution) error {
	return r.db.WithContext(ctx).Create(exec).Error
}

// SaveExecution 保存执行记录
func (r *repository) SaveExecution(ctx context.Context, exec *types.CronjobExecution) error {
	return r.db.WithContext(ctx).Save(exec).Error
}

// GetOrCreateSyncState 获取或创建同步状态
func (r *repository) GetOrCreateSyncState(ctx context.Context, jobName string) (*types.SyncState, error) {
	var state types.SyncState
	err := r.db.WithContext(ctx).
		Where("job_name = ?", jobName).
		FirstOrCreate(&state, types.SyncState{
			JobName: jobName,
			Status:  types.JobStatusIdle,
		}).Error
	if err != nil {
		return nil, err
	}
	return &state, nil
}

// UpdateSyncState 更新同步状态
func (r *repository) UpdateSyncState(ctx context.Context, jobName string, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).
		Model(&types.SyncState{}).
		Where("job_name = ?", jobName).
		Updates(updates).Error
}
