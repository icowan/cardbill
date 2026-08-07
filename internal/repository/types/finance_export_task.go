package types

import "time"

// FinanceExportTask tracks an owner-scoped data archive and its one-time download credential.
type FinanceExportTask struct {
	ID                      uint       `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'导出任务ID'"`
	PublicID                string     `gorm:"column:public_id;size:36;uniqueIndex;not null;COMMENT:'导出任务公开UUID'"`
	AccountID               uint       `gorm:"column:account_id;not null;index;COMMENT:'发起用户ID，关联finance_users'"`
	Scope                   string     `gorm:"column:scope;size:16;not null;COMMENT:'导出范围:profile/book'"`
	BookID                  *uint      `gorm:"column:book_id;index;COMMENT:'账本ID，关联finance_books，profile导出为空'"`
	Status                  string     `gorm:"column:status;size:16;not null;default:'preparing';COMMENT:'任务状态:preparing/ready/failed/expired'"`
	ObjectKey               string     `gorm:"column:object_key;size:512;not null;default:'';COMMENT:'归档在ExportStorage中的对象键'"`
	DownloadTokenHash       string     `gorm:"column:download_token_hash;size:64;not null;default:'';COMMENT:'一次性下载令牌SHA-256哈希，不保存明文'"`
	DownloadTokenConsumedAt *time.Time `gorm:"column:download_token_consumed_at;COMMENT:'一次性下载令牌消费时间'"`
	FailureMessage          string     `gorm:"column:failure_message;size:512;not null;default:'';COMMENT:'导出失败的非敏感错误摘要'"`
	ExpiresAt               time.Time  `gorm:"column:expires_at;not null;COMMENT:'任务和归档失效时间'"`
	ReadyAt                 *time.Time `gorm:"column:ready_at;COMMENT:'归档完成时间'"`
	CreatedAt               time.Time  `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
	UpdatedAt               time.Time  `gorm:"column:updated_at;not null;COMMENT:'更新时间'"`
}

func (FinanceExportTask) TableName() string    { return "finance_export_tasks" }
func (FinanceExportTask) TableComment() string { return "明账数据导出任务" }
