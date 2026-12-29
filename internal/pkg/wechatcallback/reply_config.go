package wechatcallback

import (
	"regexp"
	"strings"

	"github.com/icowan/cardbill/internal/repository/types"
)

// ReplyConfig 回复配置
type ReplyConfig struct {
	// MessageReplies 消息类型回复配置
	MessageReplies map[string]string
	// EventReplies 事件类型回复配置
	EventReplies map[string]string
	// DefaultReply 默认回复
	DefaultReply string
	// UnsubscribeNoReply 取关不回复（返回空）
	UnsubscribeNoReply bool
	// DBConfigs 从数据库加载的配置（优先级更高）
	DBConfigs []*types.WechatReplyConfig
}

// DefaultReplyConfig 默认回复配置
func DefaultReplyConfig() *ReplyConfig {
	return &ReplyConfig{
		MessageReplies: map[string]string{
			types.WechatMsgTypeText:     "感谢您的消息，我们已收到。我们会尽快与您联系。",
			types.WechatMsgTypeImage:    "感谢您发送的图片，我们已收到。",
			types.WechatMsgTypeVoice:    "感谢您发送的语音消息，我们已收到。",
			types.WechatMsgTypeVideo:    "感谢您发送的视频，我们已收到。",
			types.WechatMsgTypeLocation: "感谢您分享位置信息，我们已收到。",
			types.WechatMsgTypeLink:     "感谢您分享的链接，我们已收到。",
		},
		EventReplies: map[string]string{
			types.WechatEventSubscribe: "欢迎关注创小融！\n\n我们致力于为投资机构提供专业的项目管理和AI辅助分析服务。\n\n点击菜单了解更多功能。",
			types.WechatEventScan:      "扫码成功！",
			types.WechatEventClick:     "感谢您的操作，正在处理中...",
		},
		DefaultReply:       "感谢您的消息，我们已收到。",
		UnsubscribeNoReply: true,
	}
}

// GetReply 根据消息/事件类型获取回复内容
func (c *ReplyConfig) GetReply(msgType, eventType string) string {
	return c.GetReplyWithContent(msgType, eventType, "")
}

// GetReplyWithContent 根据消息/事件类型和内容获取回复（支持关键词匹配）
func (c *ReplyConfig) GetReplyWithContent(msgType, eventType, content string) string {
	// 取关不回复
	if msgType == types.WechatMsgTypeEvent && eventType == types.WechatEventUnsubscribe && c.UnsubscribeNoReply {
		return ""
	}

	// 优先从数据库配置匹配
	if len(c.DBConfigs) > 0 {
		if reply := c.matchDBConfig(msgType, eventType, content); reply != "" {
			return reply
		}
	}

	// 回退到静态配置
	if msgType == types.WechatMsgTypeEvent {
		if reply, ok := c.EventReplies[eventType]; ok {
			return reply
		}
		return c.DefaultReply
	}

	if reply, ok := c.MessageReplies[msgType]; ok {
		return reply
	}
	return c.DefaultReply
}

// matchDBConfig 从数据库配置中匹配回复
// 优先级：关键词匹配 > 事件类型 > 消息类型 > 默认回复
func (c *ReplyConfig) matchDBConfig(msgType, eventType, content string) string {
	var defaultReply string

	for _, cfg := range c.DBConfigs {
		if !cfg.Enabled {
			continue
		}

		switch cfg.RuleType {
		case types.WechatReplyRuleDefault:
			// 记录默认回复，最后使用
			if defaultReply == "" {
				defaultReply = cfg.ReplyContent
			}

		case types.WechatReplyRuleKeyword:
			// 关键词匹配（仅对文本消息）
			if msgType == types.WechatMsgTypeText && content != "" {
				if matchKeyword(content, cfg.Keyword, cfg.MatchType) {
					return cfg.ReplyContent
				}
			}

		case types.WechatReplyRuleSubscribe:
			// 关注回复
			if msgType == types.WechatMsgTypeEvent && eventType == types.WechatEventSubscribe {
				return cfg.ReplyContent
			}

		case types.WechatReplyRuleEvent:
			// 事件类型匹配
			if msgType == types.WechatMsgTypeEvent && cfg.EventType == eventType {
				return cfg.ReplyContent
			}

		case types.WechatReplyRuleMsgType:
			// 消息类型匹配
			if cfg.MsgType == msgType {
				return cfg.ReplyContent
			}
		}
	}

	return defaultReply
}

// matchKeyword 关键词匹配
func matchKeyword(content, keyword string, matchType types.WechatReplyMatchType) bool {
	if keyword == "" {
		return false
	}

	switch matchType {
	case types.WechatMatchExact:
		return content == keyword
	case types.WechatMatchContains:
		return strings.Contains(content, keyword)
	case types.WechatMatchRegex:
		re, err := regexp.Compile(keyword)
		if err != nil {
			return false
		}
		return re.MatchString(content)
	default:
		return strings.Contains(content, keyword)
	}
}

// SetDBConfigs 设置数据库配置
func (c *ReplyConfig) SetDBConfigs(configs []*types.WechatReplyConfig) {
	c.DBConfigs = configs
}
