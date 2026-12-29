package types

import "gorm.io/gorm"

// WechatTemplateConfig 微信模板消息配置表
type WechatTemplateConfig struct {
	gorm.Model
	// Code 模板业务编码（用于代码中引用）
	Code string `gorm:"column:code;size:64;uniqueIndex;not null;COMMENT:'模板业务编码，如 org_interest_notify'"`
	// Name 模板名称（便于管理）
	Name string `gorm:"column:name;size:128;not null;COMMENT:'模板名称'"`
	// TemplateID 微信模板ID
	TemplateID string `gorm:"column:template_id;size:128;not null;COMMENT:'微信公众号模板ID'"`
	// Description 模板描述
	Description string `gorm:"column:description;size:512;COMMENT:'模板用途描述'"`
	// FieldMapping 字段映射说明（JSON）
	FieldMapping string `gorm:"column:field_mapping;type:json;COMMENT:'模板字段映射说明'"`
	// JumpURL 跳转链接模板（支持变量替换）
	JumpURL string `gorm:"column:jump_url;size:512;COMMENT:'点击跳转URL模板'"`
	// Status 状态
	Status string `gorm:"column:status;size:32;default:'active';COMMENT:'状态:active-启用,disabled-禁用'"`
}

// TableName 表名
func (WechatTemplateConfig) TableName() string {
	return "wechat_template_configs"
}

// TableComment 表注释
func (WechatTemplateConfig) TableComment() string {
	return "微信模板消息配置表"
}

// 模板编码常量
const (
	WechatTemplateCodeOrgInterest = "org_interest_notify" // 机构感兴趣通知
)

// 模板状态常量
const (
	WechatTemplateStatusActive   = "active"
	WechatTemplateStatusDisabled = "disabled"
)
