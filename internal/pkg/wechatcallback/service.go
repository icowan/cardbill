package wechatcallback

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ArtisanCloud/PowerWeChat/v3/src/kernel/contract"
	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/redis/go-redis/v9"

	"github.com/icowan/cardbill/internal/repository"
	"github.com/icowan/cardbill/internal/repository/types"
	"github.com/icowan/cardbill/internal/services/wechat"
)

// Service 微信回调服务接口
type Service interface {
	// VerifyServer 验证服务器配置（微信服务器验证）
	VerifyServer(ctx context.Context, req ServerVerifyRequest) (echostr string, err error)
	// HandleMessage 处理消息推送
	HandleMessage(ctx context.Context, openId string, msg *WechatMessage, rawXML string) (*HandleMessageResponse, error)
	// ServeHTTP 使用 PowerWeChat 处理 HTTP 请求（GET验证 + POST消息）
	ServeHTTP(ctx context.Context, r *http.Request) (*http.Response, error)
}

// LLMHandler LLM处理接口
type LLMHandler interface {
	// Process 处理消息并返回LLM响应
	// input 包含消息的完整信息（文本内容、媒体URL等）
	Process(ctx context.Context, openId string, input *LLMInput) (response string, err error)
}

// LLMInput LLM 处理输入
type LLMInput struct {
	Content string // 文本内容（文本消息 / 语音识别结果）
	MsgType string // 消息类型：text, image, voice
	PicUrl  string // 图片URL（图片消息）
	MediaId string // 媒体ID（图片/语音/视频）
}

// CreationOptions 服务创建选项
type CreationOptions struct {
	traceId       string
	logger        log.Logger
	repository    repository.Repository
	rdb           redis.UniversalClient // Redis（扫码推荐码暂存）
	replyConfig   *ReplyConfig          // 回复配置
	llmHandler    LLMHandler            // LLM处理器（预留）
	wechatSvc     wechat.Service        // 微信服务（PowerWeChat SDK）
	appID         string                // 公众号 AppID（用于加载数据库配置）
	callbackToken string                // 公众号回调 Token
	aesKey        string                // 公众号回调 AESKey
	shareBaseURL  string                // 推广分享基础URL（用于扫码回复注册链接）
	cardImageURL  string                // 图文卡片封面图URL
}

type CreationOption func(*CreationOptions)

func WithTraceId(traceId string) CreationOption {
	return func(o *CreationOptions) {
		o.traceId = traceId
	}
}

func WithLogger(logger log.Logger) CreationOption {
	return func(o *CreationOptions) {
		o.logger = log.With(logger, "pkg", "wechatcallback")
	}
}

func WithRepository(repo repository.Repository) CreationOption {
	return func(o *CreationOptions) {
		o.repository = repo
	}
}

func WithReplyConfig(config *ReplyConfig) CreationOption {
	return func(o *CreationOptions) {
		o.replyConfig = config
	}
}

func WithRedisClient(rdb redis.UniversalClient) CreationOption {
	return func(o *CreationOptions) {
		o.rdb = rdb
	}
}

func WithWechatService(svc wechat.Service) CreationOption {
	return func(o *CreationOptions) {
		o.wechatSvc = svc
	}
}

func WithLLMHandler(handler LLMHandler) CreationOption {
	return func(o *CreationOptions) {
		o.llmHandler = handler
	}
}

func WithAppID(appID string) CreationOption {
	return func(o *CreationOptions) {
		o.appID = appID
	}
}

func WithCallbackToken(token string) CreationOption {
	return func(o *CreationOptions) {
		o.callbackToken = token
	}
}

func WithAESKey(aesKey string) CreationOption {
	return func(o *CreationOptions) {
		o.aesKey = aesKey
	}
}

func WithShareBaseURL(url string) CreationOption {
	return func(o *CreationOptions) {
		o.shareBaseURL = url
	}
}

