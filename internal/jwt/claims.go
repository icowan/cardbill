package jwt

import (
	"github.com/golang-jwt/jwt/v4"
)

type TokenSource string

func (c TokenSource) String() string {
	return string(c)
}

const (
	TokenSourceQw       TokenSource = "qw"    // 企业微信验证登录，生成token
	TokenSourceNd       TokenSource = "nd"    // 宁盾验证登录，生成token
	TokenSourcePassword TokenSource = "pwd"   // 账号密码登录
	TokenSourcePhone    TokenSource = "phone" // 手机验证码登录
	TokenSourceLDAP     TokenSource = "ldap"  // LDAP登录
)

// ArithmeticCustomClaims 自定义声明
type ArithmeticCustomClaims struct {
	Source   TokenSource `json:"source"`
	QwUserid string      `json:"qwUserid"`
	Email    string      `json:"email"`
	UserId   uint        `json:"userId"`
	IsAdmin  bool        `json:"isAdmin"`
	//jwt.StandardClaims
	jwt.RegisteredClaims
}

type ArithmeticTerminalClaims struct {
	UserId      uint   `json:"userId"`
	Cluster     string `json:"cluster"`
	Namespace   string `json:"namespace"`
	ServiceName string `json:"serviceName"`
	PodName     string `json:"podName"`
	Container   string `json:"container"`
	//jwt.StandardClaims
	jwt.RegisteredClaims
}

func (s ArithmeticTerminalClaims) Valid() error {
	return nil
}

// ArithmeticGptClaims token
type ArithmeticGptClaims struct {
	Email string `json:"email"`
	//jwt.StandardClaims
	jwt.RegisteredClaims
}

// EntryMode 入口模式
type EntryMode string

const (
	EntryModeSystem    EntryMode = "system"    // 系统管理入口
	EntryModeWorkspace EntryMode = "workspace" // 普通工作空间
)

// EasyOClaims EasyO管理平台专用 JWT Claims
type EasyOClaims struct {
	Source       TokenSource `json:"source"`              // 登录来源
	AccountID    uint        `json:"accountId"`           // 账户ID (accounts.id)
	TenantID     *uint       `json:"tenantId,omitempty"`  // 租户ID
	Roles        []string    `json:"roles"`               // 角色代码列表
	IsSuperAdmin bool        `json:"isSuperAdmin"`        // 是否超管
	EntryMode    EntryMode   `json:"entryMode,omitempty"` // 入口模式（超管专用）
	Email        string      `json:"email,omitempty"`     // 邮箱
	Phone        string      `json:"phone,omitempty"`     // 手机号

	jwt.RegisteredClaims
}

// HasRole 检查是否拥有指定角色
func (c *EasyOClaims) HasRole(role string) bool {
	for _, r := range c.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// CanAccessSystemAdmin 是否可以访问系统管理
func (c *EasyOClaims) CanAccessSystemAdmin() bool {
	return c.IsSuperAdmin && c.EntryMode == EntryModeSystem
}

//func Sign(email string, uid string, sessionTimeout int64) (string, error) {
//
//	expAt := time.Now().Add(time.Duration(sessionTimeout)).Unix()
//
//	fmt.Println("expAt", expAt)
//
//	// 创建声明
//	claims := ArithmeticCustomClaims{
//		UserId: uid,
//		Name:   email,
//		StandardClaims: jwt.StandardClaims{
//			ExpiresAt: expAt,
//			Issuer:    "sys",
//		},
//	}
//
//	//创建token，指定加密算法为HS256
//	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
//
//	//生成token
//	return token.SignedString([]byte(GetJwtKey()))
//}
