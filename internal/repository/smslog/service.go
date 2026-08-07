package smslog

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/icowan/cardbill/internal/repository/types"
)

// Service smslog 仓储服务接口
type Service interface {
	Create(ctx context.Context, log *types.SmsLog) error
	GetByID(ctx context.Context, id uint) (*types.SmsLog, error)
	GetLatest(ctx context.Context, areaCode, phone string, within time.Duration) (*types.SmsLog, error)
	GetValid(ctx context.Context, areaCode, phone, code string) (*types.SmsLog, error)
	Update(ctx context.Context, log *types.SmsLog) error
	CleanExpired(ctx context.Context) error
}

type service struct {
	db *gorm.DB
}

// New 创建 smslog 仓储服务
func New(db *gorm.DB) Service {
	return &service{db: db}
}

func (s *service) Create(ctx context.Context, log *types.SmsLog) error {
	return s.db.WithContext(ctx).Create(log).Error
}

func (s *service) GetByID(ctx context.Context, id uint) (*types.SmsLog, error) {
	var log types.SmsLog
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&log).Error
	if err != nil {
		return nil, err
	}
	return &log, nil
}

func (s *service) GetLatest(ctx context.Context, areaCode, phone string, within time.Duration) (*types.SmsLog, error) {
	var log types.SmsLog
	err := s.db.WithContext(ctx).
		Where("area_code = ? AND phone = ? AND created_at > ?", areaCode, phone, time.Now().Add(-within)).
		Order("created_at DESC").
		First(&log).Error
	if err != nil {
		return nil, err
	}
	return &log, nil
}

func (s *service) GetValid(ctx context.Context, areaCode, phone, code string) (*types.SmsLog, error) {
	var log types.SmsLog
	err := s.db.WithContext(ctx).
		Where("area_code = ? AND phone = ? AND code = ? AND status = ? AND expire_at > ?",
			areaCode, phone, code, types.SmsStatusSent, time.Now()).
		Order("created_at DESC").
		First(&log).Error
	if err != nil {
		return nil, err
	}
	return &log, nil
}

func (s *service) Update(ctx context.Context, log *types.SmsLog) error {
	return s.db.WithContext(ctx).Save(log).Error
}

func (s *service) CleanExpired(ctx context.Context) error {
	return s.db.WithContext(ctx).
		Model(&types.SmsLog{}).
		Where("expire_at < ? AND status = ?", time.Now(), types.SmsStatusSent).
		Update("status", types.SmsStatusExpired).Error
}