func WithCardImageURL(url string) CreationOption {
	return func(o *CreationOptions) {
		o.cardImageURL = url
	}
}

type service struct {
	options *CreationOptions
}

// NewService 创建微信回调服务。
func NewService(opts ...CreationOption) (Service, error) {
	options := &CreationOptions{
		logger:      log.NewNopLogger(),
		traceId:     "traceId",
		replyConfig: DefaultReplyConfig(),
	}
	for _, opt := range opts {
		opt(options)
	}
	if options.replyConfig == nil {
		options.replyConfig = DefaultReplyConfig()
	}

	if options.llmHandler != nil && strings.TrimSpace(options.callbackToken) == "" {
		return nil, fmt.Errorf("wechat callback token is required when LLM callback is enabled")
	}

	return &service{options: options}, nil
}

// New 创建微信回调服务。
func New(opts ...CreationOption) (Service, error) {
	return NewService(opts...)
}

// VerifyServer 验证服务器配置（保留兼容，实际使用 ServeHTTP）
func (s *service) VerifyServer(ctx context.Context, req ServerVerifyRequest) (string, error) {
	// 此方法保留用于兼容，实际验证由 ServeHTTP 完成
	// 直接返回 echostr，签名验证在 ServeHTTP 中由 PowerWeChat SDK 完成
	return req.Echostr, nil
}

