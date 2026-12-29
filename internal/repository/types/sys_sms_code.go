package types

import (
	"time"

	"gorm.io/gorm"
)

// SysSmsCode 系统短信验证码表。
type SysSmsCode struct {
	gorm.Model
	// Phone 接收验证码的手机号。
	Phone string `gorm:"column:phone;size:32;not null;index:idx_sys_sms_code_lookup;COMMENT:'接收验证码的手机号'"`
	// Code 短信验证码。
	Code string `gorm:"column:code;size:10;not null;COMMENT:'短信验证码'"`
	// Purpose 验证码用途。
	Purpose string `gorm:"column:purpose;size:32;not null;index:idx_sys_sms_code_lookup;COMMENT:'用途:login-登录,register-注册,reset_password-重置密码'"`
	// ExpiresAt 失效时间。
	ExpiresAt time.Time `gorm:"column:expires_at;not null;index;COMMENT:'验证码失效时间'"`
	// Verified 是否已经验证。
	Verified bool `gorm:"column:verified;not null;default:false;COMMENT:'是否已经验证'"`
}

// TableName 表名。
func (SysSmsCode) TableName() string {
	return "sys_sms_codes"
}

// TableComment 表注释。
func (SysSmsCode) TableComment() string {
	return "系统短信验证码表"
}

// 短信验证码用途。
const (
	SmsCodePurposeLogin         = "login"
	SmsCodePurposeRegister      = "register"
	SmsCodePurposeResetPassword = "reset_password"
)
