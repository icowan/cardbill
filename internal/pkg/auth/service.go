package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"github.com/golang-jwt/jwt/v4"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	asdjwt "github.com/icowan/cardbill/internal/jwt"
	authrepo "github.com/icowan/cardbill/internal/repository/auth"
	"github.com/icowan/cardbill/internal/repository/types"
)

// 错误定义
var (
	ErrInvalidCredentials = errors.New("用户名或密码错误")
	ErrAccountLocked      = errors.New("账户已锁定，请稍后再试")
	ErrAccountDisabled    = errors.New("账户已禁用")
	ErrAccountNotFound    = errors.New("账户不存在")
	ErrSMSCodeExpired     = errors.New("验证码已过期")
	ErrSMSCodeInvalid     = errors.New("验证码错误")
	ErrSMSSendTooFrequent = errors.New("验证码发送过于频繁，请稍后再试")
	ErrLDAPAuthFailed     = errors.New("LDAP认证失败")
	ErrInvalidEntryMode   = errors.New("无效的入口模式")
	ErrNotSuperAdmin      = errors.New("非超级管理员")
	ErrInvalidToken       = errors.New("无效的Token")
	ErrTenantNotFound     = errors.New("租户不存在")
	ErrNotInTenant        = errors.New("您不属于该租户")
)

// 配置常量
const (
	MaxFailedAttempts  = 5                  // 最大失败次数
	LockDuration       = 15 * time.Minute   // 锁定时长
	SMSCodeExpiry      = 5 * time.Minute    // 验证码有效期
	SMSSendInterval    = 60 * time.Second   // 验证码发送间隔
	TokenExpiry        = 24 * time.Hour     // Token 有效期
	RefreshTokenExpiry = 7 * 24 * time.Hour // Refresh Token 有效期
)

// Redis Key 常量
const (
	SessionTenantKeyPrefix = "session:tenant:" // 会话租户ID前缀, key: session:tenant:{accountId}
)

// Service auth 业务服务接口
type Service interface {
	// 登录相关
	LoginByPassword(ctx context.Context, req LoginByPasswordRequest) (*LoginResponse, error)
	LoginByPhone(ctx context.Context, req LoginByPhoneRequest) (*LoginResponse, error)
	LoginByLDAP(ctx context.Context, req LoginByLDAPRequest) (*LoginResponse, error)

	// 验证码
	SendSMSCode(ctx context.Context, req SendSMSCodeRequest) (*SendSMSCodeResponse, error)

	// 会话管理
	Logout(ctx context.Context, token string, accountID uint) error
	RefreshToken(ctx context.Context, claims *asdjwt.EasyOClaims) (*LoginResponse, error)
	GetCurrentUser(ctx context.Context, claims *asdjwt.EasyOClaims) (*UserInfo, error)

	// 超管入口选择
	SelectEntryMode(ctx context.Context, claims *asdjwt.EasyOClaims, req SelectEntryModeRequest) (*LoginResponse, error)

	// 普通用户租户选择
	SelectTenant(ctx context.Context, claims *asdjwt.EasyOClaims, req SelectTenantRequest) (*LoginResponse, error)
}

// CreationOptions 服务创建选项
type CreationOptions struct {
	logger     log.Logger
	traceIdKey string
	authRepo   authrepo.Service
	rdb        redis.UniversalClient
	ldapConfig *LDAPConfig
	smsConfig  *SMSConfig
}

// CreationOption 选项函数
type CreationOption func(*CreationOptions)

func WithLogger(logger log.Logger) CreationOption {
	return func(opts *CreationOptions) {
		opts.logger = log.With(logger, "pkg", "auth")
	}
}

func WithTraceIdKey(key string) CreationOption {
	return func(opts *CreationOptions) {
		opts.traceIdKey = key
	}
}

func WithAuthRepo(repo authrepo.Service) CreationOption {
	return func(opts *CreationOptions) {
		opts.authRepo = repo
	}
}

func WithRedisClient(rdb redis.UniversalClient) CreationOption {
	return func(opts *CreationOptions) {
		opts.rdb = rdb
	}
}

