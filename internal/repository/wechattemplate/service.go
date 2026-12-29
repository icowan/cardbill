package wechattemplate

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/icowan/cardbill/internal/repository/types"
)

// Service 微信模板消息仓库接口
type Service interface {
	// GetByCode 根据业务编码获取模板配置
	GetByCode(ctx context.Context, code string) (*types.WechatTemplateConfig, error)
	// List 获取所有启用的模板配置
	List(ctx context.Context) ([]types.WechatTemplateConfig, error)

	// CreateTask 创建通知任务
	CreateTask(ctx context.Context, task *types.WechatNotifyTask) error
	// UpdateTask 更新通知任务
	UpdateTask(ctx context.Context, task *types.WechatNotifyTask) error
	// GetTaskByID 根据ID获取任务
	GetTaskByID(ctx context.Context, id uint) (*types.WechatNotifyTask, error)
	// GetPendingTasks 获取待处理任务（用于重试）
	GetPendingTasks(ctx context.Context, limit int) ([]types.WechatNotifyTask, error)
	// MarkTaskSent 标记任务为已发送
	MarkTaskSent(ctx context.Context, id uint) error
	// MarkTaskFailed 标记任务为失败
	MarkTaskFailed(ctx context.Context, id uint, errMsg string, nextRetryAt *time.Time) error
}

type repository struct {
	db *gorm.DB
}

// New 创建微信模板消息仓库
func New(db *gorm.DB) Service {
	return &repository{
		db: db,
	}
}

// GetByCode 根据业务编码获取模板配置
func (r *repository) GetByCode(ctx context.Context, code string) (*types.WechatTemplateConfig, error) {
	var config types.WechatTemplateConfig
	err := r.db.WithContext(ctx).
		Where("code = ? AND status = ?", code, types.WechatTemplateStatusActive).
		First(&config).Error
	if err != nil {
		return nil, err
	}
	return &config, nil
}

// List 获取所有启用的模板配置
func (r *repository) List(ctx context.Context) ([]types.WechatTemplateConfig, error) {
	var configs []types.WechatTemplateConfig
	err := r.db.WithContext(ctx).
		Where("status = ?", types.WechatTemplateStatusActive).
		Find(&configs).Error
	return configs, err
}

// CreateTask 创建通知任务
func (r *repository) CreateTask(ctx context.Context, task *types.WechatNotifyTask) error {
	return r.db.WithContext(ctx).Create(task).Error
}

// UpdateTask 更新通知任务
func (r *repository) UpdateTask(ctx context.Context, task *types.WechatNotifyTask) error {
	return r.db.WithContext(ctx).Save(task).Error
}

// GetTaskByID 根据ID获取任务
func (r *repository) GetTaskByID(ctx context.Context, id uint) (*types.WechatNotifyTask, error) {
	var task types.WechatNotifyTask
	err := r.db.WithContext(ctx).First(&task, id).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// GetPendingTasks 获取待处理任务（用于重试）
// 查询条件：状态为 pending 且（重试次数 < 最大重试次数）且（下次重试时间为空或已到）
func (r *repository) GetPendingTasks(ctx context.Context, limit int) ([]types.WechatNotifyTask, error) {
	var tasks []types.WechatNotifyTask
	err := r.db.WithContext(ctx).
		Where("status = ? AND retry_count < max_retry AND (next_retry_at IS NULL OR next_retry_at <= ?)",
			types.NotifyTaskStatusPending, time.Now()).
		Order("created_at ASC").
		Limit(limit).
		Find(&tasks).Error
	return tasks, err
}

// MarkTaskSent 标记任务为已发送
func (r *repository) MarkTaskSent(ctx context.Context, id uint) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&types.WechatNotifyTask{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":  types.NotifyTaskStatusSent,
			"sent_at": now,
		}).Error
}

// MarkTaskFailed 标记任务为失败
func (r *repository) MarkTaskFailed(ctx context.Context, id uint, errMsg string, nextRetryAt *time.Time) error {
	updates := map[string]interface{}{
		"error_msg":     errMsg,
		"retry_count":   gorm.Expr("retry_count + 1"),
		"next_retry_at": nextRetryAt,
	}

	// 如果重试次数已达上限，标记为失败
	return r.db.WithContext(ctx).
		Model(&types.WechatNotifyTask{}).
		Where("id = ?", id).
		Updates(updates).Error
}
