package auth

import (
	"crypto/tls"
	"fmt"
	"net/url"
	"strings"

	"github.com/go-ldap/ldap/v3"
)

// LDAPUser LDAP 用户信息
type LDAPUser struct {
	DN             string
	Name           string
	Mail           string
	DisplayName    string
	SAMAccountName string
	EmployeeID     string
	Phone          string
}

// LDAPClient LDAP 客户端
type LDAPClient struct {
	config *LDAPConfig
}

// NewLDAPClient 创建 LDAP 客户端
func NewLDAPClient(config *LDAPConfig) *LDAPClient {
	return &LDAPClient{config: config}
}

// connect 建立 LDAP 连接
func (c *LDAPClient) connect() (*ldap.Conn, error) {
	var conn *ldap.Conn
	var err error

	host := c.config.Host
	port := c.config.Port
	if port == 0 {
		if c.config.UseSSL {
			port = 636
		} else {
			port = 389
		}
	}

	address := fmt.Sprintf("%s:%d", host, port)

	if c.config.UseSSL {
		conn, err = ldap.DialTLS("tcp", address, &tls.Config{
			InsecureSkipVerify: true,
		})
	} else {
		conn, err = ldap.Dial("tcp", address)
	}

	if err != nil {
		return nil, fmt.Errorf("连接LDAP服务器失败: %w", err)
	}

	return conn, nil
}

// Authenticate 认证用户
// 返回用户 DN 和用户信息
func (c *LDAPClient) Authenticate(username, password string) (*LDAPUser, error) {
	conn, err := c.connect()
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	// 1. 先用管理员账号绑定
	bindDN := c.buildBindDN()
	bindPassword := c.decodePassword(c.config.BindPassword)

	if err := conn.Bind(bindDN, bindPassword); err != nil {
		return nil, fmt.Errorf("管理员绑定失败: %w", err)
	}

	// 2. 搜索用户
	userFilter := c.buildUserFilter(username)
	searchRequest := ldap.NewSearchRequest(
		c.config.BaseDN,
		ldap.ScopeWholeSubtree,
		ldap.NeverDerefAliases,
		0, 0, false,
		userFilter,
		c.config.Attributes,
		nil,
	)

	sr, err := conn.Search(searchRequest)
	if err != nil {
		return nil, fmt.Errorf("搜索用户失败: %w", err)
	}

	if len(sr.Entries) == 0 {
		return nil, fmt.Errorf("用户不存在")
	}

	if len(sr.Entries) > 1 {
		return nil, fmt.Errorf("找到多个用户")
	}

	userEntry := sr.Entries[0]
	userDN := userEntry.DN

	// 3. 用户自己的凭证绑定（验证密码）
	if err := conn.Bind(userDN, password); err != nil {
		return nil, fmt.Errorf("用户认证失败: %w", err)
	}

	// 4. 提取用户信息
	user := &LDAPUser{
		DN:             userDN,
		Name:           userEntry.GetAttributeValue("name"),
		Mail:           userEntry.GetAttributeValue("mail"),
		DisplayName:    userEntry.GetAttributeValue("displayName"),
		SAMAccountName: userEntry.GetAttributeValue("sAMAccountName"),
		EmployeeID:     userEntry.GetAttributeValue("employeeID"),
		Phone:          userEntry.GetAttributeValue("telephoneNumber"),
	}

	return user, nil
}

// buildBindDN 构建管理员绑定 DN
func (c *LDAPClient) buildBindDN() string {
	if c.config.BindDN != "" {
		return c.config.BindDN
	}
	// 如果只提供了用户名，构建完整 DN
	// 对于 Active Directory，通常使用 userPrincipalName 或 sAMAccountName
	return c.config.BindUser
}

// buildUserFilter 构建用户搜索过滤器
func (c *LDAPClient) buildUserFilter(username string) string {
	if c.config.UserFilter != "" {
		return fmt.Sprintf(c.config.UserFilter, ldap.EscapeFilter(username))
	}
	// 默认 Active Directory 过滤器
	// 支持 sAMAccountName, userPrincipalName, mail
	escapedUsername := ldap.EscapeFilter(username)
	return fmt.Sprintf("(&(objectClass=user)(|(sAMAccountName=%s)(userPrincipalName=%s)(mail=%s)))",
		escapedUsername, escapedUsername, escapedUsername)
}

// decodePassword 解码 URL 编码的密码
func (c *LDAPClient) decodePassword(encodedPassword string) string {
	decoded, err := url.QueryUnescape(encodedPassword)
	if err != nil {
		return encodedPassword
	}
	return decoded
}

// ParseAttributes 解析属性字符串
func ParseAttributes(attrs string) []string {
	if attrs == "" {
		return []string{"name", "mail", "userPrincipalName", "displayName", "sAMAccountName", "employeeID", "telephoneNumber"}
	}
	parts := strings.Split(attrs, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}