// ServeHTTP 使用 PowerWeChat 处理 HTTP 请求
func (s *service) ServeHTTP(ctx context.Context, r *http.Request) (*http.Response, error) {
	logger := log.With(s.options.logger, s.options.traceId, ctx.Value(s.options.traceId))
	if r.Method == http.MethodPost && strings.EqualFold(r.URL.Query().Get("encrypt_type"), "aes") && strings.TrimSpace(s.options.aesKey) == "" {
		return nil, fmt.Errorf("encrypted WeChat callback requires AES key")
	}

	if s.options.wechatSvc == nil {
		_ = level.Error(logger).Log(
			"action", "处理微信回调",
			"err", "微信服务未初始化",
		)
		return nil, fmt.Errorf("wechat service not initialized")
	}

	app := s.options.wechatSvc.GetApp()
	if app == nil {
		_ = level.Error(logger).Log(
			"action", "处理微信回调",
			"err", "PowerWeChat App 未初始化",
		)
		return nil, fmt.Errorf("wechat app not initialized")
	}

	// GET 请求：服务器验证
	if r.Method == http.MethodGet {
		_ = level.Info(logger).Log(
			"action", "验证服务器",
			"method", r.Method,
		)
		return app.Server.VerifyURL(r)
	}
	// POST 请求：消息推送处理
	_ = level.Info(logger).Log(
		"action", "处理消息推送",
		"method", r.Method,
	)

	return app.Server.Notify(r, func(event contract.EventInterface) interface{} {
		// 获取消息内容
		msgType := event.GetMsgType()
		eventType := event.GetEvent()
		openId := event.GetFromUserName()
		toUser := event.GetToUserName()
		createTime := event.GetCreateTime()

		_ = level.Info(logger).Log(
			"action", "收到微信消息",
			"openId", openId,
			"msgType", msgType,
			"eventType", eventType,
		)

		// 处理扫码推荐事件（返回非nil时作为优先回复，可能是 string 或 []*object.HashMap 图文卡片）
		var scanReply interface{}
		if msgType == "event" && (eventType == "subscribe" || eventType == "SCAN") {
			scanReply = s.handleScanReferral(ctx, openId, eventType, event)
		}

		// 保存消息到数据库
		dbMsg := &types.WechatMessage{
			MsgType:       msgType,
			EventType:     eventType,
			FromUserName:  openId,
			ToUserName:    toUser,
			CreateTime:    int64(createTime),
			ProcessStatus: types.WechatProcessStatusReceived,
		}

		// 保存原始 XML
		if rawContent := event.GetContent(); len(rawContent) > 0 {
			dbMsg.RawXML = string(rawContent)
		}

		// 按消息类型解析具体字段（GetContent 返回的是整条消息的原始 XML，不是文本内容）
		switch msgType {
		case types.WechatMsgTypeText:
			var textMsg struct {
				Content string `xml:"Content"`
				MsgID   string `xml:"MsgId"`
			}
			if err := event.ReadMessage(&textMsg); err == nil {
				dbMsg.Content = textMsg.Content
				dbMsg.MsgId = textMsg.MsgID
			}
		case types.WechatMsgTypeImage:
			var imgMsg struct {
				PicUrl  string `xml:"PicUrl"`
				MediaId string `xml:"MediaId"`
				MsgID   string `xml:"MsgId"`
			}
			if err := event.ReadMessage(&imgMsg); err == nil {
				dbMsg.PicUrl = imgMsg.PicUrl
				dbMsg.MediaId = imgMsg.MediaId
				dbMsg.MsgId = imgMsg.MsgID
			}
		case types.WechatMsgTypeVoice:
			var voiceMsg struct {
				MediaId     string `xml:"MediaId"`
				Format      string `xml:"Format"`
				Recognition string `xml:"Recognition"`
				MsgID       string `xml:"MsgId"`
			}
			if err := event.ReadMessage(&voiceMsg); err == nil {
				dbMsg.MediaId = voiceMsg.MediaId
				dbMsg.Format = voiceMsg.Format
				dbMsg.Recognition = voiceMsg.Recognition
				dbMsg.MsgId = voiceMsg.MsgID
			}
		}

		if s.options.repository != nil && dbMsg.MsgId != "" {
			if existing, err := s.options.repository.WechatMsg().GetByMsgId(ctx, dbMsg.MsgId); err == nil && existing != nil {
				if reply := persistedReply(existing); reply != "" {
					s.repairPersistedReply(ctx, logger, existing, reply)
					return reply
				}
			}
		}

		if s.options.repository != nil {
			if err := s.options.repository.WechatMsg().Create(ctx, dbMsg); err != nil {
				_ = level.Error(logger).Log(
					"action", "保存微信消息",
					"openId", openId,
					"msgType", msgType,
					"err", err,
				)
			}
		}

		// 扫码推荐回复优先（可能是图文卡片或文本）
		if scanReply != nil {
			// 更新数据库回复状态
			if s.options.repository != nil && dbMsg.ID > 0 {
				replyDesc := "news"
				if str, ok := scanReply.(string); ok {
					replyDesc = str
				}
				if err := s.options.repository.WechatMsg().UpdateReply(ctx, dbMsg.ID, replyDesc, "text", types.WechatProcessStatusReplied); err != nil {
					_ = level.Warn(logger).Log("action", "保存扫码回复失败", "openId", openId, "err", err)
				}
			}
			return scanReply
		}

		// 通用回复配置
		replyConfig := s.replyConfig(ctx)
		replyContent := replyConfig.GetReplyWithContent(msgType, eventType, dbMsg.Content)

		// LLM 智能回复（文本/图片/语音消息）
		if s.options.llmHandler != nil && isLLMSupportedMsgType(msgType) {
			input := &LLMInput{
				Content: dbMsg.Content,
				MsgType: msgType,
				PicUrl:  dbMsg.PicUrl,
				MediaId: dbMsg.MediaId,
			}
			// 语音消息使用识别结果作为内容
			if msgType == types.WechatMsgTypeVoice && dbMsg.Recognition != "" {
				input.Content = dbMsg.Recognition
			}
			// 至少要有文本内容或图片才调用 LLM
			if input.Content != "" || input.PicUrl != "" {
				llmResp, llmErr := s.options.llmHandler.Process(ctx, openId, input)
				if llmErr != nil {
					_ = level.Warn(logger).Log("action", "LLM回复失败，使用默认回复", "openId", openId, "err", llmErr)
				} else if llmResp != "" {
					replyContent = llmResp
					// 记录 LLM 回复到数据库（用于历史消息加载）
					if s.options.repository != nil && dbMsg.ID > 0 {
						if err := s.options.repository.WechatMsg().UpdateLLMResponse(ctx, dbMsg.ID, llmResp); err != nil {
							_ = level.Warn(logger).Log("action", "保存LLM回复失败", "openId", openId, "err", err)
						}
					}
				}
			}
		}

		if replyContent == "" {
			return nil
		}

		// 更新数据库
		if s.options.repository != nil && dbMsg.ID > 0 {
			if err := s.options.repository.WechatMsg().UpdateReply(ctx, dbMsg.ID, replyContent, "text", types.WechatProcessStatusReplied); err != nil {
				_ = level.Warn(logger).Log("action", "保存微信回复失败", "openId", openId, "err", err)
			}
		}

		return replyContent
	})
}

