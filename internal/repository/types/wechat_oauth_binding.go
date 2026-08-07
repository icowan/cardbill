package types

import "gorm.io/gorm"

// WechatOAuthBinding 微信OAuth绑定表
type WechatOAuthBinding struct {
	gorm.Model
	// OpenID 微信OpenID
	OpenID string `gorm:"column:open_id;size:64;not null;uniqueIndex;COMMENT:'微信OpenID，同一公众号下唯一'"`
	// UnionID 微信UnionID
	UnionID string `gorm:"column:union_id;size:64;index;COMMENT:'微信UnionID，同一开放平台下唯一'"`
	// AccountID 关联账户ID
	AccountID uint `gorm:"column:account_id;not null;index;COMMENT:'关联账户ID，关联accounts表'"`
	// AppID 公众号AppID
	AppID string `gorm:"column:app_id;size:64;index;COMMENT:'微信公众号AppID'"`
	// Nickname 微信昵称
	Nickname string `gorm:"column:nickname;size:128;COMMENT:'微信用户昵称'"`
	// Avatar 微信头像
	Avatar string `gorm:"column:avatar;size:512;COMMENT:'微信用户头像URL'"`
}

// TableName 表名
func (WechatOAuthBinding) TableName() string {
	return "wechat_oauth_bindings"
}

// TableComment 表注释
func (WechatOAuthBinding) TableComment() string {
	return "微信OAuth绑定表"
}