func WithLDAPConfig(cfg *LDAPConfig) CreationOption {
	return func(opts *CreationOptions) {
		opts.ldapConfig = cfg
	}
}

func WithSMSConfig(cfg *SMSConfig) CreationOption {
	return func(opts *CreationOptions) {
		opts.smsConfig = cfg
	}
}

type service struct {
	opts *CreationOptions
}

// NewService 创建 auth 服务
func NewService(opts ...CreationOption) Service {
	options := &CreationOptions{
		traceIdKey: "traceId",
		logger:     log.NewNopLogger(),
	}
	for _, opt := range opts {
		opt(options)
	}
	return &service{opts: options}
}

// LoginByPassword 账号密码登录
func (s *service) LoginByPassword(ctx context.Context, req LoginByPasswordRequest) (*LoginResponse, error) {
	logger := log.With(s.opts.logger, s.opts.traceIdKey, ctx.Value(s.opts.traceIdKey))

	// 1. 通过 account_no 查找账户
	account, err := s.opts.authRepo.GetAccountByAccountNo(ctx, req.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 尝试通过邮箱查找
			account, err = s.opts.authRepo.GetAccountByEmail(ctx, req.Username)
			if err != nil {
				_ = level.Warn(logger).Log(
					"action", "查找账户",
					"username", req.Username,
					"err", "账户不存在",
				)
				return nil, ErrInvalidCredentials
			}
		} else {
			_ = level.Error(logger).Log(
				"action", "查找账户",
				"username", req.Username,
				"err", err,
			)
			return nil, err
		}
	}

	// 2. 检查账户状态
	if !account.IsActive() {
		return nil, ErrAccountDisabled
	}

	// 3. 获取或创建 sys_account
	sysAccount, err := s.opts.authRepo.GetSysAccountByAccountID(ctx, account.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 如果 sys_account 不存在，说明用户还没有设置密码
			_ = level.Warn(logger).Log(
				"action", "获取系统账户",
				"accountId", account.ID,
				"err", "未设置密码",
			)
			return nil, ErrInvalidCredentials
		}
		_ = level.Error(logger).Log(
			"action", "获取系统账户",
			"accountId", account.ID,
			"err", err,
		)
		return nil, err
	}

	// 4. 检查是否锁定
	if sysAccount.IsLocked() {
		return nil, ErrAccountLocked
	}

	// 5. 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(sysAccount.PasswordHash), []byte(req.Password)); err != nil {
		// 增加失败次数
		sysAccount.IncrementFailedAttempts()
		if sysAccount.FailedLoginAttempts >= MaxFailedAttempts {
			sysAccount.Lock(LockDuration)
		}
		_ = s.opts.authRepo.UpdateSysAccount(ctx, sysAccount)
		return nil, ErrInvalidCredentials
	}

	// 6. 登录成功，重置失败次数
	sysAccount.ResetFailedAttempts()
	now := time.Now()
	sysAccount.LastLoginAt = &now
	_ = s.opts.authRepo.UpdateSysAccount(ctx, sysAccount)

	// 7. 生成登录响应
	return s.generateLoginResponse(ctx, account, asdjwt.TokenSourcePassword)
}

