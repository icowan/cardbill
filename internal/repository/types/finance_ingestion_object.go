package types

import (
	"time"

	"gorm.io/gorm"
)

// FinanceIngestionObject stores metadata for a file in the local upload volume.
type FinanceIngestionObject struct {
	ID uint `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'上传对象内部ID'"`
	// PublicID is the opaque identifier exposed outside the repository.
	PublicID string `gorm:"column:public_id;size:36;uniqueIndex;not null;COMMENT:'上传对象公开UUIDv7标识'"`
	// AccountID identifies the account namespace that owns the object.
	AccountID uint `gorm:"column:account_id;not null;index;COMMENT:'对象所属账户ID，关联finance_users表'"`
	// BookID identifies the ledger namespace that owns the object.
	BookID uint `gorm:"column:book_id;not null;index;COMMENT:'对象所属账本ID，关联finance_books表'"`
	// StorageKey is a random opaque key and never contains an original filename.
	StorageKey string `gorm:"column:storage_key;size:128;uniqueIndex;not null;COMMENT:'本地存储随机键，不含原文件名'"`
	// MIMEType is the validated declared media type.
	MIMEType string `gorm:"column:mime_type;size:128;not null;COMMENT:'校验后的声明MIME类型'"`
	// SizeBytes is the object size in bytes.
	SizeBytes int64 `gorm:"column:size_bytes;not null;COMMENT:'对象大小，字节数'"`
	// SHA256 is the lowercase SHA-256 digest of the stored bytes.
	SHA256 string `gorm:"column:sha256;size:64;not null;COMMENT:'对象内容SHA-256摘要'"`
	// ExpiresAt is the optional cleanup deadline.
	ExpiresAt *time.Time `gorm:"column:expires_at;index;COMMENT:'对象清理到期时间'"`
	// DeletedAt marks an object removed from the logical object catalog.
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index;COMMENT:'对象逻辑删除时间'"`
	CreatedAt time.Time      `gorm:"column:created_at;not null;COMMENT:'对象创建时间'"`
}

func (FinanceIngestionObject) TableName() string    { return "finance_ingestion_objects" }
func (FinanceIngestionObject) TableComment() string { return "明账识别与导入上传对象" }
