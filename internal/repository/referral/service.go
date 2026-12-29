package referral

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/icowan/cardbill/internal/repository/types"
)

// Service referral 仓储服务接口
type Service interface {
	// GetCodeByAccountID 获取用户的活跃推荐码
	GetCodeByAccountID(ctx context.Context, accountID uint) (*types.ReferralCode, error)
	// GetCodeByCode 根据推荐码查找
	GetCodeByCode(ctx context.Context, code string) (*types.ReferralCode, error)
	// CreateCode 创建推荐码
	CreateCode(ctx context.Context, code *types.ReferralCode) error
	// IncrementUsedCount 增加推荐码使用次数
	IncrementUsedCount(ctx context.Context, id uint) error
	// GetByAccountID 查询用户的推荐关系（谁推荐了我）
	GetByAccountID(ctx context.Context, accountID uint) (*types.AccountReferral, error)
	// CreateReferral 创建推荐关系
	CreateReferral(ctx context.Context, referral *types.AccountReferral) error
	// CountByReferrerID 统计推荐人的已激活推荐数量
	CountByReferrerID(ctx context.Context, referrerID uint) (int64, error)
	// ListByReferrerID 获取推荐人的推荐列表
	ListByReferrerID(ctx context.Context, referrerID uint, offset, limit int) ([]types.AccountReferral, int64, error)
	// CreatePendingReferral 创建待激活推荐记录（扫码关注但未注册）
	CreatePendingReferral(ctx context.Context, referral *types.AccountReferral) error
	// GetPendingByOpenID 根据OpenID查询待激活推荐
	GetPendingByOpenID(ctx context.Context, openID string) (*types.AccountReferral, error)
	// GetReferralByOpenID 根据OpenID查询任意状态的推荐记录（用于去重，防止反复关注/取关重复创建）
	GetReferralByOpenID(ctx context.Context, openID string) (*types.AccountReferral, error)
	// ActivateReferralByOpenID 激活推荐记录（注册时调用）
	ActivateReferralByOpenID(ctx context.Context, openID string, accountID uint) error
	// CountPendingByReferrerID 统计推荐人的待激活推荐数量
	CountPendingByReferrerID(ctx context.Context, referrerID uint) (int64, error)
	// CountMonthlyByReferrerID 统计推荐人本月推荐数量（含 pending + activated）
	CountMonthlyByReferrerID(ctx context.Context, referrerID uint) (int64, error)
	// ListByAccountIDs 批量查询用户的推荐来源
	ListByAccountIDs(ctx context.Context, accountIDs []uint) ([]types.AccountReferral, error)
}

type service struct {
	db *gorm.DB
}

// New 创建 referral 仓储服务
func New(db *gorm.DB) Service {
	return &service{db: db}
}

func (s *service) GetCodeByAccountID(ctx context.Context, accountID uint) (*types.ReferralCode, error) {
	var code types.ReferralCode
	err := s.db.WithContext(ctx).
		Where("account_id = ? AND status = ?", accountID, types.ReferralCodeStatusActive).
		First(&code).Error
	if err != nil {
		return nil, err
	}
	return &code, nil
}

func (s *service) GetCodeByCode(ctx context.Context, code string) (*types.ReferralCode, error) {
	var rc types.ReferralCode
	err := s.db.WithContext(ctx).Where("code = ?", code).First(&rc).Error
	if err != nil {
		return nil, err
	}
	return &rc, nil
}

func (s *service) CreateCode(ctx context.Context, code *types.ReferralCode) error {
	return s.db.WithContext(ctx).Create(code).Error
}

func (s *service) IncrementUsedCount(ctx context.Context, id uint) error {
	return s.db.WithContext(ctx).
		Model(&types.ReferralCode{}).
		Where("id = ?", id).
		UpdateColumn("used_count", gorm.Expr("used_count + ?", 1)).Error
}

func (s *service) GetByAccountID(ctx context.Context, accountID uint) (*types.AccountReferral, error) {
	var ref types.AccountReferral
	err := s.db.WithContext(ctx).Where("account_id = ?", accountID).First(&ref).Error
	if err != nil {
		return nil, err
	}
	return &ref, nil
}

func (s *service) CreateReferral(ctx context.Context, referral *types.AccountReferral) error {
	return s.db.WithContext(ctx).Create(referral).Error
}

func (s *service) CountByReferrerID(ctx context.Context, referrerID uint) (int64, error) {
	var count int64
	err := s.db.WithContext(ctx).
		Model(&types.AccountReferral{}).
		Where("referrer_id = ? AND status = ?", referrerID, types.ReferralStatusActivated).
		Count(&count).Error
	return count, err
}

func (s *service) ListByReferrerID(ctx context.Context, referrerID uint, offset, limit int) ([]types.AccountReferral, int64, error) {
	var referrals []types.AccountReferral
	var total int64

	db := s.db.WithContext(ctx).Model(&types.AccountReferral{}).Where("referrer_id = ?", referrerID)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&referrals).Error
	if err != nil {
		return nil, 0, err
	}
	return referrals, total, nil
}

func (s *service) CreatePendingReferral(ctx context.Context, referral *types.AccountReferral) error {
	return s.db.WithContext(ctx).Create(referral).Error
}

func (s *service) GetPendingByOpenID(ctx context.Context, openID string) (*types.AccountReferral, error) {
	var ref types.AccountReferral
	err := s.db.WithContext(ctx).
		Where("open_id = ? AND status = ?", openID, types.ReferralStatusPending).
		First(&ref).Error
	if err != nil {
		return nil, err
	}
	return &ref, nil
}

func (s *service) GetReferralByOpenID(ctx context.Context, openID string) (*types.AccountReferral, error) {
	var ref types.AccountReferral
	err := s.db.WithContext(ctx).
		Where("open_id = ?", openID).
		Order("created_at ASC").
		First(&ref).Error
	if err != nil {
		return nil, err
	}
	return &ref, nil
}

func (s *service) ActivateReferralByOpenID(ctx context.Context, openID string, accountID uint) error {
	result := s.db.WithContext(ctx).
		Model(&types.AccountReferral{}).
		Where("open_id = ? AND status = ?", openID, types.ReferralStatusPending).
		Updates(map[string]interface{}{
			"status":     types.ReferralStatusActivated,
			"account_id": accountID,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (s *service) CountPendingByReferrerID(ctx context.Context, referrerID uint) (int64, error) {
	var count int64
	err := s.db.WithContext(ctx).
		Model(&types.AccountReferral{}).
		Where("referrer_id = ? AND status = ?", referrerID, types.ReferralStatusPending).
		Count(&count).Error
	return count, err
}

func (s *service) CountMonthlyByReferrerID(ctx context.Context, referrerID uint) (int64, error) {
	var count int64
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	err := s.db.WithContext(ctx).
		Model(&types.AccountReferral{}).
		Where("referrer_id = ? AND created_at >= ?", referrerID, monthStart).
		Count(&count).Error
	return count, err
}

func (s *service) ListByAccountIDs(ctx context.Context, accountIDs []uint) ([]types.AccountReferral, error) {
	var referrals []types.AccountReferral
	err := s.db.WithContext(ctx).Where("account_id IN ?", accountIDs).Find(&referrals).Error
	return referrals, err
}
