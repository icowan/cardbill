package types

import (
	"time"

	"gorm.io/gorm"
)

// EmailSendTask 邮件发送任务
type EmailSendTask struct {
	gorm.Model
	Email       string     `gorm:"column:email;size:255;NOT NULL;index;COMMENT:'收件人邮箱'" json:"email"`
	Subject     string     `gorm:"column:subject;size:255;NOT NULL;COMMENT:'邮件主题'" json:"subject"`
	Body        string     `gorm:"column:body;type:text;NOT NULL;COMMENT:'邮件内容'" json:"body"`
	Attachments string     `gorm:"column:attachments;type:text;COMMENT:'附件路径JSON'" json:"attachments"`
	Status      string     `gorm:"column:status;size:20;default:'pending';index;COMMENT:'状态:pending/sent/failed'" json:"status"`
	RetryCount  int        `gorm:"column:retry_count;default:0;COMMENT:'重试次数'" json:"retry_count"`
	MaxRetry    int        `gorm:"column:max_retry;default:3;COMMENT:'最大重试次数'" json:"max_retry"`
	ErrorMsg    string     `gorm:"column:error_msg;type:text;COMMENT:'错误信息'" json:"error_msg"`
	SentAt      *time.Time `gorm:"column:sent_at;COMMENT:'发送时间'" json:"sent_at"`
	BatchID     string     `gorm:"column:batch_id;size:64;index;COMMENT:'批次ID'" json:"batch_id"`
}

func (*EmailSendTask) TableName() string {
	return "email_send_tasks"
}

// EmailSendTask 状态常量
const (
	EmailTaskStatusPending = "pending"
	EmailTaskStatusSent    = "sent"
	EmailTaskStatusFailed  = "failed"
)
