package types

import "time"

// FinanceRecurringOccurrence is a pending or resolved occurrence of a rule.
type FinanceRecurringOccurrence struct {
	ID                  uint       `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'周期发生实例内部ID'"`
	PublicID            string     `gorm:"column:public_id;size:36;uniqueIndex;not null;COMMENT:'周期发生实例公开UUIDv7标识'"`
	BookID              uint       `gorm:"column:book_id;not null;index;COMMENT:'关联账本内部ID'"`
	RuleID              uint       `gorm:"column:rule_id;not null;index;COMMENT:'关联周期规则内部ID'"`
	ScheduledAt         time.Time  `gorm:"column:scheduled_at;not null;index;COMMENT:'计划发生时间，UTC'"`
	IdempotencyKey      string     `gorm:"column:idempotency_key;size:192;uniqueIndex;not null;COMMENT:'规则公开ID与计划UTC组成的幂等键'"`
	Status              string     `gorm:"column:status;size:16;not null;index;COMMENT:'实例状态:pending/confirming/confirmed/skipped'"`
	Version             int64      `gorm:"column:version;not null;default:1;COMMENT:'occurrence状态乐观锁版本'"`
	TransactionPublicID *string    `gorm:"column:transaction_public_id;size:36;COMMENT:'确认后关联交易公开ID'"`
	ConfirmedBy         *uint      `gorm:"column:confirmed_by;COMMENT:'确认用户内部ID'"`
	ConfirmedAt         *time.Time `gorm:"column:confirmed_at;COMMENT:'确认时间'"`
	SkippedBy           *uint      `gorm:"column:skipped_by;COMMENT:'跳过用户内部ID'"`
	SkippedAt           *time.Time `gorm:"column:skipped_at;COMMENT:'跳过时间'"`
	CreatedAt           time.Time  `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
	UpdatedAt           time.Time  `gorm:"column:updated_at;not null;COMMENT:'更新时间'"`
}

func (FinanceRecurringOccurrence) TableName() string { return "finance_recurring_occurrences" }
func (FinanceRecurringOccurrence) TableComment() string {
	return "明账周期账待确认发生实例"
}
