package types

import (
	"gorm.io/gorm"
)

// WechatMessage 微信公众号消息/事件记录表
type WechatMessage struct {
	gorm.Model
	// MsgId 微信消息ID（事件类型可能为空）
	MsgId string `gorm:"column:msg_id;size:64;index;COMMENT:'微信消息ID，事件类型可为空'"`
	// MsgType 消息类型
	MsgType string `gorm:"column:msg_type;size:32;not null;index;COMMENT:'消息类型:text-文本,image-图片,voice-语音,video-视频,shortvideo-小视频,location-位置,link-链接,event-事件'"`
	// EventType 事件类型（仅 MsgType=event 时有值）
	EventType string `gorm:"column:event_type;size:64;index;COMMENT:'事件类型:subscribe-关注,unsubscribe-取关,SCAN-扫码,LOCATION-上报位置,CLICK-菜单点击,VIEW-菜单跳转'"`
	// FromUserName 发送方 OpenID
	FromUserName string `gorm:"column:from_user_name;size:64;not null;index;COMMENT:'发送方OpenID'"`
	// ToUserName 接收方公众号原始ID
	ToUserName string `gorm:"column:to_user_name;size:64;not null;COMMENT:'接收方公众号原始ID'"`
	// CreateTime 微信消息创建时间戳
	CreateTime int64 `gorm:"column:create_time;not null;COMMENT:'微信消息创建时间戳'"`
	// Content 文本消息内容（文本消息）
	Content string `gorm:"column:content;type:text;COMMENT:'文本消息内容'"`
	// MediaId 媒体ID（图片/语音/视频）
	MediaId string `gorm:"column:media_id;size:256;COMMENT:'媒体文件ID'"`
	// PicUrl 图片链接
	PicUrl string `gorm:"column:pic_url;size:1024;COMMENT:'图片链接URL'"`
	// Format 语音格式
	Format string `gorm:"column:format;size:32;COMMENT:'语音格式:amr,speex等'"`
	// Recognition 语音识别结果
	Recognition string `gorm:"column:recognition;type:text;COMMENT:'语音识别结果'"`
	// ThumbMediaId 视频消息缩略图
	ThumbMediaId string `gorm:"column:thumb_media_id;size:256;COMMENT:'视频缩略图媒体ID'"`
	// LocationX 地理位置纬度
	LocationX float64 `gorm:"column:location_x;COMMENT:'地理位置纬度'"`
	// LocationY 地理位置经度
	LocationY float64 `gorm:"column:location_y;COMMENT:'地理位置经度'"`
	// Scale 地图缩放大小
	Scale int `gorm:"column:scale;COMMENT:'地图缩放大小'"`
	// Label 地理位置信息
	Label string `gorm:"column:label;size:256;COMMENT:'地理位置信息'"`
	// Title 链接消息标题
	Title string `gorm:"column:title;size:256;COMMENT:'链接消息标题'"`
	// Description 链接消息描述
	Description string `gorm:"column:description;type:text;COMMENT:'链接消息描述'"`
	// Url 链接消息URL
	Url string `gorm:"column:url;size:1024;COMMENT:'链接消息URL'"`
	// EventKey 事件KEY值
	EventKey string `gorm:"column:event_key;size:256;COMMENT:'事件KEY值，扫码场景值/菜单KEY'"`
	// Ticket 二维码ticket
	Ticket string `gorm:"column:ticket;size:256;COMMENT:'扫码二维码ticket'"`
	// RawXML 原始XML数据
	RawXML string `gorm:"column:raw_xml;type:text;COMMENT:'原始XML数据，用于调试和备查'"`
	// ReplyContent 回复内容
	ReplyContent string `gorm:"column:reply_content;type:text;COMMENT:'自动回复的内容'"`
	// ReplyType 回复类型
	ReplyType string `gorm:"column:reply_type;size:32;COMMENT:'回复类型:text-文本,image-图片,无回复为空'"`
	// ProcessStatus 处理状态
	ProcessStatus string `gorm:"column:process_status;size:32;default:'received';COMMENT:'处理状态:received-已接收,replied-已回复,forwarded-已转发,failed-处理失败'"`
	// ForwardedToWecom 是否已转发到企微
	ForwardedToWecom bool `gorm:"column:forwarded_to_wecom;default:false;COMMENT:'是否已转发到企微群'"`
	// LLMProcessed 是否已LLM处理（预留）
	LLMProcessed bool `gorm:"column:llm_processed;default:false;COMMENT:'是否已通过LLM处理'"`
	// LLMResponse LLM响应内容（预留）
	LLMResponse string `gorm:"column:llm_response;type:text;COMMENT:'LLM处理的响应内容'"`
	// Extra 扩展字段JSON
	Extra *string `gorm:"column:extra;type:json;COMMENT:'扩展字段JSON，存储小程序等特殊消息'"`
}

// TableName 表名
func (WechatMessage) TableName() string {
	return "wechat_messages"
}

// 消息类型常量
const (
	WechatMsgTypeText        = "text"
	WechatMsgTypeImage       = "image"
	WechatMsgTypeVoice       = "voice"
	WechatMsgTypeVideo       = "video"
	WechatMsgTypeShortVideo  = "shortvideo"
	WechatMsgTypeLocation    = "location"
	WechatMsgTypeLink        = "link"
	WechatMsgTypeEvent       = "event"
	WechatMsgTypeMiniProgram = "miniprogrampage"
)

// 事件类型常量
const (
	WechatEventSubscribe   = "subscribe"
	WechatEventUnsubscribe = "unsubscribe"
	WechatEventScan        = "SCAN"
	WechatEventLocation    = "LOCATION"
	WechatEventClick       = "CLICK"
	WechatEventView        = "VIEW"
)

// 处理状态常量
const (
	WechatProcessStatusReceived  = "received"
	WechatProcessStatusReplied   = "replied"
	WechatProcessStatusForwarded = "forwarded"
	WechatProcessStatusFailed    = "failed"
)