// HandleMessage 处理消息推送
func (s *service) HandleMessage(ctx context.Context, openId string, msg *WechatMessage, rawXML string) (*HandleMessageResponse, error) {
	logger := log.With(s.options.logger, s.options.traceId, ctx.Value(s.options.traceId))
	if msg == nil {
		return nil, fmt.Errorf("wechat message is required")
	}

	if s.options.repository != nil && msg.MsgId != 0 {
		if existing, err := s.options.repository.WechatMsg().GetByMsgId(ctx, strconv.FormatInt(msg.MsgId, 10)); err == nil && existing != nil {
			if reply := persistedReply(existing); reply != "" {
				s.repairPersistedReply(ctx, logger, existing, reply)
				return &HandleMessageResponse{
					Success:   true,
					ReplyXML:  s.buildTextReply(msg.FromUserName, msg.ToUserName, reply),
					MessageID: existing.ID,
				}, nil
			}
		}
	}

	// 1. 保存消息到数据库
	msgID := ""
	if msg.MsgId != 0 {
		msgID = strconv.FormatInt(msg.MsgId, 10)
	}
	dbMsg := &types.WechatMessage{
		MsgId:         msgID,
		MsgType:       msg.MsgType,
		EventType:     msg.Event,
		FromUserName:  msg.FromUserName,
		ToUserName:    msg.ToUserName,
		CreateTime:    msg.CreateTime,
		Content:       msg.Content,
		MediaId:       msg.MediaId,
		PicUrl:        msg.PicUrl,
		Format:        msg.Format,
		Recognition:   msg.Recognition,
		ThumbMediaId:  msg.ThumbMediaId,
		LocationX:     msg.LocationX,
		LocationY:     msg.LocationY,
		Scale:         msg.Scale,
		Label:         msg.Label,
		Title:         msg.Title,
		Description:   msg.Description,
		Url:           msg.Url,
		EventKey:      msg.EventKey,
		Ticket:        msg.Ticket,
		RawXML:        rawXML,
		ProcessStatus: types.WechatProcessStatusReceived,
	}

	if s.options.repository != nil {
		if err := s.options.repository.WechatMsg().Create(ctx, dbMsg); err != nil {
			_ = level.Error(logger).Log(
				"action", "保存微信消息",
				"openId", openId,
				"msgType", msg.MsgType,
				"err", err,
			)
			// 保存失败不影响回复
		}
	}

	// 2. 获取回复内容
	replyConfig := s.replyConfig(ctx)
	replyContent := replyConfig.GetReply(msg.MsgType, msg.Event)

	// 3. LLM 智能回复（文本/图片/语音消息）
	if s.options.llmHandler != nil && isLLMSupportedMsgType(msg.MsgType) {
		input := &LLMInput{
			Content: msg.Content,
			MsgType: msg.MsgType,
			PicUrl:  msg.PicUrl,
			MediaId: msg.MediaId,
		}
		if msg.MsgType == types.WechatMsgTypeVoice && msg.Recognition != "" {
			input.Content = msg.Recognition
		}
		if input.Content != "" || input.PicUrl != "" {
			llmResponse, llmErr := s.options.llmHandler.Process(ctx, openId, input)
			if llmErr != nil {
				_ = level.Warn(logger).Log("action", "LLM回复失败", "openId", openId, "err", llmErr)
			} else if llmResponse != "" {
				replyContent = llmResponse
				// 同步记录 LLM 回复，确保重复投递可以复用完整回复
				if s.options.repository != nil && dbMsg.ID > 0 {
					if err := s.options.repository.WechatMsg().UpdateLLMResponse(ctx, dbMsg.ID, llmResponse); err != nil {
						_ = level.Warn(logger).Log("action", "保存LLM回复失败", "openId", openId, "err", err)
					}
				}
			}
		}
	}

	// 5. 构建回复 XML
	var replyXML string
	if replyContent != "" {
		replyXML = s.buildTextReply(msg.FromUserName, msg.ToUserName, replyContent)
		dbMsg.ReplyContent = replyContent
		dbMsg.ReplyType = "text"
		dbMsg.ProcessStatus = types.WechatProcessStatusReplied
	}

	// 6. 更新数据库记录
	if s.options.repository != nil && dbMsg.ID > 0 {
		if err := s.options.repository.WechatMsg().UpdateReply(ctx, dbMsg.ID, replyContent, "text", dbMsg.ProcessStatus); err != nil {
			_ = level.Warn(logger).Log("action", "保存微信回复失败", "openId", openId, "err", err)
		}
	}

	_ = level.Info(logger).Log(
		"action", "处理微信消息",
		"openId", openId,
		"msgType", msg.MsgType,
		"eventType", msg.Event,
		"hasReply", replyContent != "",
	)

	return &HandleMessageResponse{
		Success:   true,
		ReplyXML:  replyXML,
		MessageID: dbMsg.ID,
	}, nil
}

