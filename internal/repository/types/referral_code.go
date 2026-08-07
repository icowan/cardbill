package types

import (
	"time"

	"gorm.io/gorm"
)

// ReferralCode 推荐码表
type ReferralCode struct {
	gorm.Model
	// AccountID 推荐码所有者账户ID
	AccountID uint `gorm:"column:account_id;not null;index;COMMENT:'推荐码所有者账户ID，关联accounts表'"`
	// Code 推荐码（8位字母数字短码）
	Code string `gorm:"column:code;size:16;not null;uniqueIndex;COMMENT:'推荐码，8位字母数字，用于推荐新用户注册'"`
	// UsedCount 被使用次数
	UsedCount int `gorm:"column:used_count;default:0;COMMENT:'推荐码被使用次数（成功注册数）'"`
	// Status 状态
	Status string `gorm:"column:status;size:32;default:'active';COMMENT:'状态:active-有效,disabled-已禁用'"`
	// ExpireAt 过期时间
	ExpireAt *time.Time `gorm:"column:expire_at;index;COMMENT:'过期时间，null为永不过期'"`

	// Relations
	Account Account `gorm:"foreignKey:AccountID;references:ID"`
}

// TableName 表名
func (*ReferralCode) TableName() string {
	return "referral_codes"
}

// TableComment 表注释
func (*ReferralCode) TableComment() string {
	return "推荐码表，用户生成的推荐码供分享使用"
}

// 推荐码状态常量
const (
	ReferralCodeStatusActive   = "active"
	ReferralCodeStatusDisabled = "disabled"
)

// 推荐渠道常量
const (
	ReferralChannelWechat = "wechat"
	ReferralChannelWeb    = "web"
	ReferralChannelQRCode = "qrcode"
)
