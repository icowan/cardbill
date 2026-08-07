package types

import (
	"time"

	"gorm.io/gorm"
)

// WechatNotifyTask 微信通知任务表（用于追踪和重试）
type WechatNotifyTask struct {
	gorm.Model
	// TaskType 任务类型
	TaskType string `gorm:"column:task_type;size:64;not null;index;COMMENT:'任务类型'"`
	// TemplateCode 模板编码
	TemplateCode string `gorm:"column:template_code;size:64;not null;index;COMMENT:'模板编码'"`
	// OpenID 接收者OpenID
	OpenID string `gorm:"column:open_id;size:64;not null;index;COMMENT:'接收者OpenID'"`
	// AccountID 关联账户ID
	AccountID uint `gorm:"column:account_id;index;COMMENT:'关联账户ID'"`
	// Payload 消息内容JSON
	Payload string `gorm:"column:payload;type:json;COMMENT:'消息内容'"`
	// Status 状态：pending/sent/failed
	Status string `gorm:"column:status;size:32;default:'pending';index;COMMENT:'状态:pending-待发送,sent-已发送,failed-发送失败'"`
	// RetryCount 重试次数
	RetryCount int `gorm:"column:retry_count;default:0;COMMENT:'重试次数'"`
	// MaxRetry 最大重试次数
	MaxRetry int `gorm:"column:max_retry;default:3;COMMENT:'最大重试次数'"`
	// ErrorMsg 错误信息
	ErrorMsg string `gorm:"column:error_msg;type:text;COMMENT:'错误信息'"`
	// SentAt 发送成功时间
	SentAt *time.Time `gorm:"column:sent_at;COMMENT:'发送成功时间'"`
	// NextRetryAt 下次重试时间
	NextRetryAt *time.Time `gorm:"column:next_retry_at;index;COMMENT:'下次重试时间'"`
	// BizID 业务关联ID（如项目ID）
	BizID uint `gorm:"column:biz_id;index;COMMENT:'业务关联ID'"`
	// BizType 业务类型（如 project_interest）
	BizType string `gorm:"column:biz_type;size:64;index;COMMENT:'业务类型'"`
}

// TableName 表名
func (WechatNotifyTask) TableName() string {
	return "wechat_notify_tasks"
}

// TableComment 表注释
func (WechatNotifyTask) TableComment() string {
	return "微信通知任务表"
}

// 任务状态常量
const (
	NotifyTaskStatusPending = "pending" // 待发送
	NotifyTaskStatusSent    = "sent"    // 已发送
	NotifyTaskStatusFailed  = "failed"  // 发送失败
)

// 任务类型常量
const (
	NotifyTaskTypeOrgInterest = "org_interest" // 机构感兴趣通知
)

// 业务类型常量
const (
	NotifyBizTypeProjectInterest = "project_interest" // 项目感兴趣
)