func persistedReply(message *types.WechatMessage) string {
	if message == nil {
		return ""
	}
	if message.ReplyContent != "" {
		return message.ReplyContent
	}
	if message.LLMProcessed {
		return message.LLMResponse
	}
	return ""
}

func (s *service) repairPersistedReply(ctx context.Context, logger log.Logger, message *types.WechatMessage, reply string) {
	if message.ReplyContent != "" || message.ID == 0 || s.options.repository == nil {
		return
	}
	if err := s.options.repository.WechatMsg().UpdateReply(ctx, message.ID, reply, "text", types.WechatProcessStatusReplied); err != nil {
		_ = level.Warn(logger).Log("action", "修复微信回复持久化失败", "openId", message.FromUserName, "err", err)
	}
}

func (s *service) replyConfig(ctx context.Context) *ReplyConfig {
	config := *s.options.replyConfig
	if s.options.repository == nil || s.options.appID == "" {
		return &config
	}
	dbConfigs, err := s.options.repository.WechatConfig().GetEnabledReplyConfigs(ctx, s.options.appID)
	if err != nil {
		logger := log.With(s.options.logger, s.options.traceId, ctx.Value(s.options.traceId))
		_ = level.Warn(logger).Log("action", "加载微信回复配置失败", "appID", s.options.appID, "err", err)
		return &config
	}
	config.DBConfigs = dbConfigs
	return &config
}

// buildTextReply 构建文本回复 XML
func (s *service) buildTextReply(toUser, fromUser, content string) string {
	reply := WechatReplyMessage{
		ToUserName:   toUser,
		FromUserName: fromUser,
		CreateTime:   time.Now().Unix(),
		MsgType:      "text",
		Content:      content,
	}
	data, _ := xml.Marshal(reply)
	return string(data)
}

