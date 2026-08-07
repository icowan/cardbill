package wechatmsg

import (
	"context"

	"gorm.io/gorm"

	"github.com/icowan/cardbill/internal/repository/types"
)

// Service wechatmsg 仓储服务接口
type Service interface {
	// Create 创建消息记录
	Create(ctx context.Context, msg *types.WechatMessage) error
	// GetByID 根据ID查询
	GetByID(ctx context.Context, id uint) (*types.WechatMessage, error)
	// GetByMsgId 根据微信消息ID查询
	GetByMsgId(ctx context.Context, msgId string) (*types.WechatMessage, error)
	// GetByOpenID 根据 OpenID 获取消息列表
	GetByOpenID(ctx context.Context, openID string, limit int) ([]*types.WechatMessage, error)
	// GetRecentCompletedLLMRounds 获取最近已完成的 LLM 对话轮次，按最新到最旧返回
	GetRecentCompletedLLMRounds(ctx context.Context, openID string, limit int) ([]*types.WechatMessage, error)
	// UpdateProcessStatus 更新处理状态
	UpdateProcessStatus(ctx context.Context, id uint, status string) error
	// UpdateReply 更新回复信息
	UpdateReply(ctx context.Context, id uint, replyContent, replyType, status string) error
	// UpdateForwardStatus 更新转发状态
	UpdateForwardStatus(ctx context.Context, id uint, forwarded bool) error
	// UpdateLLMResponse 更新 LLM 响应
	UpdateLLMResponse(ctx context.Context, id uint, response string) error
	// List 分页查询消息列表
	List(ctx context.Context, msgType, eventType string, page, pageSize int) ([]*types.WechatMessage, int64, error)
}

type service struct {
	db *gorm.DB
}

// New 创建 wechatmsg 仓储服务
func New(db *gorm.DB) Service {
	return &service{db: db}
}

func (s *service) Create(ctx context.Context, msg *types.WechatMessage) error {
	return s.db.WithContext(ctx).Create(msg).Error
}

func (s *service) GetByID(ctx context.Context, id uint) (*types.WechatMessage, error) {
	var msg types.WechatMessage
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&msg).Error
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

func (s *service) GetByMsgId(ctx context.Context, msgId string) (*types.WechatMessage, error) {
	var msg types.WechatMessage
	err := s.db.WithContext(ctx).Where("msg_id = ?", msgId).First(&msg).Error
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

func (s *service) GetByOpenID(ctx context.Context, openID string, limit int) ([]*types.WechatMessage, error) {
	var msgs []*types.WechatMessage
	err := s.db.WithContext(ctx).
		Where("from_user_name = ?", openID).
		Order("created_at DESC").
		Limit(limit).
		Find(&msgs).Error
	return msgs, err
}

func (s *service) GetRecentCompletedLLMRounds(ctx context.Context, openID string, limit int) ([]*types.WechatMessage, error) {
	if limit <= 0 {
		return []*types.WechatMessage{}, nil
	}
	var msgs []*types.WechatMessage
	err := s.db.WithContext(ctx).
		Where("from_user_name = ?", openID).
		Where("llm_processed = ?", true).
		Where("llm_response <> ''").
		Where("process_status = ?", types.WechatProcessStatusReplied).
		Order("created_at DESC, id DESC").
		Limit(limit).
		Find(&msgs).Error
	return msgs, err
}

func (s *service) UpdateProcessStatus(ctx context.Context, id uint, status string) error {
	return s.db.WithContext(ctx).
		Model(&types.WechatMessage{}).
		Where("id = ?", id).
		Update("process_status", status).Error
}

func (s *service) UpdateReply(ctx context.Context, id uint, replyContent, replyType, status string) error {
	return s.db.WithContext(ctx).
		Model(&types.WechatMessage{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"reply_content":  replyContent,
			"reply_type":     replyType,
			"process_status": status,
		}).Error
}

func (s *service) UpdateForwardStatus(ctx context.Context, id uint, forwarded bool) error {
	return s.db.WithContext(ctx).
		Model(&types.WechatMessage{}).
		Where("id = ?", id).
		Update("forwarded_to_wecom", forwarded).Error
}

func (s *service) UpdateLLMResponse(ctx context.Context, id uint, response string) error {
	return s.db.WithContext(ctx).
		Model(&types.WechatMessage{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"llm_processed": true,
			"llm_response":  response,
		}).Error
}

func (s *service) List(ctx context.Context, msgType, eventType string, page, pageSize int) ([]*types.WechatMessage, int64, error) {
	var msgs []*types.WechatMessage
	var total int64

	db := s.db.WithContext(ctx).Model(&types.WechatMessage{})

	if msgType != "" {
		db = db.Where("msg_type = ?", msgType)
	}
	if eventType != "" {
		db = db.Where("event_type = ?", eventType)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := db.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&msgs).Error; err != nil {
		return nil, 0, err
	}

	return msgs, total, nil
}