// LoginByPhone 手机验证码登录
func (s *service) LoginByPhone(ctx context.Context, req LoginByPhoneRequest) (*LoginResponse, error) {
	logger := log.With(s.opts.logger, s.opts.traceIdKey, ctx.Value(s.opts.traceIdKey))

	// 1. 验证验证码
	smsCode, err := s.opts.authRepo.GetValidSMSCode(ctx, req.Phone, types.SmsCodePurposeLogin)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			_ = level.Warn(logger).Log(
				"action", "验证短信验证码",
				"phone", req.Phone,
				"err", "验证码不存在或已过期",
			)
			return nil, ErrSMSCodeExpired
		}
		_ = level.Error(logger).Log(
			"action", "验证短信验证码",
			"phone", req.Phone,
			"err", err,
		)
		return nil, err
	}

	if smsCode.Code != req.Code {
		_ = level.Warn(logger).Log(
			"action", "验证短信验证码",
			"phone", req.Phone,
			"err", "验证码错误",
		)
		return nil, ErrSMSCodeInvalid
	}

	// 2. 标记验证码已使用
	_ = s.opts.authRepo.MarkSMSCodeVerified(ctx, smsCode.ID)

	// 3. 通过手机号查找账户
	account, err := s.opts.authRepo.GetAccountByPhone(ctx, req.Phone)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			_ = level.Warn(logger).Log(
				"action", "查找账户",
				"phone", req.Phone,
				"err", "账户不存在",
			)
			return nil, ErrAccountNotFound
		}
		_ = level.Error(logger).Log(
			"action", "查找账户",
			"phone", req.Phone,
			"err", err,
		)
		return nil, err
	}

	// 4. 检查账户状态
	if !account.IsActive() {
		return nil, ErrAccountDisabled
	}

	// 5. 更新最后登录时间
	sysAccount, _ := s.opts.authRepo.GetSysAccountByAccountID(ctx, account.ID)
	if sysAccount != nil {
		now := time.Now()
		sysAccount.LastLoginAt = &now
		_ = s.opts.authRepo.UpdateSysAccount(ctx, sysAccount)
	}

	// 6. 生成登录响应
	return s.generateLoginResponse(ctx, account, asdjwt.TokenSourcePhone)
}

// LoginByLDAP LDAP/域账号登录
// LDAP 登录流程：用户凭证由 LDAP 服务器验证，本地不存储密码
func (s *service) LoginByLDAP(ctx context.Context, req LoginByLDAPRequest) (*LoginResponse, error) {
	if s.opts.ldapConfig == nil {
		return nil, errors.New("LDAP 未配置")
	}

	// 1. LDAP 服务器验证用户凭证（域账号验证）
	// 这是唯一的认证步骤，由 LDAP 服务器完成
	ldapDN, ldapUser, err := s.authenticateLDAP(req.Username, req.Password)
	if err != nil {
		_ = level.Warn(s.opts.logger).Log("msg", "LDAP auth failed", "username", req.Username, "err", err)
		return nil, ErrLDAPAuthFailed
	}

	_ = level.Info(s.opts.logger).Log("msg", "LDAP auth success", "username", req.Username, "dn", ldapDN, "employeeID", ldapUser.EmployeeID)

	// 2. 在本地系统中查找对应的账户
	var account *types.Account

	// 2.1 尝试通过 sAMAccountName 查找
	account, err = s.opts.authRepo.GetAccountByAccountNo(ctx, req.Username)
	if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		// 2.2 尝试通过 LDAP 返回的 employeeID 查找
		if ldapUser.EmployeeID != "" {
			account, err = s.opts.authRepo.GetAccountByAccountNo(ctx, ldapUser.EmployeeID)
		}
	}
	if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		// 2.3 尝试通过邮箱查找
		if ldapUser.Mail != "" {
			account, err = s.opts.authRepo.GetAccountByEmail(ctx, ldapUser.Mail)
		} else {
			account, err = s.opts.authRepo.GetAccountByEmail(ctx, req.Username+"@creditease.cn")
		}
	}
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAccountNotFound
		}
		return nil, err
	}

	// 3. 检查账户状态
	if !account.IsActive() {
		return nil, ErrAccountDisabled
	}

	// 4. 记录 LDAP DN 和登录时间（可选，用于审计）
	s.recordLDAPLogin(ctx, account.ID, ldapDN)

	// 5. 生成登录响应
	return s.generateLoginResponse(ctx, account, asdjwt.TokenSourceLDAP)
}

// recordLDAPLogin 记录 LDAP 登录信息
func (s *service) recordLDAPLogin(ctx context.Context, accountID uint, ldapDN string) {
	sysAccount, err := s.opts.authRepo.GetSysAccountByAccountID(ctx, accountID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 首次 LDAP 登录，创建 sys_account 记录（不设置密码）
			sysAccount = &types.SysAccount{
				AccountID: accountID,
				LdapDN:    ldapDN,
				Status:    types.SysAccountStatusActive,
			}
			_ = s.opts.authRepo.CreateSysAccount(ctx, sysAccount)
		}
		return
	}

	// 更新 LDAP DN 和登录时间
	now := time.Now()
	sysAccount.LdapDN = ldapDN
	sysAccount.LastLoginAt = &now
	_ = s.opts.authRepo.UpdateSysAccount(ctx, sysAccount)
}

