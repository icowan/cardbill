package types

import "gorm.io/gorm"

// AccountReferral 用户推荐关系表
type AccountReferral struct {
	gorm.Model
	// AccountID 被推荐人账户ID（pending 状态时为 0）
	AccountID uint `gorm:"column:account_id;index;COMMENT:'被推荐人账户ID，关联accounts表'"`
	// ReferrerID 推荐人账户ID
	ReferrerID uint `gorm:"column:referrer_id;not null;index;COMMENT:'推荐人账户ID，关联accounts表'"`
	// ReferralCode 使用的推荐码
	ReferralCode string `gorm:"column:referral_code;size:32;not null;index;COMMENT:'使用的推荐码'"`
	// Channel 注册渠道
	Channel string `gorm:"column:channel;size:32;default:'web';COMMENT:'注册渠道:wechat-微信分享,web-网页链接,qrcode-二维码'"`
	// Status 状态
	Status string `gorm:"column:status;size:32;default:'activated';index;COMMENT:'状态:pending-待激活(已关注未注册),activated-已激活(已注册)'"`
	// OpenID 微信OpenID（pending 状态用于注册时匹配）
	OpenID string `gorm:"column:open_id;size:64;index;COMMENT:'微信OpenID，pending状态时用于注册匹配'"`

	// Relations
	Account  Account `gorm:"foreignKey:AccountID;references:ID"`
	Referrer Account `gorm:"foreignKey:ReferrerID;references:ID"`
}

// TableName 表名
func (*AccountReferral) TableName() string {
	return "account_referrals"
}

// TableComment 表注释
func (*AccountReferral) TableComment() string {
	return "用户推荐关系表，记录谁推荐了谁"
}

// 推荐状态常量
const (
	ReferralStatusPending   = "pending"
	ReferralStatusActivated = "activated"
)
