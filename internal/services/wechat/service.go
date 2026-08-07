package wechat

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/ArtisanCloud/PowerWeChat/v3/src/kernel/power"
	"github.com/ArtisanCloud/PowerWeChat/v3/src/officialAccount"
	"github.com/ArtisanCloud/PowerWeChat/v3/src/officialAccount/templateMessage/request"
	"github.com/go-kit/log"
	"github.com/pkg/errors"
)

// Service 微信公众号服务接口
type Service interface {
	// GetOAuthURL 生成网页授权URL
	GetOAuthURL(redirectURI, state, scope string) string
	// GetUserByCode 通过授权code获取用户信息
	GetUserByCode(ctx context.Context, code string) (*UserInfo, error)
	// GetApp 获取 PowerWeChat OfficialAccount 实例（用于 Server 消息处理）
	GetApp() *officialAccount.OfficialAccount
	// HandleServerCallback 处理服务器回调（GET验证 + POST消息处理）
	HandleServerCallback(ctx context.Context, r *http.Request, handler MessageHandler) (*http.Response, error)
	// SendTemplateMessage 发送微信模板消息
	SendTemplateMessage(ctx context.Context, openID, templateID string, data map[string]interface{}, jumpURL string) error
	// GetJSSDKConfig 获取JS-SDK配置签名
	GetJSSDKConfig(ctx context.Context, url string) (*JSSDKConfig, error)
	// GenerateQRCode 生成带参数临时二维码
	GenerateQRCode(ctx context.Context, sceneStr string, expireSeconds int) (*QRCodeResult, error)
}

// MessageHandler 消息处理回调函数
type MessageHandler func(msg *CallbackMessage) *ReplyMessage

// Middleware 中间件
type Middleware func(Service) Service

// CreationOptions 创建选项
type CreationOptions struct {
	logger    log.Logger
	traceId   string
	appID     string
	appSecret string
	token     string // 微信公众号 Token（用于消息验证）
	aesKey    string // 微信公众号 AESKey（用于消息加解密）
}

// CreationOption 创建选项函数
type CreationOption func(*CreationOptions)

// WithLogger 设置日志
func WithLogger(logger log.Logger) CreationOption {
	return func(opts *CreationOptions) {
		opts.logger = log.With(logger, "services", "wechat")
	}
}

// WithTraceId 设置追踪ID
func WithTraceId(traceId string) CreationOption {
	return func(opts *CreationOptions) {
		opts.traceId = traceId
	}
}

// WithAppID 设置公众号AppID
func WithAppID(appID string) CreationOption {
	return func(opts *CreationOptions) {
		opts.appID = appID
	}
}

// WithAppSecret 设置公众号AppSecret
func WithAppSecret(appSecret string) CreationOption {
	return func(opts *CreationOptions) {
		opts.appSecret = appSecret
	}
}

// WithToken 设置公众号消息验证Token
func WithToken(token string) CreationOption {
	return func(opts *CreationOptions) {
		opts.token = token
	}
}

// WithAESKey 设置公众号消息加解密AESKey
func WithAESKey(aesKey string) CreationOption {
	return func(opts *CreationOptions) {
		opts.aesKey = aesKey
	}
}

type service struct {
	opts *CreationOptions
	app  *officialAccount.OfficialAccount
}

// New 创建微信公众号服务
func New(opts ...CreationOption) (Service, error) {
	options := &CreationOptions{
		logger:  log.NewNopLogger(),
		traceId: "traceId",
	}
	for _, opt := range opts {
		opt(options)
	}

	if options.appID == "" || options.appSecret == "" {
		return nil, errors.New("微信公众号 AppID 和 AppSecret 不能为空")
	}

	app, err := officialAccount.NewOfficialAccount(&officialAccount.UserConfig{
		AppID:     options.appID,
		Secret:    options.appSecret,
		Token:     options.token,
		AESKey:    options.aesKey,
		HttpDebug: false,
		Debug:     false,
	})
	if err != nil {
		return nil, errors.Wrap(err, "初始化微信公众号应用失败")
	}

	return &service{
		opts: options,
		app:  app,
	}, nil
}

