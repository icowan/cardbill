package wechat

// UserInfo 微信用户信息
type UserInfo struct {
	OpenID   string `json:"openid"`
	UnionID  string `json:"unionid"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"headimgurl"`
	Sex      int    `json:"sex"`
	Province string `json:"province"`
	City     string `json:"city"`
	Country  string `json:"country"`
}

// CallbackMessage 微信回调消息结构
type CallbackMessage struct {
	// 基本信息
	ToUserName   string `json:"ToUserName"`
	FromUserName string `json:"FromUserName"`
	CreateTime   int64  `json:"CreateTime"`
	MsgType      string `json:"MsgType"`
	MsgId        int64  `json:"MsgId,omitempty"`

	// 文本消息
	Content string `json:"Content,omitempty"`

	// 图片消息
	PicUrl  string `json:"PicUrl,omitempty"`
	MediaId string `json:"MediaId,omitempty"`

	// 语音消息
	Format      string `json:"Format,omitempty"`
	Recognition string `json:"Recognition,omitempty"`

	// 视频消息
	ThumbMediaId string `json:"ThumbMediaId,omitempty"`

	// 位置消息
	LocationX float64 `json:"Location_X,omitempty"`
	LocationY float64 `json:"Location_Y,omitempty"`
	Scale     int     `json:"Scale,omitempty"`
	Label     string  `json:"Label,omitempty"`

	// 链接消息
	Title       string `json:"Title,omitempty"`
	Description string `json:"Description,omitempty"`
	Url         string `json:"Url,omitempty"`

	// 事件
	Event    string `json:"Event,omitempty"`
	EventKey string `json:"EventKey,omitempty"`
	Ticket   string `json:"Ticket,omitempty"`
}

// ReplyMessage 回复消息结构
type ReplyMessage struct {
	MsgType string `json:"MsgType"`
	Content string `json:"Content,omitempty"`
	MediaId string `json:"MediaId,omitempty"`
}

// 消息类型常量
const (
	MsgTypeText       = "text"
	MsgTypeImage      = "image"
	MsgTypeVoice      = "voice"
	MsgTypeVideo      = "video"
	MsgTypeShortVideo = "shortvideo"
	MsgTypeLocation   = "location"
	MsgTypeLink       = "link"
	MsgTypeEvent      = "event"
)

// JSSDKConfig JS-SDK配置签名
type JSSDKConfig struct {
	AppId     string `json:"appId"`
	Timestamp int64  `json:"timestamp"`
	NonceStr  string `json:"nonceStr"`
	Signature string `json:"signature"`
}

// QRCodeResult 带参数二维码生成结果
type QRCodeResult struct {
	Ticket    string `json:"ticket"`
	URL       string `json:"url"`
	QRCodeURL string `json:"qrcodeUrl"`
}

// 事件类型常量
const (
	EventSubscribe   = "subscribe"
	EventUnsubscribe = "unsubscribe"
	EventScan        = "SCAN"
	EventLocation    = "LOCATION"
	EventClick       = "CLICK"
	EventView        = "VIEW"
)
