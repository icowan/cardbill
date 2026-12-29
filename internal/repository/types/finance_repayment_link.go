package types

import "time"

type FinanceRepaymentLink struct {
	TransactionID        uint      `gorm:"column:transaction_id;primaryKey;autoIncrement:false;not null;COMMENT:'关联 finance_transactions 流水ID'"`
	StatementRepaymentID *uint     `gorm:"column:statement_repayment_id;uniqueIndex;COMMENT:'关联 finance_statement_repayments 还款ID，独立还款为空'"`
	BookID               uint      `gorm:"column:book_id;not null;COMMENT:'关联 finance_books 账本ID'"`
	CreatedAt            time.Time `gorm:"column:created_at;not null;COMMENT:'关联创建时间'"`
}

func (FinanceRepaymentLink) TableName() string { return "finance_repayment_links" }
func (FinanceRepaymentLink) TableComment() string {
	return "还款流水与信用卡账单还款记录关联"
}
