package types

import (
	"time"

	"gorm.io/gorm"
)

// SysAccount 系统管理账户表（用于后台管理系统登录）
type SysAccount struct {
	gorm.Model
	// AccountID 关联的用户账户ID
	AccountID uint `gorm:"column:account_id;not null;uniqueIndex;COMMENT:'关联的Account ID，关联accounts表'"`
	// Username 用户名
	Username string `gorm:"column:username;size:64;uniqueIndex;not null;COMMENT:'登录用户名'"`
	// PasswordHash 密码哈希
	PasswordHash string `gorm:"column:password_hash;size:128;COMMENT:'密码哈希值'"`
	// Status 状态
	Status string `gorm:"column:status;size:32;default:'active';COMMENT:'状态:active-正常,disabled-禁用,locked-锁定'"`
	// LdapDN LDAP DN
	LdapDN string `gorm:"column:ldap_dn;size:256;COMMENT:'LDAP Distinguished Name'"`
	// FailedLoginAttempts 登录失败次数
	FailedLoginAttempts int `gorm:"column:failed_login_attempts;default:0;COMMENT:'连续登录失败次数'"`
	// LockedAt 锁定时间
	LockedAt *time.Time `gorm:"column:locked_at;COMMENT:'账户锁定时间'"`
	// LockedUntil 解锁时间
	LockedUntil *time.Time `gorm:"column:locked_until;COMMENT:'账户解锁时间'"`
	// LastLoginAt 最后登录时间
	LastLoginAt *time.Time `gorm:"column:last_login_at;COMMENT:'最后登录时间'"`

	// 关联
	Account *Account `gorm:"foreignKey:AccountID"`
}

// TableName 表名
func (SysAccount) TableName() string {
	return "sys_accounts"
}

// TableComment 表注释
func (SysAccount) TableComment() string {
	return "系统管理账户表，用于后台管理系统登录"
}

// IsActive 判断系统账户是否活跃
func (s *SysAccount) IsActive() bool {
	return s.Status == SysAccountStatusActive
}

// IsLocked 判断账户是否被锁定
func (s *SysAccount) IsLocked() bool {
	return s.Status == SysAccountStatusLocked
}

// Lock 锁定账户
func (s *SysAccount) Lock(duration time.Duration) {
	now := time.Now()
	until := now.Add(duration)
	s.Status = SysAccountStatusLocked
	s.LockedAt = &now
	s.LockedUntil = &until
}

// Unlock 解锁账户
func (s *SysAccount) Unlock() {
	s.Status = SysAccountStatusActive
	s.LockedAt = nil
	s.LockedUntil = nil
	s.FailedLoginAttempts = 0
}

// IncrementFailedAttempts 增加登录失败次数
func (s *SysAccount) IncrementFailedAttempts() {
	s.FailedLoginAttempts++
}

// ResetFailedAttempts 重置登录失败次数
func (s *SysAccount) ResetFailedAttempts() {
	s.FailedLoginAttempts = 0
}

// 系统账户状态常量
const (
	SysAccountStatusActive   = "active"
	SysAccountStatusDisabled = "disabled"
	SysAccountStatusLocked   = "locked"
)

// 登录失败锁定阈值
const MaxFailedLoginAttempts = 5
