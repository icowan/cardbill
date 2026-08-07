package types

import "time"

// FinanceImportJobState stores import-only metadata that is not part of the
// shared recognition/import draft schema.
type FinanceImportJobState struct {
	ID          uint      `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'导入状态内部ID'"`
	AccountID   uint      `gorm:"column:account_id;not null;index;uniqueIndex:idx_finance_import_job_states_namespace;COMMENT:'状态所属账户ID，关联finance_users表'"`
	BookID      uint      `gorm:"column:book_id;not null;index;uniqueIndex:idx_finance_import_job_states_namespace;COMMENT:'状态所属账本ID，关联finance_books表'"`
	JobPublicID string    `gorm:"column:job_public_id;size:36;not null;index;uniqueIndex:idx_finance_import_job_states_namespace;COMMENT:'导入任务公开ID，关联finance_ingestion_jobs表'"`
	PayloadJSON string    `gorm:"column:payload_json;type:text;not null;COMMENT:'导入状态JSON，不含原文件内容'"`
	CreatedAt   time.Time `gorm:"column:created_at;not null;COMMENT:'状态创建时间'"`
	UpdatedAt   time.Time `gorm:"column:updated_at;not null;COMMENT:'状态更新时间'"`
}

func (FinanceImportJobState) TableName() string    { return "finance_import_job_states" }
func (FinanceImportJobState) TableComment() string { return "明账账单导入专属状态" }
