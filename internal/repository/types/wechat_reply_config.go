package types

import (
	"gorm.io/gorm"
)

// WechatReplyRuleType 回复规则类型
type WechatReplyRuleType string

const (
	WechatReplyRuleKeyword   WechatReplyRuleType = "keyword"   // 关键词回复
	WechatReplyRuleSubscribe WechatReplyRuleType = "subscribe" // 关注回复
	WechatReplyRuleDefault   WechatReplyRuleType = "default"   // 默认回复
	WechatReplyRuleEvent     WechatReplyRuleType = "event"     // 事件回复
	WechatReplyRuleMsgType   WechatReplyRuleType = "msg_type"  // 消息类型回复
)

// WechatReplyMatchType 关键词匹配类型
type WechatReplyMatchType string

const (
	WechatMatchExact    WechatReplyMatchType = "exact"    // 精确匹配
	WechatMatchContains WechatReplyMatchType = "contains" // 包含匹配
	WechatMatchRegex    WechatReplyMatchType = "regex"    // 正则匹配
)

// WechatReplyType 回复内容类型
type WechatReplyType string

const (
	WechatReplyTypeText  WechatReplyType = "text"  // 文本回复
	WechatReplyTypeImage WechatReplyType = "image" // 图片回复
	WechatReplyTypeNews  WechatReplyType = "news"  // 图文回复
)

// WechatReplyConfig 微信公众号自动回复配置
type WechatReplyConfig struct {
	gorm.Model
	AppID        string               `gorm:"column:app_id;size:64;not null;index;COMMENT:'公众号AppID'"`
	RuleType     WechatReplyRuleType  `gorm:"column:rule_type;size:32;not null;index;COMMENT:'规则类型: keyword/subscribe/default/event/msg_type'"`
	Keyword      string               `gorm:"column:keyword;size:128;index;COMMENT:'触发关键词'"`
	MatchType    WechatReplyMatchType `gorm:"column:match_type;size:32;COMMENT:'匹配类型: exact/contains/regex'"`
	EventType    string               `gorm:"column:event_type;size:64;COMMENT:'事件类型'"`
	MsgType      string               `gorm:"column:msg_type;size:32;COMMENT:'消息类型'"`
	ReplyType    WechatReplyType      `gorm:"column:reply_type;size:32;default:'text';COMMENT:'回复类型: text/image/news'"`
	ReplyContent string               `gorm:"column:reply_content;type:text;not null;COMMENT:'回复内容'"`
	Priority     int                  `gorm:"column:priority;default:0;COMMENT:'优先级，数值越大优先级越高'"`
	Enabled      bool                 `gorm:"column:enabled;default:true;index;COMMENT:'是否启用'"`
	Description  string               `gorm:"column:description;size:256;COMMENT:'规则描述'"`
}

func (*WechatReplyConfig) TableName() string {
	return "wechat_reply_configs"
}
