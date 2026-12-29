package wechatconfig

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/icowan/cardbill/internal/repository/types"
)

// Service wechatconfig 仓储服务接口
type Service interface {
	// ========== 菜单配置 ==========

	// CreateMenuConfig 创建菜单配置
	CreateMenuConfig(ctx context.Context, config *types.WechatMenuConfig) error
	// GetActiveMenuConfig 获取当前生效的菜单配置
	GetActiveMenuConfig(ctx context.Context, appID string) (*types.WechatMenuConfig, error)
	// GetMenuConfigByVersion 根据版本号获取菜单配置
	GetMenuConfigByVersion(ctx context.Context, appID string, version int) (*types.WechatMenuConfig, error)
	// ListMenuConfigs 分页查询菜单配置列表
	ListMenuConfigs(ctx context.Context, appID string, page, pageSize int) ([]*types.WechatMenuConfig, int64, error)
	// UpdateMenuConfigStatus 更新菜单配置状态
	UpdateMenuConfigStatus(ctx context.Context, id uint, status types.WechatMenuConfigStatus, publishedBy string) error
	// GetNextMenuVersion 获取下一个菜单版本号
	GetNextMenuVersion(ctx context.Context, appID string) (int, error)
	// ArchiveAllMenuConfigs 归档所有菜单配置
	ArchiveAllMenuConfigs(ctx context.Context, appID string) error

	// ========== 回复配置 ==========

	// CreateReplyConfig 创建回复配置
	CreateReplyConfig(ctx context.Context, config *types.WechatReplyConfig) error
	// UpdateReplyConfig 更新回复配置
	UpdateReplyConfig(ctx context.Context, config *types.WechatReplyConfig) error
	// DeleteReplyConfig 删除回复配置
	DeleteReplyConfig(ctx context.Context, id uint) error
	// GetReplyConfigByID 根据 ID 获取回复配置
	GetReplyConfigByID(ctx context.Context, id uint) (*types.WechatReplyConfig, error)
	// ListReplyConfigs 分页查询回复配置列表
	ListReplyConfigs(ctx context.Context, appID string, ruleType string, page, pageSize int) ([]*types.WechatReplyConfig, int64, error)
	// GetEnabledReplyConfigs 获取已启用的回复配置（按优先级排序）
	GetEnabledReplyConfigs(ctx context.Context, appID string) ([]*types.WechatReplyConfig, error)
	// BatchCreateReplyConfigs 批量创建回复配置
	BatchCreateReplyConfigs(ctx context.Context, configs []*types.WechatReplyConfig) error
}

type service struct {
	db *gorm.DB
}

// New 创建 wechatconfig 仓储服务
func New(db *gorm.DB) Service {
	return &service{db: db}
}

// ========== 菜单配置实现 ==========

func (s *service) CreateMenuConfig(ctx context.Context, config *types.WechatMenuConfig) error {
	return s.db.WithContext(ctx).Create(config).Error
}

func (s *service) GetActiveMenuConfig(ctx context.Context, appID string) (*types.WechatMenuConfig, error) {
	var config types.WechatMenuConfig
	err := s.db.WithContext(ctx).
		Where("app_id = ? AND status = ?", appID, types.WechatMenuStatusActive).
		First(&config).Error
	if err != nil {
		return nil, err
	}
	return &config, nil
}

func (s *service) GetMenuConfigByVersion(ctx context.Context, appID string, version int) (*types.WechatMenuConfig, error) {
	var config types.WechatMenuConfig
	err := s.db.WithContext(ctx).
		Where("app_id = ? AND version = ?", appID, version).
		First(&config).Error
	if err != nil {
		return nil, err
	}
	return &config, nil
}

func (s *service) ListMenuConfigs(ctx context.Context, appID string, page, pageSize int) ([]*types.WechatMenuConfig, int64, error) {
	var configs []*types.WechatMenuConfig
	var total int64

	db := s.db.WithContext(ctx).Model(&types.WechatMenuConfig{})

	if appID != "" {
		db = db.Where("app_id = ?", appID)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := db.Order("version DESC").Offset(offset).Limit(pageSize).Find(&configs).Error; err != nil {
		return nil, 0, err
	}

	return configs, total, nil
}

func (s *service) UpdateMenuConfigStatus(ctx context.Context, id uint, status types.WechatMenuConfigStatus, publishedBy string) error {
	updates := map[string]interface{}{
		"status": status,
	}
	if status == types.WechatMenuStatusActive {
		now := time.Now()
		updates["published_at"] = &now
		updates["published_by"] = publishedBy
	}
	return s.db.WithContext(ctx).
		Model(&types.WechatMenuConfig{}).
		Where("id = ?", id).
		Updates(updates).Error
}

func (s *service) GetNextMenuVersion(ctx context.Context, appID string) (int, error) {
	var maxVersion int
	err := s.db.WithContext(ctx).
		Model(&types.WechatMenuConfig{}).
		Where("app_id = ?", appID).
		Select("COALESCE(MAX(version), 0)").
		Scan(&maxVersion).Error
	if err != nil {
		return 0, err
	}
	return maxVersion + 1, nil
}

func (s *service) ArchiveAllMenuConfigs(ctx context.Context, appID string) error {
	return s.db.WithContext(ctx).
		Model(&types.WechatMenuConfig{}).
		Where("app_id = ? AND status != ?", appID, types.WechatMenuStatusArchived).
		Update("status", types.WechatMenuStatusArchived).Error
}

// ========== 回复配置实现 ==========

func (s *service) CreateReplyConfig(ctx context.Context, config *types.WechatReplyConfig) error {
	return s.db.WithContext(ctx).Create(config).Error
}

func (s *service) UpdateReplyConfig(ctx context.Context, config *types.WechatReplyConfig) error {
	return s.db.WithContext(ctx).Save(config).Error
}

func (s *service) DeleteReplyConfig(ctx context.Context, id uint) error {
	return s.db.WithContext(ctx).Delete(&types.WechatReplyConfig{}, id).Error
}

func (s *service) GetReplyConfigByID(ctx context.Context, id uint) (*types.WechatReplyConfig, error) {
	var config types.WechatReplyConfig
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&config).Error
	if err != nil {
		return nil, err
	}
	return &config, nil
}

func (s *service) ListReplyConfigs(ctx context.Context, appID string, ruleType string, page, pageSize int) ([]*types.WechatReplyConfig, int64, error) {
	var configs []*types.WechatReplyConfig
	var total int64

	db := s.db.WithContext(ctx).Model(&types.WechatReplyConfig{})

	if appID != "" {
		db = db.Where("app_id = ?", appID)
	}
	if ruleType != "" {
		db = db.Where("rule_type = ?", ruleType)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := db.Order("priority DESC, created_at DESC").Offset(offset).Limit(pageSize).Find(&configs).Error; err != nil {
		return nil, 0, err
	}

	return configs, total, nil
}

func (s *service) GetEnabledReplyConfigs(ctx context.Context, appID string) ([]*types.WechatReplyConfig, error) {
	var configs []*types.WechatReplyConfig
	err := s.db.WithContext(ctx).
		Where("app_id = ? AND enabled = ?", appID, true).
		Order("priority DESC, created_at DESC").
		Find(&configs).Error
	if err != nil {
		return nil, err
	}
	return configs, nil
}

func (s *service) BatchCreateReplyConfigs(ctx context.Context, configs []*types.WechatReplyConfig) error {
	if len(configs) == 0 {
		return nil
	}
	return s.db.WithContext(ctx).CreateInBatches(configs, 100).Error
}
