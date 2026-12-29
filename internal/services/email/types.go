package email

import "time"

// SendRequest 发送单封邮件请求
type SendRequest struct {
	To          []string // 收件人列表
	Subject     string   // 邮件主题
	Body        string   // 邮件内容（HTML）
	Attachments []string // 附件文件路径列表
}

// BatchSendRequest 批量发送邮件请求
type BatchSendRequest struct {
	Recipients  []string // 收件人邮箱列表
	Subject     string   // 邮件主题
	Body        string   // 邮件内容（HTML）
	Attachments []string // 附件文件路径列表
	Concurrency int      // 并发数
}

// BatchSendResult 批量发送结果
type BatchSendResult struct {
	Total   int          // 总数
	Success int          // 成功数
	Failed  int          // 失败数
	Details []SendDetail // 详细结果
}

// SendDetail 单封邮件发送详情
type SendDetail struct {
	Email  string    // 收件人邮箱
	Status string    // 状态: success / failed
	Error  string    // 错误信息
	SentAt time.Time // 发送时间
}
