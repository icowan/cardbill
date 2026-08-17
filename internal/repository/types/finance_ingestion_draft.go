package types

import "time"

type FinanceTransactionKind string

const (
	FinanceTransactionKindExpense   FinanceTransactionKind = "expense"
	FinanceTransactionKindIncome    FinanceTransactionKind = "income"
	FinanceTransactionKindTransfer  FinanceTransactionKind = "transfer"
	FinanceTransactionKindRepayment FinanceTransactionKind = "repayment"
	FinanceTransactionKindRefund    FinanceTransactionKind = "refund"
)

// FinanceIngestionDraft is a candidate transaction shared by recognition and import.
type FinanceIngestionDraft struct {
	ID uint `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'交易草稿内部ID'"`
	// PublicID is the opaque draft identifier exposed to API adapters.
	PublicID string `gorm:"column:public_id;size:36;uniqueIndex;not null;COMMENT:'草稿公开UUIDv7标识'"`
	// JobID identifies the source ingestion task.
	JobID uint `gorm:"column:job_id;not null;index;COMMENT:'来源任务ID，关联finance_ingestion_jobs表'"`
	// AccountID identifies the account namespace and creator.
	AccountID uint `gorm:"column:account_id;not null;index;COMMENT:'草稿所属账户ID，关联finance_users表'"`
	// BookID identifies the ledger namespace.
	BookID uint `gorm:"column:book_id;not null;index;COMMENT:'草稿所属账本ID，关联finance_books表'"`
	// Kind identifies the transaction semantics selected for the candidate.
	Kind FinanceTransactionKind `gorm:"column:kind;size:16;not null;default:'expense';COMMENT:'交易类型:expense-支出,income-收入,transfer-转账,repayment-还款,refund-退款'"`
	// Merchant is the recognized or imported merchant text.
	Merchant string `gorm:"column:merchant;size:128;not null;COMMENT:'商户名称或摘要'"`
	// Note is the candidate transaction note.
	Note string `gorm:"column:note;size:512;not null;default:'';COMMENT:'交易备注'"`
	// AmountFen is the candidate amount in integer fen.
	AmountFen int64 `gorm:"column:amount_fen;not null;default:0;COMMENT:'候选金额，单位分'"`
	// OccurredAt is the candidate transaction time and may be unknown during review.
	OccurredAt *time.Time `gorm:"column:occurred_at;COMMENT:'候选交易发生时间'"`
	// AccountPublicID is the public finance account selected for the candidate.
	AccountPublicID string `gorm:"column:account_public_id;size:36;not null;default:'';COMMENT:'候选资金账户公开ID'"`
	// DestinationAccountPublicID is the target account selected for transfers and repayments.
	DestinationAccountPublicID string `gorm:"column:destination_account_public_id;size:36;not null;default:'';COMMENT:'转账或还款目标账户公开ID'"`
	// CategoryPublicID is the public category selected for the candidate.
	CategoryPublicID string `gorm:"column:category_public_id;size:36;not null;default:'';COMMENT:'候选分类公开ID'"`
	// SuggestedCategoryName is a model-proposed expense category awaiting explicit confirmation.
	SuggestedCategoryName string `gorm:"column:suggested_category_name;size:64;not null;default:'';COMMENT:'模型建议的新支出分类名称，需用户确认创建'"`
	// StatementPublicID optionally links a repayment candidate to a credit-card statement.
	StatementPublicID string `gorm:"column:statement_public_id;size:36;not null;default:'';COMMENT:'还款关联账单公开ID，可为空'"`
	// ConfidenceBPS is confidence in basis points from 0 through 10000.
	ConfidenceBPS int `gorm:"column:confidence_bps;not null;default:0;COMMENT:'识别置信度，基点0到10000'"`
	// DuplicateOf points to a possible existing transaction or candidate public ID.
	DuplicateOf *string `gorm:"column:duplicate_of;size:36;COMMENT:'疑似重复交易或草稿公开ID'"`
	// Selected controls whether the candidate is included in confirmation.
	Selected bool `gorm:"column:selected;not null;default:true;COMMENT:'是否选中确认导入'"`
	// Version is the optimistic concurrency version.
	Version   int64     `gorm:"column:version;not null;default:1;COMMENT:'草稿乐观锁版本'"`
	CreatedAt time.Time `gorm:"column:created_at;not null;COMMENT:'草稿创建时间'"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null;COMMENT:'草稿更新时间'"`
}

func (FinanceIngestionDraft) TableName() string    { return "finance_ingestion_drafts" }
func (FinanceIngestionDraft) TableComment() string { return "明账识别与导入交易草稿" }
