package types

import (
	"time"

	"gorm.io/gorm"
)

// WechatMenuConfigStatus 菜单配置状态
type WechatMenuConfigStatus string

const (
	WechatMenuStatusDraft    WechatMenuConfigStatus = "draft"    // 草稿
	WechatMenuStatusActive   WechatMenuConfigStatus = "active"   // 已发布（当前生效）
	WechatMenuStatusArchived WechatMenuConfigStatus = "archived" // 已归档
)

// WechatMenuConfig 微信公众号菜单配置
type WechatMenuConfig struct {
	gorm.Model
	Version     int                    `gorm:"column:version;not null;index;COMMENT:'版本号'"`
	AppID       string                 `gorm:"column:app_id;size:64;not null;index;COMMENT:'公众号AppID'"`
	ConfigJSON  string                 `gorm:"column:config_json;type:text;not null;COMMENT:'菜单JSON配置'"`
	Status      WechatMenuConfigStatus `gorm:"column:status;size:32;default:'draft';index;COMMENT:'状态: draft/active/archived'"`
	PublishedAt *time.Time             `gorm:"column:published_at;COMMENT:'发布时间'"`
	PublishedBy string                 `gorm:"column:published_by;size:64;COMMENT:'发布人'"`
	Description string                 `gorm:"column:description;size:256;COMMENT:'版本描述'"`
}

func (*WechatMenuConfig) TableName() string {
	return "wechat_menu_configs"
}
