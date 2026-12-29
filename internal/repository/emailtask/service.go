package emailtask

import (
	"context"

	"gorm.io/gorm"

	"github.com/icowan/cardbill/internal/repository/types"
)

// Service emailtask 仓储服务接口
type Service interface {
	// Create 创建邮件发送任务
	Create(ctx context.Context, task *types.EmailSendTask) error
	// CreateBatch 批量创建邮件发送任务
	CreateBatch(ctx context.Context, tasks []*types.EmailSendTask) error
	// GetByID 根据 ID 获取任务
	GetByID(ctx context.Context, id uint) (*types.EmailSendTask, error)
	// GetPendingTasks 获取待发送任务列表
	GetPendingTasks(ctx context.Context, limit int) ([]*types.EmailSendTask, error)
	// GetByBatchID 根据批次 ID 获取任务列表
	GetByBatchID(ctx context.Context, batchID string) ([]*types.EmailSendTask, error)
	// Update 更新任务
	Update(ctx context.Context, task *types.EmailSendTask) error
	// UpdateStatus 更新任务状态
	UpdateStatus(ctx context.Context, id uint, status string, errorMsg string) error
	// GetBatchSummary 获取批次统计
	GetBatchSummary(ctx context.Context, batchID string) (*BatchSummary, error)
}

// BatchSummary 批次统计
type BatchSummary struct {
	BatchID string `json:"batch_id"`
	Total   int64  `json:"total"`
	Pending int64  `json:"pending"`
	Sent    int64  `json:"sent"`
	Failed  int64  `json:"failed"`
}

type service struct {
	db *gorm.DB
}

// New 创建 emailtask 仓储服务
func New(db *gorm.DB) Service {
	return &service{db: db}
}

func (s *service) Create(ctx context.Context, task *types.EmailSendTask) error {
	return s.db.WithContext(ctx).Create(task).Error
}

func (s *service) CreateBatch(ctx context.Context, tasks []*types.EmailSendTask) error {
	if len(tasks) == 0 {
		return nil
	}
	return s.db.WithContext(ctx).CreateInBatches(tasks, 100).Error
}

func (s *service) GetByID(ctx context.Context, id uint) (*types.EmailSendTask, error) {
	var task types.EmailSendTask
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (s *service) GetPendingTasks(ctx context.Context, limit int) ([]*types.EmailSendTask, error) {
	var tasks []*types.EmailSendTask
	err := s.db.WithContext(ctx).
		Where("status = ?", types.EmailTaskStatusPending).
		Order("created_at ASC").
		Limit(limit).
		Find(&tasks).Error
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func (s *service) GetByBatchID(ctx context.Context, batchID string) ([]*types.EmailSendTask, error) {
	var tasks []*types.EmailSendTask
	err := s.db.WithContext(ctx).
		Where("batch_id = ?", batchID).
		Order("created_at ASC").
		Find(&tasks).Error
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func (s *service) Update(ctx context.Context, task *types.EmailSendTask) error {
	return s.db.WithContext(ctx).Save(task).Error
}

func (s *service) UpdateStatus(ctx context.Context, id uint, status string, errorMsg string) error {
	updates := map[string]interface{}{
		"status":    status,
		"error_msg": errorMsg,
	}
	if status == types.EmailTaskStatusSent {
		updates["sent_at"] = gorm.Expr("NOW()")
	}
	return s.db.WithContext(ctx).
		Model(&types.EmailSendTask{}).
		Where("id = ?", id).
		Updates(updates).Error
}

func (s *service) GetBatchSummary(ctx context.Context, batchID string) (*BatchSummary, error) {
	summary := &BatchSummary{BatchID: batchID}

	// 获取总数
	s.db.WithContext(ctx).Model(&types.EmailSendTask{}).
		Where("batch_id = ?", batchID).
		Count(&summary.Total)

	// 获取各状态数量
	s.db.WithContext(ctx).Model(&types.EmailSendTask{}).
		Where("batch_id = ? AND status = ?", batchID, types.EmailTaskStatusPending).
		Count(&summary.Pending)

	s.db.WithContext(ctx).Model(&types.EmailSendTask{}).
		Where("batch_id = ? AND status = ?", batchID, types.EmailTaskStatusSent).
		Count(&summary.Sent)

	s.db.WithContext(ctx).Model(&types.EmailSendTask{}).
		Where("batch_id = ? AND status = ?", batchID, types.EmailTaskStatusFailed).
		Count(&summary.Failed)

	return summary, nil
}