// SendSMSCode 发送短信验证码
func (s *service) SendSMSCode(ctx context.Context, req SendSMSCodeRequest) (*SendSMSCodeResponse, error) {
	logger := log.With(s.opts.logger, s.opts.traceIdKey, ctx.Value(s.opts.traceIdKey))

	purpose := req.Purpose
	if purpose == "" {
		purpose = types.SmsCodePurposeLogin
	}

	// 1. 检查发送频率
	recentCode, _ := s.opts.authRepo.GetRecentSMSCode(ctx, req.Phone, purpose, SMSSendInterval)
	if recentCode != nil {
		_ = level.Warn(logger).Log(
			"action", "发送短信验证码",
			"phone", req.Phone,
			"err", "发送过于频繁",
		)
		return nil, ErrSMSSendTooFrequent
	}

	// 2. 生成验证码
	code := s.generateSMSCode()

	// 3. 保存验证码
	smsCode := &types.SysSmsCode{
		Phone:     req.Phone,
		Code:      code,
		Purpose:   purpose,
		ExpiresAt: time.Now().Add(SMSCodeExpiry),
	}
	if err := s.opts.authRepo.SaveSMSCode(ctx, smsCode); err != nil {
		_ = level.Error(logger).Log(
			"action", "保存验证码",
			"phone", req.Phone,
			"err", err,
		)
		return nil, err
	}

	// 4. 发送短信（这里需要对接实际的短信服务）
	if err := s.sendSMS(ctx, req.Phone, code); err != nil {
		_ = level.Error(s.opts.logger).Log("msg", "发送短信失败", "phone", req.Phone, "err", err)
		// 继续返回成功，避免泄露信息
	}

	return &SendSMSCodeResponse{
		Success:   true,
		Message:   "验证码已发送",
		ExpiresIn: int(SMSCodeExpiry.Seconds()),
	}, nil
}

// Logout 退出登录
func (s *service) Logout(ctx context.Context, token string, accountID uint) error {
	logger := log.With(s.opts.logger, s.opts.traceIdKey, ctx.Value(s.opts.traceIdKey))

	if s.opts.rdb == nil {
		return nil
	}

	// 将 token 加入黑名单
	blacklistKey := fmt.Sprintf("auth:blacklist:%s", token)
	if err := s.opts.rdb.Set(ctx, blacklistKey, "1", TokenExpiry).Err(); err != nil {
		_ = level.Error(logger).Log(
			"action", "加入token黑名单",
			"accountId", accountID,
			"err", err,
		)
		return err
	}

	// 清除会话租户ID
	if accountID > 0 {
		sessionKey := fmt.Sprintf("%s%d", SessionTenantKeyPrefix, accountID)
		_ = s.opts.rdb.Del(ctx, sessionKey)
	}

	return nil
}

// RefreshToken 刷新 Token
func (s *service) RefreshToken(ctx context.Context, claims *asdjwt.EasyOClaims) (*LoginResponse, error) {
	logger := log.With(s.opts.logger, s.opts.traceIdKey, ctx.Value(s.opts.traceIdKey))

	// 获取账户信息
	account, err := s.opts.authRepo.GetAccountByID(ctx, claims.AccountID)
	if err != nil {
		_ = level.Warn(logger).Log(
			"action", "刷新Token获取账户",
			"accountId", claims.AccountID,
			"err", err,
		)
		return nil, ErrAccountNotFound
	}

	if !account.IsActive() {
		return nil, ErrAccountDisabled
	}

	return s.generateLoginResponse(ctx, account, claims.Source)
}

