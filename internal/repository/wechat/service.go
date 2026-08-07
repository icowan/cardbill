package wechat

import (
	"context"

	"gorm.io/gorm"

	"github.com/icowan/cardbill/internal/repository/types"
)

// Service wechat 仓储服务接口
type Service interface {
	GetByOpenID(ctx context.Context, openID string) (*types.WechatOAuthBinding, error)
	GetByAccountID(ctx context.Context, accountID uint) (*types.WechatOAuthBinding, error)
	Create(ctx context.Context, binding *types.WechatOAuthBinding) error
	Update(ctx context.Context, binding *types.WechatOAuthBinding) error
	Delete(ctx context.Context, id uint) error
}

type service struct {
	db *gorm.DB
}

// New 创建 wechat 仓储服务
func New(db *gorm.DB) Service {
	return &service{db: db}
}

func (s *service) GetByOpenID(ctx context.Context, openID string) (*types.WechatOAuthBinding, error) {
	var binding types.WechatOAuthBinding
	err := s.db.WithContext(ctx).Where("open_id = ?", openID).
		Order("created_at DESC").First(&binding).Error
	if err != nil {
		return nil, err
	}
	return &binding, nil
}

func (s *service) GetByAccountID(ctx context.Context, accountID uint) (*types.WechatOAuthBinding, error) {
	var binding types.WechatOAuthBinding
	err := s.db.WithContext(ctx).Where("account_id = ?", accountID).
		Order("created_at DESC").
		First(&binding).Error
	if err != nil {
		return nil, err
	}
	return &binding, nil
}

func (s *service) Create(ctx context.Context, binding *types.WechatOAuthBinding) error {
	return s.db.WithContext(ctx).Create(binding).Error
}

func (s *service) Update(ctx context.Context, binding *types.WechatOAuthBinding) error {
	return s.db.WithContext(ctx).Save(binding).Error
}

func (s *service) Delete(ctx context.Context, id uint) error {
	return s.db.WithContext(ctx).Delete(&types.WechatOAuthBinding{}, id).Error
}
