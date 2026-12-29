package auth

import (
	"time"
)

// ========== 登录请求 ==========

// LoginByPasswordRequest 账号密码登录请求
type LoginByPasswordRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
	TenantID *uint  `json:"tenantId,omitempty"`
}

// LoginByPhoneRequest 手机验证码登录请求
type LoginByPhoneRequest struct {
	Phone    string `json:"phone" validate:"required"`
	Code     string `json:"code" validate:"required"`
	TenantID *uint  `json:"tenantId,omitempty"`
}

// LoginByLDAPRequest LDAP 登录请求
type LoginByLDAPRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
	TenantID *uint  `json:"tenantId,omitempty"`
}

// SendSMSCodeRequest 发送短信验证码请求
type SendSMSCodeRequest struct {
	Phone   string `json:"phone" validate:"required"`
	Purpose string `json:"purpose,omitempty"` // login(默认)/register/reset_password
}

// SelectEntryModeRequest 超管选择入口请求
type SelectEntryModeRequest struct {
	Mode           string `json:"mode" validate:"required,oneof=system workspace"`
	TenantID       *uint  `json:"-"`                        // 内部使用
	PublicTenantID string `json:"publicTenantId,omitempty"` // 选择 workspace 模式时的租户 PublicTenantID
}

// SelectTenantRequest 普通用户选择租户请求
type SelectTenantRequest struct {
	PublicTenantID string `json:"publicTenantId" validate:"required"`
}

// RefreshTokenRequest 刷新Token请求
type RefreshTokenRequest struct {
	RefreshToken string `json:"refreshToken,omitempty"`
}

// ========== 登录响应 ==========

// TenantBrief 租户简要信息（用于选择）
type TenantBrief struct {
	PublicTenantID string `json:"publicTenantId"`
	Name           string `json:"name"`
	Icon           string `json:"icon,omitempty"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token            string        `json:"token"`
	RefreshToken     string        `json:"refreshToken,omitempty"`
	ExpiresAt        time.Time     `json:"expiresAt"`
	User             *UserInfo     `json:"user"`
	NeedSelectEntry  bool          `json:"needSelectEntry,omitempty"`
	AvailableModes   []string      `json:"availableModes,omitempty"`
	NeedSelectTenant bool          `json:"needSelectTenant,omitempty"`
	AvailableTenants []TenantBrief `json:"availableTenants,omitempty"`
}

// UserInfo 用户信息
type UserInfo struct {
	ID           uint     `json:"-"`
	AccountNo    string   `json:"accountNo"`
	Name         string   `json:"name"`
	Email        string   `json:"email,omitempty"`
	Phone        string   `json:"phone,omitempty"`
	Avatar       string   `json:"avatar,omitempty"`
	TenantID     *uint    `json:"-"`
	TenantName   string   `json:"tenantName,omitempty"`
	Roles        []string `json:"roles"`
	IsSuperAdmin bool     `json:"isSuperAdmin"`
	EntryMode    string   `json:"entryMode,omitempty"`
}

// SendSMSCodeResponse 发送验证码响应
type SendSMSCodeResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message,omitempty"`
	ExpiresIn int    `json:"expiresIn,omitempty"` // 验证码有效期（秒）
}

// ========== LDAP 配置 ==========

// LDAPConfig LDAP 配置
type LDAPConfig struct {
	Host         string   `json:"host"`
	Port         int      `json:"port"`
	BaseDN       string   `json:"baseDn"`
	BindDN       string   `json:"bindDn"`   // 完整的绑定 DN
	BindUser     string   `json:"bindUser"` // 绑定用户名（当 BindDN 为空时使用）
	BindPassword string   `json:"-"`
	UserFilter   string   `json:"userFilter"` // e.g., "(uid=%s)"
	Attributes   []string `json:"attributes"`
	UseSSL       bool     `json:"useSsl"`
}

// ========== SMS 配置 ==========

// SMSConfig 短信配置
type SMSConfig struct {
	Provider   string `json:"provider"` // aliyun/tencent/custom
	AppID      string `json:"appId"`
	AppSecret  string `json:"-"`
	SignName   string `json:"signName"`
	TemplateID string `json:"templateId"`
	BaseURL    string `json:"baseUrl,omitempty"` // 自定义服务的 URL
}