// GetCurrentUser 获取当前用户信息
func (s *service) GetCurrentUser(ctx context.Context, claims *asdjwt.EasyOClaims) (*UserInfo, error) {
	logger := log.With(s.opts.logger, s.opts.traceIdKey, ctx.Value(s.opts.traceIdKey))

	account, err := s.opts.authRepo.GetAccountByID(ctx, claims.AccountID)
	if err != nil {
		_ = level.Warn(logger).Log(
			"action", "获取当前用户",
			"accountId", claims.AccountID,
			"err", err,
		)
		return nil, ErrAccountNotFound
	}

	roles, _ := s.opts.authRepo.GetAccountRoles(ctx, account.ID)
	rolesCodes := make([]string, 0, len(roles))
	isSuperAdmin := false
	for _, r := range roles {
		rolesCodes = append(rolesCodes, r.Code)
		if r.IsSuperAdmin() {
			isSuperAdmin = true
		}
	}

	return &UserInfo{
		ID:           account.ID,
		AccountNo:    account.AccountNo,
		Name:         account.Name,
		Email:        account.Email,
		Phone:        account.Phone,
		Avatar:       account.Avatar,
		TenantID:     account.TenantID,
		Roles:        rolesCodes,
		IsSuperAdmin: isSuperAdmin,
		EntryMode:    string(claims.EntryMode),
	}, nil
}

// SelectEntryMode 超管选择入口模式
func (s *service) SelectEntryMode(ctx context.Context, claims *asdjwt.EasyOClaims, req SelectEntryModeRequest) (*LoginResponse, error) {
	logger := log.With(s.opts.logger, s.opts.traceIdKey, ctx.Value(s.opts.traceIdKey))

	if !claims.IsSuperAdmin {
		_ = level.Warn(logger).Log(
			"action", "选择入口模式",
			"accountId", claims.AccountID,
			"err", "非超级管理员",
		)
		return nil, ErrNotSuperAdmin
	}

	mode := asdjwt.EntryMode(req.Mode)
	if mode != asdjwt.EntryModeSystem && mode != asdjwt.EntryModeWorkspace {
		_ = level.Warn(logger).Log(
			"action", "选择入口模式",
			"mode", req.Mode,
			"err", "无效的入口模式",
		)
		return nil, ErrInvalidEntryMode
	}

	account, err := s.opts.authRepo.GetAccountByID(ctx, claims.AccountID)
	if err != nil {
		_ = level.Warn(logger).Log(
			"action", "选择入口模式获取账户",
			"accountId", claims.AccountID,
			"err", err,
		)
		return nil, ErrAccountNotFound
	}

	// 如果选择了 workspace 模式，需要验证并存储租户ID
	if mode == asdjwt.EntryModeWorkspace {
		// 通过 publicTenantId 获取租户
		if req.PublicTenantID != "" {
			tenant, err := s.opts.authRepo.GetTenantByPublicID(ctx, req.PublicTenantID)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return nil, ErrTenantNotFound
				}
				return nil, err
			}
			req.TenantID = &tenant.ID
		}

		// 存储租户ID到 Redis
		if req.TenantID != nil && s.opts.rdb != nil {
			key := fmt.Sprintf("%s%d", SessionTenantKeyPrefix, claims.AccountID)
			if err := s.opts.rdb.Set(ctx, key, *req.TenantID, TokenExpiry).Err(); err != nil {
				_ = level.Warn(s.opts.logger).Log("msg", "存储会话租户ID失败", "accountId", claims.AccountID, "tenantId", *req.TenantID, "err", err)
			}
		}
	}

	// 生成带有 EntryMode 的新 Token
	return s.generateLoginResponseWithEntryMode(ctx, account, claims.Source, mode)
}

