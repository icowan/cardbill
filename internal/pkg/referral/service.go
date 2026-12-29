package referral

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/redis/go-redis/v9"
	qrcode "github.com/skip2/go-qrcode"
	xdraw "golang.org/x/image/draw"
	"gorm.io/gorm"

	"github.com/icowan/cardbill/internal/repository"
	"github.com/icowan/cardbill/internal/repository/types"
	"github.com/icowan/cardbill/internal/services/wechat"
)

// Service 推荐系统服务接口
type Service interface {
	// GetOrCreateCode 获取或创建推荐码
	GetOrCreateCode(ctx context.Context, accountId uint) (*CodeResponse, error)
	// GetStats 推荐统计
	GetStats(ctx context.Context, accountId uint) (*StatsResponse, error)
	// GetReferralList 推荐列表
	GetReferralList(ctx context.Context, accountId uint, req ListRequest) (*ListResponse, error)
	// GetWechatShareConfig 微信JS-SDK分享配置
	GetWechatShareConfig(ctx context.Context, accountId uint, req ShareConfigRequest) (*ShareConfigResponse, error)
	// GetQRCode 生成推广二维码
	GetQRCode(ctx context.Context, accountId uint, req QRCodeRequest) (*QRCodeResponse, error)
}

// Redis Key 前缀
const (
	ReferralCodeKeyPrefix = "invest:referral:" // 推荐码快速查找
)

// 推荐码字符集（排除易混淆字符：0OI1）
const codeCharset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// 推荐码长度
const codeLength = 8

// 推荐码缓存有效期
const codeCacheExpiry = 24 * time.Hour

// 微信带参二维码有效期（30天）
const wechatQRCodeExpireSeconds = 30 * 24 * 60 * 60

// CreationOptions 创建选项
type CreationOptions struct {
	traceId      string
	logger       log.Logger
	repository   repository.Repository
	wechatSvc    wechat.Service
	rdb          redis.UniversalClient
	shareBaseURL string
	logoImage    []byte // logo PNG 图片数据，用于叠加到 URL 二维码中心
}

// CreationOption 选项函数
type CreationOption func(*CreationOptions)

func WithTraceId(traceId string) CreationOption {
	return func(o *CreationOptions) {
		o.traceId = traceId
	}
}

func WithLogger(logger log.Logger) CreationOption {
	return func(o *CreationOptions) {
		o.logger = log.With(logger, "pkg", "referral")
	}
}

func WithRepository(repo repository.Repository) CreationOption {
	return func(o *CreationOptions) {
		o.repository = repo
	}
}

func WithWechatService(svc wechat.Service) CreationOption {
	return func(o *CreationOptions) {
		o.wechatSvc = svc
	}
}

func WithRedisClient(rdb redis.UniversalClient) CreationOption {
	return func(o *CreationOptions) {
		o.rdb = rdb
	}
}

func WithShareBaseURL(url string) CreationOption {
	return func(o *CreationOptions) {
		o.shareBaseURL = url
	}
}

func WithLogoImage(logoData []byte) CreationOption {
	return func(o *CreationOptions) {
		o.logoImage = logoData
	}
}

type service struct {
	options *CreationOptions
}

// NewService 创建服务
func NewService(opts ...CreationOption) Service {
	options := &CreationOptions{
		logger: log.NewNopLogger(),
	}
	for _, opt := range opts {
		opt(options)
	}
	return &service{options: options}
}

// GetOrCreateCode 获取或创建推荐码
func (s *service) GetOrCreateCode(ctx context.Context, accountId uint) (*CodeResponse, error) {
	logger := log.With(s.options.logger, s.options.traceId, ctx.Value(s.options.traceId))

	// 查询现有有效推荐码
	code, err := s.options.repository.Referral().GetCodeByAccountID(ctx, accountId)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		_ = level.Error(logger).Log("action", "查询推荐码", "accountId", accountId, "err", err)
		return nil, err
	}

	if code != nil {
		return &CodeResponse{
			Code:     code.Code,
			ShareURL: s.buildShareURL(code.Code),
		}, nil
	}

	// 生成新推荐码
	newCode := s.generateCode()

	referralCode := &types.ReferralCode{
		AccountID: accountId,
		Code:      newCode,
		Status:    types.ReferralCodeStatusActive,
	}
	if err := s.options.repository.Referral().CreateCode(ctx, referralCode); err != nil {
		_ = level.Error(logger).Log("action", "创建推荐码", "accountId", accountId, "err", err)
		return nil, err
	}

	// 缓存到 Redis
	if s.options.rdb != nil {
		key := fmt.Sprintf("%s%s", ReferralCodeKeyPrefix, newCode)
		_ = s.options.rdb.Set(ctx, key, accountId, codeCacheExpiry).Err()
	}

	return &CodeResponse{
		Code:     newCode,
		ShareURL: s.buildShareURL(newCode),
	}, nil
}

