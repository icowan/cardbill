package wechatcallback

import "encoding/xml"

// WechatMessage 微信推送的消息/事件结构（XML解析用）
type WechatMessage struct {
	XMLName      xml.Name `xml:"xml"`
	ToUserName   string   `xml:"ToUserName"`
	FromUserName string   `xml:"FromUserName"`
	CreateTime   int64    `xml:"CreateTime"`
	MsgType      string   `xml:"MsgType"`
	MsgId        int64    `xml:"MsgId,omitempty"`

	// 文本消息
	Content string `xml:"Content,omitempty"`

	// 图片消息
	PicUrl  string `xml:"PicUrl,omitempty"`
	MediaId string `xml:"MediaId,omitempty"`

	// 语音消息
	Format      string `xml:"Format,omitempty"`
	Recognition string `xml:"Recognition,omitempty"`

	// 视频消息
	ThumbMediaId string `xml:"ThumbMediaId,omitempty"`

	// 位置消息
	LocationX float64 `xml:"Location_X,omitempty"`
	LocationY float64 `xml:"Location_Y,omitempty"`
	Scale     int     `xml:"Scale,omitempty"`
	Label     string  `xml:"Label,omitempty"`

	// 链接消息
	Title       string `xml:"Title,omitempty"`
	Description string `xml:"Description,omitempty"`
	Url         string `xml:"Url,omitempty"`

	// 事件
	Event     string `xml:"Event,omitempty"`
	EventKey  string `xml:"EventKey,omitempty"`
	Ticket    string `xml:"Ticket,omitempty"`
	Latitude  string `xml:"Latitude,omitempty"`
	Longitude string `xml:"Longitude,omitempty"`
	Precision string `xml:"Precision,omitempty"`

	// 小程序
	AppId    string `xml:"AppId,omitempty"`
	PagePath string `xml:"PagePath,omitempty"`
}

// WechatReplyMessage 微信回复消息结构
type WechatReplyMessage struct {
	XMLName      xml.Name `xml:"xml"`
	ToUserName   string   `xml:"ToUserName"`
	FromUserName string   `xml:"FromUserName"`
	CreateTime   int64    `xml:"CreateTime"`
	MsgType      string   `xml:"MsgType"`
	Content      string   `xml:"Content,omitempty"`
}

// ServerVerifyRequest 服务器验证请求
type ServerVerifyRequest struct {
	Signature string `json:"signature"`
	Timestamp string `json:"timestamp"`
	Nonce     string `json:"nonce"`
	Echostr   string `json:"echostr"`
}

// MessagePushRequest 消息推送请求
type MessagePushRequest struct {
	Signature    string `json:"signature"`
	Timestamp    string `json:"timestamp"`
	Nonce        string `json:"nonce"`
	OpenId       string `json:"openid,omitempty"`
	EncryptType  string `json:"encrypt_type,omitempty"`
	MsgSignature string `json:"msg_signature,omitempty"`
	RawBody      []byte `json:"-"`
}

// HandleMessageResponse 消息处理响应
type HandleMessageResponse struct {
	Success   bool   `json:"success"`
	ReplyXML  string `json:"-"`
	MessageID uint   `json:"message_id,omitempty"`
}
