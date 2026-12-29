package types

import (
	"time"

	"gorm.io/gorm"
)

// Account 用户账户表
type Account struct {
	gorm.Model
	// UUID 唯一标识符
	UUID string `gorm:"column:uuid;size:36;uniqueIndex;not null;COMMENT:'唯一标识符'"`
	// AccountNo 账户编号
	AccountNo string `gorm:"column:account_no;size:128;uniqueIndex;COMMENT:'账户编号'"`
	// Name 用户姓名
	Name string `gorm:"column:name;size:64;COMMENT:'用户姓名'"`
	// Email 邮箱
	Email string `gorm:"column:email;size:128;index;COMMENT:'邮箱地址'"`
	// AreaCode 手机区号
	AreaCode string `gorm:"column:area_code;size:8;default:'+86';COMMENT:'手机区号，如+86,+1,+44'"`
	// Phone 手机号
	Phone string `gorm:"column:phone;size:32;index;COMMENT:'手机号'"`
	// Avatar 头像URL
	Avatar string `gorm:"column:avatar;size:512;COMMENT:'头像URL'"`
	// Status 状态
	Status string `gorm:"column:status;size:32;default:'active';COMMENT:'状态:active-启用,disabled-禁用'"`
	// TenantID 默认租户ID
	TenantID *uint `gorm:"column:tenant_id;index;COMMENT:'默认租户ID，关联tenants表'"`

	// Wechat 关联微信 OAuth 绑定信息
	Wechat *WechatOAuthBinding `gorm:"foreignKey:AccountID"`
}

// TableName 表名
func (Account) TableName() string {
	return "accounts"
}

// TableComment 表注释
func (Account) TableComment() string {
	return "用户账户表"
}

// IsActive 判断账户是否活跃
func (a *Account) IsActive() bool {
	return a.Status == "active"
}

// 账户状态常量
const (
	AccountStatusActive   = "active"
	AccountStatusDisabled = "disabled"
)

// CreatedAt 返回创建时间指针（兼容 UserResponse）
func (a *Account) GetCreatedAt() *time.Time {
	if a.CreatedAt.IsZero() {
		return nil
	}
	t := a.CreatedAt
	return &t
}