// SelectTenant 普通用户选择租户
func (s *service) SelectTenant(ctx context.Context, claims *asdjwt.EasyOClaims, req SelectTenantRequest) (*LoginResponse, error) {
	logger := log.With(s.opts.logger, s.opts.traceIdKey, ctx.Value(s.opts.traceIdKey))

	// 获取租户信息
	tenant, err := s.opts.authRepo.GetTenantByPublicID(ctx, req.PublicTenantID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			_ = level.Warn(logger).Log(
				"action", "选择租户",
				"publicTenantId", req.PublicTenantID,
				"err", "租户不存在",
			)
			return nil, ErrTenantNotFound
		}
		_ = level.Error(logger).Log(
			"action", "选择租户",
			"publicTenantId", req.PublicTenantID,
			"err", err,
		)
		return nil, err
	}

	// 验证用户是否属于该租户
	isInTenant, err := s.opts.authRepo.IsAccountInTenant(ctx, claims.AccountID, tenant.ID)
	if err != nil {
		_ = level.Error(logger).Log(
			"action", "验证租户归属",
			"accountId", claims.AccountID,
			"tenantId", tenant.ID,
			"err", err,
		)
		return nil, err
	}
	if !isInTenant {
		_ = level.Warn(logger).Log(
			"action", "选择租户",
			"accountId", claims.AccountID,
			"tenantId", tenant.ID,
			"err", "用户不属于该租户",
		)
		return nil, ErrNotInTenant
	}

	// 存储租户ID到 Redis
	if s.opts.rdb != nil {
		key := fmt.Sprintf("%s%d", SessionTenantKeyPrefix, claims.AccountID)
		if err := s.opts.rdb.Set(ctx, key, tenant.ID, TokenExpiry).Err(); err != nil {
			_ = level.Warn(s.opts.logger).Log("msg", "存储会话租户ID失败", "accountId", claims.AccountID, "tenantId", tenant.ID, "err", err)
		}
	}

	// 获取账户信息
	account, err := s.opts.authRepo.GetAccountByID(ctx, claims.AccountID)
	if err != nil {
		return nil, ErrAccountNotFound
	}

	// 生成新 Token
	return s.generateLoginResponseWithEntryMode(ctx, account, claims.Source, asdjwt.EntryModeWorkspace)
}

// ========== 私有方法 ==========

func (s *service) generateLoginResponse(ctx context.Context, account *types.Account, source asdjwt.TokenSource) (*LoginResponse, error) {
	// 获取角色
	roles, _ := s.opts.authRepo.GetAccountRoles(ctx, account.ID)
	rolesCodes := make([]string, 0, len(roles))
	isSuperAdmin := false
	for _, r := range roles {
		rolesCodes = append(rolesCodes, r.Code)
		if r.IsSuperAdmin() {
			isSuperAdmin = true
		}
	}

	// 如果是超管，需要选择入口
	if isSuperAdmin {
		// 获取所有租户列表供超管选择 workspace 时使用
		allTenants, _ := s.opts.authRepo.GetAccountTenants(ctx, account.ID)
		availableTenants := make([]TenantBrief, 0, len(allTenants))
		for _, t := range allTenants {
			availableTenants = append(availableTenants, TenantBrief{
				PublicTenantID: t.PublicTenantID,
				Name:           t.Name,
				Icon:           t.Icon,
			})
		}

		// 生成临时 Token（不含 EntryMode）
		token, expiresAt, err := s.generateToken(account, source, rolesCodes, isSuperAdmin, "")
		if err != nil {
			return nil, err
		}

		return &LoginResponse{
			Token:            token,
			ExpiresAt:        expiresAt,
			NeedSelectEntry:  true,
			AvailableModes:   []string{string(asdjwt.EntryModeSystem), string(asdjwt.EntryModeWorkspace)},
			AvailableTenants: availableTenants,
			User: &UserInfo{
				ID:           account.ID,
				AccountNo:    account.AccountNo,
				Name:         account.Name,
				Email:        account.Email,
				Phone:        account.Phone,
				Avatar:       account.Avatar,
				TenantID:     account.TenantID,
				Roles:        rolesCodes,
				IsSuperAdmin: isSuperAdmin,
			},
		}, nil
	}

	// 普通用户：检查是否有多个租户
	tenants, _ := s.opts.authRepo.GetAccountTenants(ctx, account.ID)

	// 如果有多个租户，需要用户选择
	if len(tenants) > 1 {
		availableTenants := make([]TenantBrief, 0, len(tenants))
		for _, t := range tenants {
			availableTenants = append(availableTenants, TenantBrief{
				PublicTenantID: t.PublicTenantID,
				Name:           t.Name,
				Icon:           t.Icon,
			})
		}

		// 生成临时 Token
		token, expiresAt, err := s.generateToken(account, source, rolesCodes, false, asdjwt.EntryModeWorkspace)
		if err != nil {
			return nil, err
		}

		return &LoginResponse{
			Token:            token,
			ExpiresAt:        expiresAt,
			NeedSelectTenant: true,
			AvailableTenants: availableTenants,
			User: &UserInfo{
				ID:           account.ID,
				AccountNo:    account.AccountNo,
				Name:         account.Name,
				Email:        account.Email,
				Phone:        account.Phone,
				Avatar:       account.Avatar,
				TenantID:     account.TenantID,
				Roles:        rolesCodes,
				IsSuperAdmin: false,
				EntryMode:    string(asdjwt.EntryModeWorkspace),
			},
		}, nil
	}

	// 如果只有一个租户，自动选择并存入 Redis
	if len(tenants) == 1 && s.opts.rdb != nil {
		key := fmt.Sprintf("%s%d", SessionTenantKeyPrefix, account.ID)
		if err := s.opts.rdb.Set(ctx, key, tenants[0].ID, TokenExpiry).Err(); err != nil {
			_ = level.Warn(s.opts.logger).Log("msg", "存储会话租户ID失败", "accountId", account.ID, "tenantId", tenants[0].ID, "err", err)
		}
	}

	// 普通用户直接返回 Token
	token, expiresAt, err := s.generateToken(account, source, rolesCodes, false, asdjwt.EntryModeWorkspace)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User: &UserInfo{
			ID:           account.ID,
			AccountNo:    account.AccountNo,
			Name:         account.Name,
			Email:        account.Email,
			Phone:        account.Phone,
			Avatar:       account.Avatar,
			TenantID:     account.TenantID,
			Roles:        rolesCodes,
			IsSuperAdmin: false,
			EntryMode:    string(asdjwt.EntryModeWorkspace),
		},
	}, nil
}