// GetStats 推荐统计
func (s *service) GetStats(ctx context.Context, accountId uint) (*StatsResponse, error) {
	logger := log.With(s.options.logger, s.options.traceId, ctx.Value(s.options.traceId))

	// 获取推荐码
	codeResp, err := s.GetOrCreateCode(ctx, accountId)
	if err != nil {
		return nil, err
	}

	// 统计已激活推荐数量
	count, err := s.options.repository.Referral().CountByReferrerID(ctx, accountId)
	if err != nil {
		_ = level.Error(logger).Log("action", "统计推荐数量", "accountId", accountId, "err", err)
		return nil, err
	}

	// 统计待激活数量
	pendingCount, err := s.options.repository.Referral().CountPendingByReferrerID(ctx, accountId)
	if err != nil {
		_ = level.Error(logger).Log("action", "统计待激活数量", "accountId", accountId, "err", err)
		return nil, err
	}

	// 统计本月推荐数量
	monthlyCount, err := s.options.repository.Referral().CountMonthlyByReferrerID(ctx, accountId)
	if err != nil {
		_ = level.Error(logger).Log("action", "统计本月推荐数量", "accountId", accountId, "err", err)
		return nil, err
	}

	return &StatsResponse{
		TotalReferrals:   count,
		PendingReferrals: pendingCount,
		MonthlyReferrals: monthlyCount,
		Code:             codeResp.Code,
	}, nil
}

// GetReferralList 推荐列表
func (s *service) GetReferralList(ctx context.Context, accountId uint, req ListRequest) (*ListResponse, error) {
	logger := log.With(s.options.logger, s.options.traceId, ctx.Value(s.options.traceId))

	// 默认分页
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}

	offset := (req.Page - 1) * req.PageSize

	referrals, total, err := s.options.repository.Referral().ListByReferrerID(ctx, accountId, offset, req.PageSize)
	if err != nil {
		_ = level.Error(logger).Log("action", "获取推荐列表", "accountId", accountId, "err", err)
		return nil, err
	}

	items := make([]ReferralItem, 0, len(referrals))
	for _, ref := range referrals {
		item := ReferralItem{
			Channel:   ref.Channel,
			Status:    ref.Status,
			CreatedAt: &ref.CreatedAt,
		}

		if ref.Status == types.ReferralStatusActivated && ref.AccountID > 0 {
			// 获取被推荐人手机号
			account, err := s.options.repository.Auth().GetAccountByID(ctx, ref.AccountID)
			if err == nil && account != nil {
				item.Phone = maskPhone(account.Phone)
			}
			// 微信渠道优先显示昵称和头像
			if ref.Channel == types.ReferralChannelQRCode || ref.Channel == types.ReferralChannelWechat {
				binding, err := s.options.repository.Wechat().GetByAccountID(ctx, ref.AccountID)
				if err == nil && binding != nil && binding.Nickname != "" {
					item.Nickname = binding.Nickname
					item.Avatar = binding.Avatar
				}
			}
		}

		items = append(items, item)
	}

	return &ListResponse{
		Total: total,
		List:  items,
	}, nil
}

// GetWechatShareConfig 微信JS-SDK分享配置
func (s *service) GetWechatShareConfig(ctx context.Context, accountId uint, req ShareConfigRequest) (*ShareConfigResponse, error) {
	logger := log.With(s.options.logger, s.options.traceId, ctx.Value(s.options.traceId))

	if s.options.wechatSvc == nil {
		return nil, errors.New("微信服务未配置")
	}

	// 获取推荐码
	codeResp, err := s.GetOrCreateCode(ctx, accountId)
	if err != nil {
		return nil, err
	}

	// 获取 JS-SDK 签名
	config, err := s.options.wechatSvc.GetJSSDKConfig(ctx, req.URL)
	if err != nil {
		_ = level.Error(logger).Log("action", "获取JS-SDK签名", "accountId", accountId, "url", req.URL, "err", err)
		return nil, err
	}

	return &ShareConfigResponse{
		AppId:     config.AppId,
		Timestamp: config.Timestamp,
		NonceStr:  config.NonceStr,
		Signature: config.Signature,
		ShareURL:  s.buildShareURL(codeResp.Code),
		Code:      codeResp.Code,
	}, nil
}

