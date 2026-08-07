package types

import (
	"time"

	"gorm.io/gorm"
)

// SmsLog 短信发送记录表
type SmsLog struct {
	gorm.Model
	// AreaCode 手机区号
	AreaCode string `gorm:"column:area_code;size:8;COMMENT:'手机区号，如+86,+1,+44'"`
	// Phone 接收手机号
	Phone string `gorm:"column:phone;size:32;not null;index;COMMENT:'接收短信的手机号'"`
	// Code 验证码
	Code string `gorm:"column:code;size:10;not null;COMMENT:'短信验证码'"`
	// TemplateID 短信模板ID
	TemplateID string `gorm:"column:template_id;size:64;COMMENT:'短信模板ID'"`
	// DeviceID 设备标识
	DeviceID string `gorm:"column:device_id;size:128;index;COMMENT:'请求设备标识'"`
	// IP 请求IP地址
	IP string `gorm:"column:ip;size:64;COMMENT:'请求IP地址'"`
	// UserAgent 用户代理
	UserAgent string `gorm:"column:user_agent;size:512;COMMENT:'请求User-Agent'"`
	// Status 发送状态
	Status string `gorm:"column:status;size:32;not null;default:'pending';COMMENT:'发送状态:pending-待发送,sent-已发送,failed-发送失败,verified-已验证,expired-已过期'"`
	// Provider 短信服务商
	Provider string `gorm:"column:provider;size:32;COMMENT:'短信服务商'"`
	// ProviderMsgID 服务商消息ID
	ProviderMsgID string `gorm:"column:provider_msg_id;size:128;COMMENT:'服务商返回的消息ID'"`
	// ErrorMessage 错误信息
	ErrorMessage string `gorm:"column:error_message;size:512;COMMENT:'发送失败时的错误信息'"`
	// SentAt 发送时间
	SentAt *time.Time `gorm:"column:sent_at;COMMENT:'短信发送时间'"`
	// VerifiedAt 验证时间
	VerifiedAt *time.Time `gorm:"column:verified_at;COMMENT:'验证码验证时间'"`
	// ExpireAt 过期时间
	ExpireAt time.Time `gorm:"column:expire_at;not null;index;COMMENT:'验证码过期时间'"`
}

// TableName 表名
func (SmsLog) TableName() string {
	return "sms_logs"
}

// TableComment 表注释
func (SmsLog) TableComment() string {
	return "短信发送记录表"
}

// 短信状态常量
const (
	SmsStatusPending  = "pending"  // 待发送
	SmsStatusSent     = "sent"     // 已发送
	SmsStatusFailed   = "failed"   // 发送失败
	SmsStatusVerified = "verified" // 已验证
	SmsStatusExpired  = "expired"  // 已过期
)