func (s *service) generateLoginResponseWithEntryMode(ctx context.Context, account *types.Account, source asdjwt.TokenSource, entryMode asdjwt.EntryMode) (*LoginResponse, error) {
	roles, _ := s.opts.authRepo.GetAccountRoles(ctx, account.ID)
	rolesCodes := make([]string, 0, len(roles))
	isSuperAdmin := false
	for _, r := range roles {
		rolesCodes = append(rolesCodes, r.Code)
		if r.IsSuperAdmin() {
			isSuperAdmin = true
		}
	}

	token, expiresAt, err := s.generateToken(account, source, rolesCodes, isSuperAdmin, entryMode)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User: &UserInfo{
			ID:           account.ID,
			AccountNo:    account.AccountNo,
			Name:         account.Name,
			Email:        account.Email,
			Phone:        account.Phone,
			Avatar:       account.Avatar,
			TenantID:     account.TenantID,
			Roles:        rolesCodes,
			IsSuperAdmin: isSuperAdmin,
			EntryMode:    string(entryMode),
		},
	}, nil
}

func (s *service) generateToken(account *types.Account, source asdjwt.TokenSource, roles []string, isSuperAdmin bool, entryMode asdjwt.EntryMode) (string, time.Time, error) {
	expiresAt := time.Now().Add(TokenExpiry)

	claims := asdjwt.EasyOClaims{
		Source:       source,
		AccountID:    account.ID,
		TenantID:     account.TenantID,
		Roles:        roles,
		IsSuperAdmin: isSuperAdmin,
		EntryMode:    entryMode,
		Email:        account.Email,
		Phone:        account.Phone,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "easyo",
			Subject:   fmt.Sprintf("%d", account.ID),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(asdjwt.GetJwtKey()))
	if err != nil {
		return "", time.Time{}, err
	}

	return tokenString, expiresAt, nil
}

func (s *service) generateSMSCode() string {
	const digits = "0123456789"
	code := make([]byte, 6)
	for i := range code {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		code[i] = digits[n.Int64()]
	}
	return string(code)
}

func (s *service) authenticateLDAP(username, password string) (string, *LDAPUser, error) {
	client := NewLDAPClient(s.opts.ldapConfig)
	user, err := client.Authenticate(username, password)
	if err != nil {
		return "", nil, err
	}
	return user.DN, user, nil
}

func (s *service) sendSMS(ctx context.Context, phone, code string) error {
	// TODO: 实现短信发送
	// 这里需要根据实际的短信服务来实现
	_ = level.Info(s.opts.logger).Log("msg", "发送短信验证码", "phone", phone, "code", code)
	return nil
}