// GetQRCode 生成推广二维码
func (s *service) GetQRCode(ctx context.Context, accountId uint, req QRCodeRequest) (*QRCodeResponse, error) {
	logger := log.With(s.options.logger, s.options.traceId, ctx.Value(s.options.traceId))

	// 获取推荐码
	codeResp, err := s.GetOrCreateCode(ctx, accountId)
	if err != nil {
		return nil, err
	}

	switch req.Type {
	case "wechat":
		// 微信带参数临时二维码
		if s.options.wechatSvc == nil {
			return nil, errors.New("微信服务未配置")
		}
		sceneStr := fmt.Sprintf("ref:%s", codeResp.Code)
		result, err := s.options.wechatSvc.GenerateQRCode(ctx, sceneStr, wechatQRCodeExpireSeconds)
		if err != nil {
			_ = level.Error(logger).Log("action", "生成微信二维码", "accountId", accountId, "err", err)
			return nil, err
		}
		return &QRCodeResponse{
			Type:      "wechat",
			QRCodeURL: result.QRCodeURL,
			Code:      codeResp.Code,
		}, nil

	default:
		// 普通 URL 二维码（High 纠错等级，支持 logo 覆盖约 20%）
		shareURL := s.buildShareURL(codeResp.Code)
		qrPNG, err := qrcode.Encode(shareURL, qrcode.High, 256)
		if err != nil {
			_ = level.Error(logger).Log("action", "生成URL二维码", "accountId", accountId, "err", err)
			return nil, err
		}

		// 叠加 logo
		if len(s.options.logoImage) > 0 {
			qrPNG, err = overlayLogo(qrPNG, s.options.logoImage)
			if err != nil {
				_ = level.Warn(logger).Log("action", "叠加logo失败，使用原始二维码", "err", err)
				// 失败时使用无 logo 的二维码，不影响功能
				qrPNG, _ = qrcode.Encode(shareURL, qrcode.High, 256)
			}
		}

		dataURI := "data:image/png;base64," + base64.StdEncoding.EncodeToString(qrPNG)
		return &QRCodeResponse{
			Type:      "url",
			QRCodeURL: dataURI,
			Code:      codeResp.Code,
		}, nil
	}
}

// ========== 私有方法 ==========

// generateCode 生成推荐码
func (s *service) generateCode() string {
	b := make([]byte, codeLength)
	_, _ = rand.Read(b)
	code := make([]byte, codeLength)
	for i := range code {
		code[i] = codeCharset[int(b[i])%len(codeCharset)]
	}
	return string(code)
}

// buildShareURL 构建分享链接
func (s *service) buildShareURL(code string) string {
	if s.options.shareBaseURL == "" {
		return ""
	}
	return fmt.Sprintf("%s/r/%s", s.options.shareBaseURL, code)
}

// overlayLogo 将 logo 叠加到二维码中心
// logo 缩放到二维码尺寸的 20%，配合 High 纠错等级（30% 容错）确保可扫码
func overlayLogo(qrPNG []byte, logoPNG []byte) ([]byte, error) {
	// 解码二维码图片
	qrImg, err := png.Decode(bytes.NewReader(qrPNG))
	if err != nil {
		return nil, err
	}

	// 解码 logo 图片
	logoImg, err := png.Decode(bytes.NewReader(logoPNG))
	if err != nil {
		return nil, err
	}

	qrBounds := qrImg.Bounds()
	qrSize := qrBounds.Dx()

	// logo 缩放到二维码的 20%
	logoSize := qrSize / 5
	if logoSize < 16 {
		logoSize = 16
	}

	// 创建可绘制的画布，复制二维码
	canvas := image.NewRGBA(qrBounds)
	draw.Draw(canvas, qrBounds, qrImg, qrBounds.Min, draw.Src)

	// 缩放 logo
	scaledLogo := image.NewRGBA(image.Rect(0, 0, logoSize, logoSize))
	xdraw.CatmullRom.Scale(scaledLogo, scaledLogo.Bounds(), logoImg, logoImg.Bounds(), xdraw.Over, nil)

	// 计算居中位置
	offset := (qrSize - logoSize) / 2
	logoRect := image.Rect(offset, offset, offset+logoSize, offset+logoSize)

	// 叠加 logo 到二维码中心
	draw.Draw(canvas, logoRect, scaledLogo, image.Point{}, draw.Over)

	// 编码为 PNG
	var buf bytes.Buffer
	if err := png.Encode(&buf, canvas); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// maskPhone 手机号脱敏
func maskPhone(phone string) string {
	n := len(phone)
	switch {
	case n <= 4:
		return phone
	case n <= 7:
		return phone[:2] + "****" + phone[n-1:]
	default:
		return phone[:3] + "****" + phone[n-2:]
	}
}
