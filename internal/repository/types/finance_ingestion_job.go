package types

import "time"

type FinanceIngestionJobKind string

const (
	FinanceIngestionJobKindRecognition FinanceIngestionJobKind = "recognition"
	FinanceIngestionJobKindImport      FinanceIngestionJobKind = "import"
)

type FinanceIngestionJobStatus string

const (
	FinanceIngestionJobStatusQueued      FinanceIngestionJobStatus = "queued"
	FinanceIngestionJobStatusProcessing  FinanceIngestionJobStatus = "processing"
	FinanceIngestionJobStatusNeedsReview FinanceIngestionJobStatus = "needs_review"
	FinanceIngestionJobStatusCompleted   FinanceIngestionJobStatus = "completed"
	FinanceIngestionJobStatusFailed      FinanceIngestionJobStatus = "failed"
	FinanceIngestionJobStatusCancelled   FinanceIngestionJobStatus = "cancelled"
)

type FinanceIngestionJobSource string

const (
	FinanceIngestionJobSourceScreenshot FinanceIngestionJobSource = "screenshot"
	FinanceIngestionJobSourceCamera     FinanceIngestionJobSource = "camera"
	FinanceIngestionJobSourceClipboard  FinanceIngestionJobSource = "clipboard"
)

// FinanceIngestionJob is the shared state machine for recognition and import.
type FinanceIngestionJob struct {
	ID uint `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'识别或导入任务内部ID'"`
	// PublicID is the opaque task identifier exposed to API adapters.
	PublicID string `gorm:"column:public_id;size:36;uniqueIndex;not null;COMMENT:'任务公开UUIDv7标识'"`
	// AccountID identifies the account namespace and actor that created the task.
	AccountID uint `gorm:"column:account_id;not null;index;COMMENT:'任务所属账户ID，关联finance_users表'"`
	// BookID identifies the ledger namespace of the task.
	BookID uint `gorm:"column:book_id;not null;index;COMMENT:'任务所属账本ID，关联finance_books表'"`
	// Kind distinguishes recognition from import processing.
	Kind FinanceIngestionJobKind `gorm:"column:kind;size:16;not null;index;COMMENT:'任务类型:recognition-凭证识别,import-账单导入'"`
	// Status is the shared task state machine.
	Status FinanceIngestionJobStatus `gorm:"column:status;size:16;not null;index;COMMENT:'任务状态:queued-排队,processing-处理中,needs_review-待复核,completed-已完成,failed-失败,cancelled-已取消'"`
	// Source records how a recognition job was captured; import jobs keep it empty.
	Source FinanceIngestionJobSource `gorm:"column:source;size:16;not null;default:'';COMMENT:'识别来源:screenshot-相册或文件,camera-相机,clipboard-剪贴板;导入任务为空'"`
	// Progress is the reported completion percentage from 0 through 100.
	Progress int `gorm:"column:progress;not null;default:0;COMMENT:'任务进度，0到100'"`
	// StorageKey points to the local object when the task has a file source.
	StorageKey string `gorm:"column:storage_key;size:128;not null;default:'';COMMENT:'任务源文件随机存储键，可为空'"`
	// SHA256 is the source object digest when a file source is present.
	SHA256 string `gorm:"column:sha256;size:64;not null;default:'';COMMENT:'任务源文件SHA-256摘要，可为空'"`
	// ErrorCode is a stable machine-readable failure code.
	ErrorCode string `gorm:"column:error_code;size:64;not null;default:'';COMMENT:'任务错误码'"`
	// ErrorMessage is a bounded user-facing failure summary.
	ErrorMessage string `gorm:"column:error_message;size:512;not null;default:'';COMMENT:'任务错误消息，不含文件内容'"`
	// Attempt is incremented whenever a worker claims the task.
	Attempt int `gorm:"column:attempt;not null;default:0;COMMENT:'任务处理尝试次数'"`
	// LeaseOwner identifies the worker holding the current lease.
	LeaseOwner string `gorm:"column:lease_owner;size:128;not null;default:'';COMMENT:'当前任务租约持有者'"`
	// LeaseExpiresAt is the time after which a processing lease can be reclaimed.
	LeaseExpiresAt *time.Time `gorm:"column:lease_expires_at;index;COMMENT:'任务租约到期时间'"`
	// NextAttemptAt is the earliest time a queued retry may be claimed.
	NextAttemptAt *time.Time `gorm:"column:next_attempt_at;index;COMMENT:'任务下次允许重试时间'"`
	CreatedAt     time.Time  `gorm:"column:created_at;not null;COMMENT:'任务创建时间'"`
	UpdatedAt     time.Time  `gorm:"column:updated_at;not null;COMMENT:'任务更新时间'"`
}

func (FinanceIngestionJob) TableName() string    { return "finance_ingestion_jobs" }
func (FinanceIngestionJob) TableComment() string { return "明账识别与导入任务" }