// handleScanReferral 处理扫码推荐事件，返回回复内容（图文卡片或文本）
// subscribe 事件 EventKey 格式: qrscene_ref:ABCD1234
// SCAN 事件 EventKey 格式: ref:ABCD1234
func (s *service) handleScanReferral(ctx context.Context, openId, eventType string, event contract.EventInterface) interface{} {
	logger := log.With(s.options.logger, s.options.traceId, ctx.Value(s.options.traceId))

	if s.options.rdb == nil {
		return nil
	}

	// 提取 EventKey
	eventKey := event.GetEventKey()
	if eventKey == "" {
		return nil
	}

	// subscribe 事件的 EventKey 带有 qrscene_ 前缀
	if strings.HasPrefix(eventKey, "qrscene_") {
		eventKey = strings.TrimPrefix(eventKey, "qrscene_")
	}

	// 只处理推荐码场景
	if !strings.HasPrefix(eventKey, "ref:") {
		return nil
	}

	referralCode := strings.TrimPrefix(eventKey, "ref:")
	if referralCode == "" {
		return nil
	}

	// 存入 Redis：openId -> referralCode，24小时TTL
	key := fmt.Sprintf("invest:qr-referral:%s", openId)
	if err := s.options.rdb.Set(ctx, key, referralCode, 24*time.Hour).Err(); err != nil {
		_ = level.Error(logger).Log("action", "保存扫码推荐码", "openId", openId, "referralCode", referralCode, "err", err)
		return nil
	}

	_ = level.Info(logger).Log("action", "扫码推荐码已保存", "openId", openId, "referralCode", referralCode, "eventType", eventType)

	// 创建 pending 推荐记录（同一 OpenID 只记最初那次，反复关注/取关不重复创建）
	if s.options.repository != nil {
		code, err := s.options.repository.Referral().GetCodeByCode(ctx, referralCode)
		if err == nil && code != nil && code.Status == types.ReferralCodeStatusActive {
			existing, _ := s.options.repository.Referral().GetReferralByOpenID(ctx, openId)
			if existing == nil {
				_ = s.options.repository.Referral().CreatePendingReferral(ctx, &types.AccountReferral{
					ReferrerID:   code.AccountID,
					ReferralCode: referralCode,
					Channel:      types.ReferralChannelQRCode,
					Status:       types.ReferralStatusPending,
					OpenID:       openId,
				})
				_ = level.Info(logger).Log("action", "创建pending推荐记录", "openId", openId, "referralCode", referralCode, "referrerID", code.AccountID)
			}
		}
	}

	// 返回注册链接（路径式 URL，微信聊天中不会被截断）
	if s.options.shareBaseURL != "" {
		registerURL := fmt.Sprintf("%s/r/%s", s.options.shareBaseURL, referralCode)
		return fmt.Sprintf("您的好友邀请您加入创小融！\n\n点击下方链接完成注册：\n%s", registerURL)
	}

	// shareBaseURL 未配置，返回引导文字并打印告警
	_ = level.Warn(logger).Log("action", "扫码推荐未配置shareBaseURL", "openId", openId, "referralCode", referralCode)
	return "欢迎关注创小融！您的好友邀请您体验，请联系客服了解更多。"
}

// isLLMSupportedMsgType 判断消息类型是否支持 LLM 处理
func isLLMSupportedMsgType(msgType string) bool {
	return msgType == types.WechatMsgTypeText ||
		msgType == types.WechatMsgTypeImage ||
		msgType == types.WechatMsgTypeVoice
}

// getEventDescription 获取事件描述
func (s *service) getEventDescription(eventType string) string {
	descriptions := map[string]string{
		types.WechatEventSubscribe:   "用户关注",
		types.WechatEventUnsubscribe: "用户取消关注",
		types.WechatEventScan:        "用户扫描二维码",
		types.WechatEventLocation:    "上报地理位置",
		types.WechatEventClick:       "点击菜单",
		types.WechatEventView:        "点击菜单跳转链接",
	}
	if desc, ok := descriptions[eventType]; ok {
		return desc
	}
	return eventType
}