// GetOAuthURL 生成网页授权URL
// scope: snsapi_base 或 snsapi_userinfo
func (s *service) GetOAuthURL(redirectURI, state, scope string) string {
	if scope == "" {
		scope = "snsapi_userinfo"
	}
	if state == "" {
		state = "STATE"
	}

	encodedRedirectURI := url.QueryEscape(redirectURI)

	return fmt.Sprintf(
		"https://open.weixin.qq.com/connect/oauth2/authorize?appid=%s&redirect_uri=%s&response_type=code&scope=%s&state=%s#wechat_redirect",
		s.opts.appID,
		encodedRedirectURI,
		scope,
		state,
	)
}

// GetUserByCode 通过授权code获取用户信息
func (s *service) GetUserByCode(ctx context.Context, code string) (*UserInfo, error) {
	// 使用 PowerWeChat SDK 的 UserFromCode 方法
	user, err := s.app.OAuth.UserFromCode(code)
	if err != nil {
		return nil, errors.Wrap(err, "获取微信用户信息失败")
	}

	// 获取原始数据以便提取更多信息
	raw, _ := user.GetRaw()

	// 提取 unionid（如果有）
	unionID := ""
	if raw != nil {
		if uid, ok := (*raw)["unionid"].(string); ok {
			unionID = uid
		}
	}

	return &UserInfo{
		OpenID:   user.GetOpenID(),
		UnionID:  unionID,
		Nickname: user.GetNickname(),
		Avatar:   user.GetAvatar(),
	}, nil
}

// GetApp 获取 PowerWeChat OfficialAccount 实例
func (s *service) GetApp() *officialAccount.OfficialAccount {
	return s.app
}

// HandleServerCallback 处理服务器回调
func (s *service) HandleServerCallback(ctx context.Context, r *http.Request, handler MessageHandler) (*http.Response, error) {
	return nil, errors.New("请使用 Server.Notify 方法处理消息回调")
}

// GetJSSDKConfig 获取JS-SDK配置签名
func (s *service) GetJSSDKConfig(ctx context.Context, pageURL string) (*JSSDKConfig, error) {
	// 微信 JS-SDK 签名要求 URL 不包含 # 及其后面部分
	// iOS 微信浏览器使用首次进入页面的 URL 做签名校验，SPA 路由切换后 hash 会变化
	if idx := strings.Index(pageURL, "#"); idx != -1 {
		pageURL = pageURL[:idx]
	}

	signature, err := s.app.JSSDK.ConfigSignature(ctx, pageURL, "", 0)
	if err != nil {
		return nil, errors.Wrap(err, "生成JS-SDK签名失败")
	}
	return &JSSDKConfig{
		AppId:     (*signature)["appId"].(string),
		Timestamp: (*signature)["timestamp"].(int64),
		NonceStr:  (*signature)["nonceStr"].(string),
		Signature: (*signature)["signature"].(string),
	}, nil
}

// GenerateQRCode 生成带参数临时二维码
func (s *service) GenerateQRCode(ctx context.Context, sceneStr string, expireSeconds int) (*QRCodeResult, error) {
	resp, err := s.app.QRCode.Temporary(ctx, sceneStr, expireSeconds)
	if err != nil {
		return nil, errors.Wrap(err, "生成带参数二维码失败")
	}
	return &QRCodeResult{
		Ticket:    resp.Ticket,
		URL:       resp.Url,
		QRCodeURL: s.app.QRCode.URL(resp.Ticket),
	}, nil
}

// SendTemplateMessage 发送微信模板消息
func (s *service) SendTemplateMessage(ctx context.Context, openID, templateID string, data map[string]interface{}, jumpURL string) error {
	// 转换 data 为 PowerWeChat 所需的格式
	hashMap := &power.HashMap{}
	for k, v := range data {
		(*hashMap)[k] = v
	}

	// 使用 PowerWeChat SDK 发送模板消息
	_, err := s.app.TemplateMessage.Send(ctx, &request.RequestTemlateMessage{
		ToUser:     openID,
		TemplateID: templateID,
		URL:        jumpURL,
		Data:       hashMap,
	})
	if err != nil {
		return errors.Wrap(err, "发送模板消息失败")
	}
	return nil
}
