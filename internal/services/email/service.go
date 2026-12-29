package email

import (
	"context"
	"crypto/tls"
	"sync"
	"time"

	"github.com/pkg/errors"
	"gopkg.in/gomail.v2"
)

// CreationOptions 邮件服务配置选项
type CreationOptions struct {
	host     string // SMTP 服务器地址
	port     int    // SMTP 端口
	username string // 发件邮箱
	password string // 密码/授权码
	ssl      bool   // 是否启用 SSL
	fromName string // 发件人显示名称
}

// CreationOption 配置选项函数
type CreationOption func(*CreationOptions)

// WithHost 设置 SMTP 服务器地址
func WithHost(host string) CreationOption {
	return func(o *CreationOptions) {
		o.host = host
	}
}

// WithPort 设置 SMTP 端口
func WithPort(port int) CreationOption {
	return func(o *CreationOptions) {
		o.port = port
	}
}

// WithUsername 设置发件邮箱
func WithUsername(username string) CreationOption {
	return func(o *CreationOptions) {
		o.username = username
	}
}

// WithPassword 设置密码/授权码
func WithPassword(password string) CreationOption {
	return func(o *CreationOptions) {
		o.password = password
	}
}

// WithSSL 设置是否启用 SSL
func WithSSL(ssl bool) CreationOption {
	return func(o *CreationOptions) {
		o.ssl = ssl
	}
}

// WithFromName 设置发件人显示名称
func WithFromName(fromName string) CreationOption {
	return func(o *CreationOptions) {
		o.fromName = fromName
	}
}

// Middleware 中间件类型
type Middleware func(Service) Service

// Service 邮件服务接口
type Service interface {
	// Send 发送单封邮件
	Send(ctx context.Context, req SendRequest) error
	// SendBatch 批量发送邮件
	SendBatch(ctx context.Context, req BatchSendRequest) (*BatchSendResult, error)
}

type service struct {
	opts *CreationOptions
}

// New 创建邮件服务实例
func New(opts ...CreationOption) Service {
	options := &CreationOptions{
		port: 465,
		ssl:  true,
	}
	for _, opt := range opts {
		opt(options)
	}
	return &service{opts: options}
}

// Send 发送单封邮件
func (s *service) Send(ctx context.Context, req SendRequest) error {
	if len(req.To) == 0 {
		return errors.New("收件人不能为空")
	}
	if req.Subject == "" {
		return errors.New("邮件主题不能为空")
	}

	m := gomail.NewMessage()

	// 设置发件人
	if s.opts.fromName != "" {
		m.SetHeader("From", m.FormatAddress(s.opts.username, s.opts.fromName))
	} else {
		m.SetHeader("From", s.opts.username)
	}

	// 设置收件人
	m.SetHeader("To", req.To...)

	// 设置主题
	m.SetHeader("Subject", req.Subject)

	// 设置 HTML 正文
	m.SetBody("text/html", req.Body)

	// 添加附件
	for _, attachment := range req.Attachments {
		m.Attach(attachment)
	}

	// 创建 SMTP 拨号器
	d := gomail.NewDialer(s.opts.host, s.opts.port, s.opts.username, s.opts.password)

	// 配置 TLS（始终设置，与参考实现保持一致）
	d.TLSConfig = &tls.Config{InsecureSkipVerify: true}

	// 端口 465 需要显式启用 SSL
	if s.opts.ssl || s.opts.port == 465 {
		d.SSL = true
	}

	// 发送邮件
	if err := d.DialAndSend(m); err != nil {
		return errors.Wrap(err, "发送邮件失败")
	}

	return nil
}

// SendBatch 批量发送邮件
func (s *service) SendBatch(ctx context.Context, req BatchSendRequest) (*BatchSendResult, error) {
	if len(req.Recipients) == 0 {
		return nil, errors.New("收件人列表不能为空")
	}

	// 默认并发数
	concurrency := req.Concurrency
	if concurrency <= 0 {
		concurrency = 3
	}

	result := &BatchSendResult{
		Total:   len(req.Recipients),
		Details: make([]SendDetail, 0, len(req.Recipients)),
	}

	// 创建任务通道
	tasks := make(chan string, len(req.Recipients))
	results := make(chan SendDetail, len(req.Recipients))

	// 启动工作协程
	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for recipient := range tasks {
				detail := SendDetail{
					Email:  recipient,
					SentAt: time.Now(),
				}

				err := s.Send(ctx, SendRequest{
					To:          []string{recipient},
					Subject:     req.Subject,
					Body:        req.Body,
					Attachments: req.Attachments,
				})

				if err != nil {
					detail.Status = "failed"
					detail.Error = err.Error()
				} else {
					detail.Status = "success"
				}

				results <- detail
			}
		}()
	}

	// 分发任务
	go func() {
		for _, recipient := range req.Recipients {
			select {
			case <-ctx.Done():
				return
			case tasks <- recipient:
			}
		}
		close(tasks)
	}()

	// 等待所有工作完成并关闭结果通道
	go func() {
		wg.Wait()
		close(results)
	}()

	// 收集结果
	for detail := range results {
		result.Details = append(result.Details, detail)
		if detail.Status == "success" {
			result.Success++
		} else {
			result.Failed++
		}
	}

	return result, nil
}
