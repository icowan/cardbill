package types

import "time"

// FinanceMerchantRule is a book-scoped merchant-to-category rule.
type FinanceMerchantRule struct {
	ID                 uint      `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'分类规则内部ID'"`
	PublicID           string    `gorm:"column:public_id;size:36;uniqueIndex;not null;COMMENT:'分类规则公开UUIDv7标识'"`
	BookID             uint      `gorm:"column:book_id;not null;index;COMMENT:'关联账本内部ID'"`
	NormalizedMerchant string    `gorm:"column:normalized_merchant;size:128;not null;COMMENT:'标准化商户关键字，匹配交易商户包含关系'"`
	CategoryID         uint      `gorm:"column:category_id;not null;index;COMMENT:'关联收支分类内部ID'"`
	Priority           int       `gorm:"column:priority;not null;default:0;index;COMMENT:'匹配优先级，数值越小越优先'"`
	Enabled            bool      `gorm:"column:enabled;not null;default:true;index;COMMENT:'是否启用规则'"`
	CreatedBy          uint      `gorm:"column:created_by;not null;COMMENT:'创建用户内部ID'"`
	CreatedAt          time.Time `gorm:"column:created_at;not null;index;COMMENT:'创建时间'"`
	UpdatedAt          time.Time `gorm:"column:updated_at;not null;COMMENT:'更新时间'"`
}

func (FinanceMerchantRule) TableName() string    { return "finance_merchant_rules" }
func (FinanceMerchantRule) TableComment() string { return "明账商户分类规则" }
