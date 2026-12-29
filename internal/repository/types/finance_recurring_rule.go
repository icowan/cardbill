package types

import "time"

// FinanceRecurringRule is a book-scoped recurring transaction definition.
type FinanceRecurringRule struct {
	ID               uint       `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'周期规则内部ID'"`
	PublicID         string     `gorm:"column:public_id;size:36;uniqueIndex;not null;COMMENT:'周期规则公开UUIDv7标识'"`
	BookID           uint       `gorm:"column:book_id;not null;index;COMMENT:'关联账本内部ID'"`
	Kind             string     `gorm:"column:kind;size:16;not null;COMMENT:'交易类型:expense支出/income收入'"`
	Frequency        string     `gorm:"column:frequency;size:16;not null;COMMENT:'周期频率:daily每日/weekly每周/monthly每月'"`
	IntervalCount    int        `gorm:"column:interval_count;not null;default:1;COMMENT:'周期间隔，正整数'"`
	LocalTime        string     `gorm:"column:local_time;size:8;not null;COMMENT:'账本时区中的本地时间，格式HH:MM:SS'"`
	Weekday          *int       `gorm:"column:weekday;COMMENT:'每周执行日，0为周日到6为周六'"`
	Monthday         *int       `gorm:"column:monthday;COMMENT:'每月执行日，范围1到31'"`
	Timezone         string     `gorm:"column:timezone;size:64;not null;COMMENT:'账本IANA时区快照'"`
	Merchant         string     `gorm:"column:merchant;size:128;not null;COMMENT:'周期交易商户或摘要'"`
	AmountFen        int64      `gorm:"column:amount_fen;not null;COMMENT:'周期交易金额分'"`
	AccountID        uint       `gorm:"column:account_id;not null;index;COMMENT:'关联资金账户内部ID'"`
	CategoryID       uint       `gorm:"column:category_id;not null;index;COMMENT:'关联收支分类内部ID'"`
	StartDate        time.Time  `gorm:"column:start_date;type:date;not null;COMMENT:'周期开始日期，按账本时区解释'"`
	EndDate          *time.Time `gorm:"column:end_date;type:date;COMMENT:'周期结束日期，按账本时区解释'"`
	Enabled          bool       `gorm:"column:enabled;not null;default:true;index;COMMENT:'是否启用规则'"`
	NextOccurrenceAt *time.Time `gorm:"column:next_occurrence_at;index;COMMENT:'下一次计划发生时间，UTC'"`
	LeaseOwner       string     `gorm:"column:lease_owner;size:64;COMMENT:'周期生成租约持有者'"`
	LeaseUntil       *time.Time `gorm:"column:lease_until;COMMENT:'周期生成租约到期时间'"`
	CreatedBy        uint       `gorm:"column:created_by;not null;COMMENT:'创建用户内部ID'"`
	CreatedAt        time.Time  `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
	UpdatedAt        time.Time  `gorm:"column:updated_at;not null;COMMENT:'更新时间'"`
}

func (FinanceRecurringRule) TableName() string    { return "finance_recurring_rules" }
func (FinanceRecurringRule) TableComment() string { return "明账周期账规则" }
